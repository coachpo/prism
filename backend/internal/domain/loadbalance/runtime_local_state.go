package loadbalance

import (
	"strings"
	"sync"
	"time"
)

type LocalRuntimeStateStore struct {
	mu       sync.RWMutex
	profiles map[int]*localRuntimeProfileState
}

type localRuntimeProfileState struct {
	mu               sync.RWMutex
	connections      map[int]*localRuntimeConnectionState
	connectionModels map[int]int
	modelConnections map[int]map[int]struct{}
	roundRobin       map[int]*localRoundRobinCursor
	targetRoundRobin map[localTargetRoundRobinCursorKey]*localRoundRobinCursor
}

type localRuntimeConnectionState struct {
	mu            sync.Mutex
	modelConfigID int
	createdAt     time.Time
	updatedAt     time.Time
	state         RuntimeConnectionState
}

func NewLocalRuntimeStateStore() *LocalRuntimeStateStore {
	return &LocalRuntimeStateStore{profiles: map[int]*localRuntimeProfileState{}}
}

func (s *LocalRuntimeStateStore) ResetProfile(profileID int) {
	if s == nil || profileID <= 0 {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.profiles, profileID)
}

func (s *LocalRuntimeStateStore) ResetAll() {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.profiles = map[int]*localRuntimeProfileState{}
}

func (s *LocalRuntimeStateStore) SeedConnectionState(profileID int, modelConfigID int, connectionID int, seeded RuntimeConnectionState, createdAt time.Time, updatedAt time.Time) {
	if s == nil || profileID <= 0 || connectionID <= 0 {
		return
	}
	state := s.ensureConnection(profileID, modelConfigID, connectionID, updatedAt)
	state.mu.Lock()
	defer state.mu.Unlock()
	state.state = normalizeSeededRuntimeConnectionState(seeded, connectionID)
	state.modelConfigID = modelConfigID
	state.createdAt = normalizeRuntimeTimestamp(createdAt, updatedAt)
	state.updatedAt = normalizeRuntimeTimestamp(updatedAt, state.createdAt)
}

func (s *LocalRuntimeStateStore) profileState(profileID int) *localRuntimeProfileState {
	s.mu.RLock()
	profile := s.profiles[profileID]
	s.mu.RUnlock()
	if profile != nil {
		return profile
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if existing := s.profiles[profileID]; existing != nil {
		return existing
	}
	profile = &localRuntimeProfileState{
		connections:      map[int]*localRuntimeConnectionState{},
		connectionModels: map[int]int{},
		modelConnections: map[int]map[int]struct{}{},
		roundRobin:       map[int]*localRoundRobinCursor{},
		targetRoundRobin: map[localTargetRoundRobinCursorKey]*localRoundRobinCursor{},
	}
	s.profiles[profileID] = profile
	return profile
}

func (s *LocalRuntimeStateStore) lookupProfile(profileID int) (*localRuntimeProfileState, bool) {
	if s == nil || profileID <= 0 {
		return nil, false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	profile := s.profiles[profileID]
	return profile, profile != nil
}

func (s *LocalRuntimeStateStore) ensureConnection(profileID int, modelConfigID int, connectionID int, observedAt time.Time) *localRuntimeConnectionState {
	profile := s.profileState(profileID)
	profile.mu.Lock()
	defer profile.mu.Unlock()
	profile.registerConnectionLocked(modelConfigID, connectionID)
	if state := profile.connections[connectionID]; state != nil {
		if modelConfigID > 0 {
			state.modelConfigID = modelConfigID
		}
		return state
	}
	nowAt := normalizeRuntimeTimestamp(observedAt, time.Time{})
	state := &localRuntimeConnectionState{
		modelConfigID: modelConfigID,
		createdAt:     nowAt,
		updatedAt:     nowAt,
		state: RuntimeConnectionState{
			ConnectionID: connectionID,
			BanMode:      "off",
		},
	}
	profile.connections[connectionID] = state
	return state
}

func (profile *localRuntimeProfileState) registerConnectionLocked(modelConfigID int, connectionID int) {
	if connectionID <= 0 || modelConfigID <= 0 {
		return
	}
	profile.connectionModels[connectionID] = modelConfigID
	connections := profile.modelConnections[modelConfigID]
	if connections == nil {
		connections = map[int]struct{}{}
		profile.modelConnections[modelConfigID] = connections
	}
	connections[connectionID] = struct{}{}
}

func (state *localRuntimeConnectionState) snapshotLocked() RuntimeConnectionState {
	return cloneRuntimeConnectionState(state.state)
}

// refreshedCopyLocked returns a detached copy with an expired temporary ban or
// retry delay lifted, leaving the stored state as is: TryBeginConnectionAttempt
// reports the unbanned transition only when its own refresh lifts it, so a read
// that refreshed the stored state would drop that event.
func (state *localRuntimeConnectionState) refreshedCopyLocked(nowAt time.Time) *localRuntimeConnectionState {
	refreshed := &localRuntimeConnectionState{modelConfigID: state.modelConfigID, createdAt: state.createdAt, updatedAt: state.updatedAt, state: state.snapshotLocked()}
	refreshed.refreshAvailabilityLocked(nowAt)
	return refreshed
}

func normalizeSeededRuntimeConnectionState(seeded RuntimeConnectionState, connectionID int) RuntimeConnectionState {
	state := cloneRuntimeConnectionState(seeded)
	state.ConnectionID = connectionID
	if strings.TrimSpace(state.BanMode) == "" {
		state.BanMode = "off"
	}
	return state
}

func normalizeRuntimeTimestamp(observedAt time.Time, fallback time.Time) time.Time {
	if !observedAt.IsZero() {
		return observedAt.UTC()
	}
	if !fallback.IsZero() {
		return fallback.UTC()
	}
	return time.Now().UTC()
}

func cloneRuntimeConnectionState(source RuntimeConnectionState) RuntimeConnectionState {
	cloned := source
	cloned.WindowStartedAt = cloneTimePointer(source.WindowStartedAt)
	cloned.NextRetryAt = cloneTimePointer(source.NextRetryAt)
	cloned.BannedUntilAt = cloneTimePointer(source.BannedUntilAt)
	cloned.LastFailureKind = cloneStringPointer(source.LastFailureKind)
	cloned.LastSuccessAt = cloneTimePointer(source.LastSuccessAt)
	cloned.LastSuccessResponseHeadersLatencyMS = cloneIntPointer(source.LastSuccessResponseHeadersLatencyMS)
	return cloned
}

func cloneTimePointer(value *time.Time) *time.Time {
	if value == nil {
		return nil
	}
	resolved := value.UTC()
	return &resolved
}

func cloneStringPointer(value *string) *string {
	if value == nil {
		return nil
	}
	resolved := *value
	return &resolved
}

func cloneIntPointer(value *int) *int {
	if value == nil {
		return nil
	}
	resolved := *value
	return &resolved
}

func timePointer(value time.Time) *time.Time {
	resolved := value.UTC()
	return &resolved
}

func stringPointer(value string) *string {
	resolved := strings.TrimSpace(value)
	return &resolved
}
