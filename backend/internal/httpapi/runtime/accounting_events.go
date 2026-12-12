package runtime

import (
	"strings"
	"time"

	gatewayaccounting "github.com/coachpo/prism/backend/internal/gateway/accounting"
	gatewaycore "github.com/coachpo/prism/backend/internal/gateway/core"
)

func buildRuntimeAccountingFinalEvent(event usageEventInsert, requestLogs []requestLogInsert, routeReason gatewaycore.RouteReason, usageSource gatewaycore.UsageSource) gatewayaccounting.Event {
	finalAuditEnabled, finalAuditCaptureBodies := runtimeAccountingFinalAuditState(requestLogs)
	core := gatewayaccounting.Event{
		Phase:                    gatewayaccounting.EventPhaseFinal,
		RequestID:                event.IngressRequestID,
		ProfileID:                event.ProfileID,
		OperationName:            event.OperationName,
		APIFamily:                event.APIFamily,
		RequestedModelID:         event.ModelID,
		EffectiveModelID:         cloneRuntimeStringPointer(event.ResolvedTargetModelID),
		EndpointID:               cloneRuntimeIntPointer(event.EndpointID),
		ConnectionID:             cloneRuntimeIntPointer(event.ConnectionID),
		SelectedTerminalTargetID: cloneRuntimeIntPointer(event.SelectedTerminalTargetID),
		AttemptNumber:            intValue(event.FinalAttemptNumber),
		Final:                    true,
		StatusCode:               event.StatusCode,
		Success:                  event.SuccessFlag,
		RouteReason:              routeReason,
		UsageSource:              usageSource,
		PricingConfigVersionUsed: cloneRuntimeIntPointer(event.PricingConfigVersionUsed),
		StreamOutcome:            event.StreamOutcome,
		AuditEnabled:             finalAuditEnabled,
		AuditCaptureBodies:       finalAuditCaptureBodies,
		ObservedAt:               event.CreatedAt,
	}
	core.PricingTemplateKind = cloneRuntimeStringPointer(event.PricingTemplateKind)
	core.PricingSelectionState = cloneRuntimeStringPointer(event.PricingSelectionState)
	core.PricingCardRole = cloneRuntimeStringPointer(event.PricingCardRole)
	core.PricingSelectorThresholdTokens = cloneRuntimeIntPointer(event.PricingSelectorThresholdTokens)
	core.PricingSelectorBasisTokens = cloneRuntimeInt64Pointer(event.PricingSelectorBasisTokens)
	core.PricingScheduleDecidedAt = cloneRuntimeTimePointer(event.PricingScheduleDecidedAt)
	core.PricingScheduleTimezone = cloneRuntimeStringPointer(event.PricingScheduleTimezone)
	core.PricingScheduleLocalWeekday = cloneRuntimeIntPointer(event.PricingScheduleLocalWeekday)
	core.PricingScheduleLocalMinute = cloneRuntimeIntPointer(event.PricingScheduleLocalMinute)
	core.PricingScheduleDigest = cloneRuntimeStringPointer(event.PricingScheduleDigest)
	accountingEvent, err := gatewayaccounting.NewEvent(core)
	if err != nil {
		return gatewayaccounting.Event{}
	}
	return accountingEvent
}

func runtimeAccountingFinalAuditState(requestLogs []requestLogInsert) (bool, bool) {
	finalLog := terminalEvidenceRow(requestLogs)
	if finalLog == nil {
		return false, false
	}
	return finalLog.AuditEnabledAtRequest, finalLog.AuditCaptureBodiesAtRequest
}

func buildRuntimeAccountingAttemptEvents(requestLogs []requestLogInsert, routeReason gatewaycore.RouteReason, usageSource gatewaycore.UsageSource) []gatewayaccounting.Event {
	events := make([]gatewayaccounting.Event, 0, len(requestLogs))
	for _, requestLog := range requestLogs {
		isWinner := requestLog.ownsResponse()
		attemptUsageSource := gatewaycore.UsageSourceMissing
		if isWinner {
			attemptUsageSource = usageSource
		}
		core := gatewayaccounting.Event{
			Phase:                    gatewayaccounting.EventPhaseAttempt,
			RequestID:                requestLog.IngressRequestID,
			ProfileID:                requestLog.ProfileID,
			OperationName:            requestLog.OperationName,
			APIFamily:                requestLog.APIFamily,
			RequestedModelID:         requestLog.ModelID,
			EffectiveModelID:         cloneRuntimeStringPointer(requestLog.ResolvedTargetModelID),
			EndpointID:               cloneRuntimeIntPointer(requestLog.EndpointID),
			ConnectionID:             cloneRuntimeIntPointer(requestLog.ConnectionID),
			SelectedTerminalTargetID: cloneRuntimeIntPointer(requestLog.SelectedTerminalTargetID),
			AttemptNumber:            requestLog.AttemptNumber,
			Final:                    isWinner,
			StatusCode:               requestLog.StatusCode,
			Success:                  requestLog.SuccessFlag,
			RouteReason:              routeReason,
			UsageSource:              attemptUsageSource,
			PricingConfigVersionUsed: cloneRuntimeIntPointer(requestLog.PricingConfigVersionUsed),
			StreamOutcome:            requestLog.StreamOutcome,
			AuditEnabled:             requestLog.AuditEnabledAtRequest,
			AuditCaptureBodies:       requestLog.AuditCaptureBodiesAtRequest,
			ObservedAt:               requestLog.CreatedAt,
		}
		core.PricingTemplateKind = cloneRuntimeStringPointer(requestLog.PricingTemplateKind)
		core.PricingSelectionState = cloneRuntimeStringPointer(requestLog.PricingSelectionState)
		core.PricingCardRole = cloneRuntimeStringPointer(requestLog.PricingCardRole)
		core.PricingSelectorThresholdTokens = cloneRuntimeIntPointer(requestLog.PricingSelectorThresholdTokens)
		core.PricingSelectorBasisTokens = cloneRuntimeInt64Pointer(requestLog.PricingSelectorBasisTokens)
		core.PricingScheduleDecidedAt = cloneRuntimeTimePointer(requestLog.PricingScheduleDecidedAt)
		core.PricingScheduleTimezone = cloneRuntimeStringPointer(requestLog.PricingScheduleTimezone)
		core.PricingScheduleLocalWeekday = cloneRuntimeIntPointer(requestLog.PricingScheduleLocalWeekday)
		core.PricingScheduleLocalMinute = cloneRuntimeIntPointer(requestLog.PricingScheduleLocalMinute)
		core.PricingScheduleDigest = cloneRuntimeStringPointer(requestLog.PricingScheduleDigest)
		accountingEvent, err := gatewayaccounting.NewEvent(core)
		if err != nil {
			continue
		}
		events = append(events, accountingEvent)
	}
	return events
}

func runtimeUsageSourceFromCapture(capture runtimeResponseCapture, usage responseUsage, streamOutcome string) gatewaycore.UsageSource {
	if capture.UsageSource != "" {
		return gatewayaccounting.NormalizeUsageSource(capture.UsageSource)
	}
	return runtimeUsageSourceFromUsage(usage, streamOutcome)
}

func runtimeUsageSourceFromUsage(usage responseUsage, streamOutcome string) gatewaycore.UsageSource {
	if usage.discarded {
		return gatewaycore.UsageSourceNormalizationRejected
	}
	if !usage.hasValues() {
		return gatewaycore.UsageSourceMissing
	}
	if runtimeStreamOutcomeIsStreaming(streamOutcome) {
		return gatewaycore.UsageSourceProviderStreamTerminal
	}
	return gatewaycore.UsageSourceProvider
}

func runtimeResponseTiming(startedAt time.Time, completedAt time.Time, isStream bool, capture runtimeResponseCapture) (*int, *int) {
	var ttftMS *int
	if capture.FirstMeaningfulPayloadAt != nil {
		ttft := durationMilliseconds(capture.FirstMeaningfulPayloadAt.Sub(startedAt))
		ttftMS = &ttft
	}
	finishedAt := completedAt
	if capture.CompletedAt != nil && !capture.CompletedAt.IsZero() {
		finishedAt = capture.CompletedAt.UTC()
	}
	if !isStream {
		completionDuration := durationMilliseconds(finishedAt.Sub(startedAt))
		return ttftMS, &completionDuration
	}
	if capture.CompletedAt == nil {
		return ttftMS, nil
	}
	completionDuration := durationMilliseconds(finishedAt.Sub(startedAt))
	return ttftMS, &completionDuration
}

func runtimeStreamOutcomeForTelemetry(outcome string) string {
	switch normalized := strings.TrimSpace(outcome); normalized {
	case runtimeStreamOutcomeNotStreaming, runtimeStreamOutcomeCompleted, runtimeStreamOutcomeProviderIncomplete,
		runtimeStreamOutcomeClientDisconnected, runtimeStreamOutcomeGatewayTimeout, runtimeStreamOutcomeUpstreamReadError,
		runtimeStreamOutcomeUpstreamEndedWithoutTerminal:
		return normalized
	default:
		return runtimeStreamOutcomeUnknown
	}
}

func runtimeStreamOutcomeIsStreaming(outcome string) bool {
	return runtimeStreamOutcomeForTelemetry(outcome) != runtimeStreamOutcomeNotStreaming
}

func runtimeCapturedAuditBody(enabled bool, body []byte) *string {
	if !enabled || len(body) == 0 {
		return nil
	}
	resolved := string(body)
	return &resolved
}

// billingStateUnpricedOnly preserves the legacy unpriced-reason derivation
// for non-2xx diagnostic rows without resurrecting billable/priced flags:
// the new writer never persists billable_flag/priced_flag (Requests SPEC §3.7).
func billingStateUnpricedOnly(success bool) *string {
	if !success {
		return nil
	}
	return stringPtr("missing_pricing_template")
}
