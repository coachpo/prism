package loadbalance

import (
	"sort"
	"strings"
	"time"
)

func (s *LocalRuntimeStateStore) SnapshotCurrentState(profileID int, modelConfigID int, orderedConnectionIDs []int, referenceNow time.Time) []CurrentStateItem {
	if s == nil || profileID <= 0 || modelConfigID <= 0 || len(orderedConnectionIDs) == 0 {
		return []CurrentStateItem{}
	}
	profile, ok := s.lookupProfile(profileID)
	if !ok {
		return []CurrentStateItem{}
	}
	profile.mu.RLock()
	states := make([]*localRuntimeConnectionState, 0, len(orderedConnectionIDs))
	for _, connectionID := range orderedConnectionIDs {
		if state := profile.connections[connectionID]; state != nil {
			states = append(states, state)
		}
	}
	profile.mu.RUnlock()

	nowAt := referenceNow.UTC()
	items := make([]CurrentStateItem, 0, len(states))
	for _, state := range states {
		state.mu.Lock()
		item := currentStateItemFromLocalStateLocked(state.refreshedCopyLocked(nowAt), nowAt)
		state.mu.Unlock()
		items = append(items, item)
	}
	return items
}

func (s *LocalRuntimeStateStore) SnapshotActiveBans(profileID int, referenceNow time.Time) []CurrentStateItem {
	if s == nil || profileID <= 0 {
		return []CurrentStateItem{}
	}
	profile, ok := s.lookupProfile(profileID)
	if !ok {
		return []CurrentStateItem{}
	}
	profile.mu.RLock()
	states := make([]*localRuntimeConnectionState, 0, len(profile.connections))
	for _, state := range profile.connections {
		if state != nil {
			states = append(states, state)
		}
	}
	profile.mu.RUnlock()

	nowAt := referenceNow.UTC()
	items := make([]CurrentStateItem, 0, len(states))
	for _, state := range states {
		state.mu.Lock()
		item := currentStateItemFromLocalStateLocked(state, nowAt)
		state.mu.Unlock()
		if (item.BannedUntilAt != nil && item.BannedUntilAt.After(nowAt)) || strings.EqualFold(strings.TrimSpace(item.BanMode), "until_reset") {
			items = append(items, item)
		}
	}
	sort.Slice(items, func(left, right int) bool {
		return items[left].ConnectionID < items[right].ConnectionID
	})
	return items
}

// ResetConnection clears only retry/ban cooldown fields on the connection's
// process-local state. It preserves admission windows, in-flight counts,
// last-success facts, response-header latency and round-robin cursors.
func (s *LocalRuntimeStateStore) ResetConnection(profileID int, connectionID int) (*CurrentStateItem, bool) {
	cleared, item := s.ResetConnectionCooldown(profileID, connectionID, time.Now().UTC())
	return item, cleared
}

// ResetConnectionCooldown applies the narrow cooldown reset used by both the
// management endpoint and the Observe current-state action. The bool reports
// whether a cooldown was cleared; the returned item is the post-reset state
// when the process has an observed row.
func (s *LocalRuntimeStateStore) ResetConnectionCooldown(profileID int, connectionID int, referenceNow time.Time) (bool, *CurrentStateItem) {
	if s == nil || profileID <= 0 || connectionID <= 0 {
		return false, nil
	}
	profile, ok := s.lookupProfile(profileID)
	if !ok {
		return false, nil
	}
	profile.mu.RLock()
	state := profile.connections[connectionID]
	profile.mu.RUnlock()
	if state == nil {
		return false, nil
	}
	nowAt := referenceNow.UTC()
	state.mu.Lock()
	defer state.mu.Unlock()
	cleared := state.clearCooldownLocked()
	if cleared {
		state.updatedAt = nowAt
	}
	state.refreshAvailabilityLocked(nowAt)
	item := currentStateItemFromLocalStateLocked(state, nowAt)
	return cleared, &item
}

func (state *localRuntimeConnectionState) clearCooldownLocked() bool {
	cleared := false
	if state.state.CycleRetryAttempts != 0 {
		state.state.CycleRetryAttempts = 0
		cleared = true
	}
	if state.state.CumulativeRetryAttempts != 0 {
		state.state.CumulativeRetryAttempts = 0
		cleared = true
	}
	if state.state.NextRetryAt != nil {
		state.state.NextRetryAt = nil
		cleared = true
	}
	if state.state.LastRetryDelayMS != 0 {
		state.state.LastRetryDelayMS = 0
		cleared = true
	}
	if !strings.EqualFold(strings.TrimSpace(state.state.BanMode), "off") {
		state.state.BanMode = "off"
		cleared = true
	}
	if state.state.BannedUntilAt != nil {
		state.state.BannedUntilAt = nil
		cleared = true
	}
	if state.state.LastFailureKind != nil {
		state.state.LastFailureKind = nil
		cleared = true
	}
	return cleared
}

func currentStateItemFromLocalStateLocked(state *localRuntimeConnectionState, nowAt time.Time) CurrentStateItem {
	snapshot := state.snapshotLocked()
	return CurrentStateItem{
		ConnectionID:                        snapshot.ConnectionID,
		WindowStartedAt:                     cloneTimePointer(snapshot.WindowStartedAt),
		WindowRequestCount:                  snapshot.WindowRequestCount,
		InFlightNonStream:                   snapshot.InFlightNonStream,
		InFlightStream:                      snapshot.InFlightStream,
		CycleRetryAttempts:                  snapshot.CycleRetryAttempts,
		CumulativeRetryAttempts:             snapshot.CumulativeRetryAttempts,
		NextRetryAt:                         cloneTimePointer(snapshot.NextRetryAt),
		LastRetryDelayMS:                    snapshot.LastRetryDelayMS,
		BanMode:                             snapshot.BanMode,
		BannedUntilAt:                       cloneTimePointer(snapshot.BannedUntilAt),
		LastFailureKind:                     cloneStringPointer(snapshot.LastFailureKind),
		LastSuccessAt:                       cloneTimePointer(snapshot.LastSuccessAt),
		LastSuccessResponseHeadersLatencyMS: cloneIntPointer(snapshot.LastSuccessResponseHeadersLatencyMS),
		State:                               deriveCurrentState(snapshot.BanMode, snapshot.BannedUntilAt, snapshot.NextRetryAt, nowAt),
		CreatedAt:                           state.createdAt.UTC(),
		UpdatedAt:                           state.updatedAt.UTC(),
	}
}
