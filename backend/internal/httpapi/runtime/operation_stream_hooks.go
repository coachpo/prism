package runtime

import (
	"io"

	"github.com/coachpo/prism/backend/internal/gateway/provider"
	anthropicprovider "github.com/coachpo/prism/backend/internal/gateway/provider/anthropic"
	geminiprovider "github.com/coachpo/prism/backend/internal/gateway/provider/gemini"
)

type operationStreamTerminalClassifier func(string, map[string]any) sseTerminalSignal
type operationStreamUsageMerger func(runtimeUsageNormalizationRule, *responseUsage, string, map[string]any)
type operationStreamOutputObservation struct {
	VisibleOutput     bool
	ReasoningObserved bool
}

type operationStreamOutputEventCollector func(event string, payload map[string]any) operationStreamOutputObservation

type operationStreamHooks struct {
	Provider               string
	Kind                   operationResponseKind
	UsageRule              runtimeUsageNormalizationRule
	CompleteOnDoneSentinel bool
	ClassifyTerminalSignal operationStreamTerminalClassifier
	MergeUsage             operationStreamUsageMerger
	ReadJSONArray          func(io.Reader, func(map[string]any)) provider.StreamResult
	// CollectOutputEvent is the operation's strict output classifier. Visible
	// text/tool increments qualify as delivery evidence; reasoning is tracked
	// separately so providers that do not split reasoning usage can fail closed.
	// Usage, terminal, control, and image payloads never qualify.
	CollectOutputEvent operationStreamOutputEventCollector
}

var operationStreamHooksByCollectionID = map[string]operationStreamHooks{
	"openai.chat_completions": {
		Provider:               "openai",
		Kind:                   operationResponseKindTextGeneration,
		UsageRule:              runtimeUsageRuleOpenAIChatCompletions,
		CompleteOnDoneSentinel: true,
		MergeUsage:             mergeOpenAIChatCompletionsStreamUsage,
		CollectOutputEvent:     collectOpenAIChatCompletionsOutputEvent,
	},
	"openai.responses": {
		Provider:               "openai",
		Kind:                   operationResponseKindTextGeneration,
		UsageRule:              runtimeUsageRuleOpenAIResponses,
		ClassifyTerminalSignal: classifyOpenAIResponsesStreamTerminal,
		MergeUsage:             mergeOpenAIResponsesStreamUsage,
		CollectOutputEvent:     collectOpenAIResponsesOutputEvent,
	},
	runtimeHookCollectionOpenAIImagesGeneration: {
		Provider:               "openai",
		Kind:                   operationResponseKindImageGeneration,
		UsageRule:              runtimeUsageRuleOpenAIImages,
		ClassifyTerminalSignal: classifyOpenAIImagesGenerationStreamTerminal,
		MergeUsage:             mergeOpenAIImagesStreamUsage,
	},
	runtimeHookCollectionOpenAIImagesEdit: {
		Provider:               "openai",
		Kind:                   operationResponseKindImageGeneration,
		UsageRule:              runtimeUsageRuleOpenAIImages,
		ClassifyTerminalSignal: classifyOpenAIImagesEditStreamTerminal,
		MergeUsage:             mergeOpenAIImagesStreamUsage,
	},
	"anthropic.messages": {
		Provider:               "anthropic",
		Kind:                   operationResponseKindTextGeneration,
		UsageRule:              runtimeUsageRuleAnthropicMessages,
		ClassifyTerminalSignal: classifyAnthropicMessagesStreamTerminal,
		MergeUsage:             mergeAnthropicMessagesStreamUsage,
		CollectOutputEvent:     collectAnthropicMessagesOutputEvent,
	},
	"gemini.stream_generate_content": {
		Provider:               "gemini",
		Kind:                   operationResponseKindTextGeneration,
		UsageRule:              runtimeUsageRuleGeminiStreamGenerateContent,
		ClassifyTerminalSignal: classifyGeminiStreamGenerateContentTerminal,
		MergeUsage:             mergeGeminiStreamGenerateContentUsage,
		ReadJSONArray:          geminiprovider.ReadStreamGenerateContentArray,
		CollectOutputEvent:     collectGeminiStreamGenerateContentOutputEvent,
	},
}

func streamHooksForOperation(operation RuntimeOperation) (operationStreamHooks, bool) {
	hookCollectionID := operation.HookCollectionID
	if hookCollectionID == "" {
		hookCollectionID = operation.Name
	}
	hooks, ok := operationStreamHooksByCollectionID[hookCollectionID]
	return hooks, ok
}

func streamHooksForProxyResponse(operation RuntimeOperation, isStreamingRequest bool) (operationStreamHooks, bool) {
	if !isStreamingRequest {
		return operationStreamHooks{}, false
	}
	return streamHooksForOperation(operation)
}

func (hooks operationStreamHooks) terminalSignal(event string, payload map[string]any) sseTerminalSignal {
	if hooks.ClassifyTerminalSignal == nil {
		return sseTerminalSignalNone
	}
	return hooks.ClassifyTerminalSignal(event, payload)
}

func (hooks operationStreamHooks) mergeUsage(usage *responseUsage, event string, payload map[string]any) {
	if hooks.MergeUsage == nil || usage == nil {
		return
	}
	hooks.MergeUsage(hooks.UsageRule, usage, event, payload)
}

func (hooks operationStreamHooks) collectOutputEvent(event string, payload map[string]any) operationStreamOutputObservation {
	if hooks.CollectOutputEvent == nil {
		return operationStreamOutputObservation{}
	}
	return hooks.CollectOutputEvent(event, payload)
}

func classifyOpenAIResponsesStreamTerminal(event string, payload map[string]any) sseTerminalSignal {
	switch event {
	case "response.incomplete", "response.failed":
		return sseTerminalSignalProviderIncomplete
	case "response.completed":
		return sseTerminalSignalCompleted
	}
	switch payloadType, _ := payload["type"].(string); payloadType {
	case "response.incomplete", "response.failed":
		return sseTerminalSignalProviderIncomplete
	case "response.completed":
		return sseTerminalSignalCompleted
	default:
		return sseTerminalSignalNone
	}
}

// Image streams emit `*.partial_image` events until a single terminal
// `*.completed` event that carries the final image and the usage object. There
// is no incomplete or failed terminal event in the image stream contract, so
// only the completed signal is classified; an aborted stream is classified by
// the shared SSE outcome logic instead.
const (
	openAIImagesGenerationCompletedEvent = "image_generation.completed"
	openAIImagesEditCompletedEvent       = "image_edit.completed"
)

func classifyOpenAIImagesGenerationStreamTerminal(event string, payload map[string]any) sseTerminalSignal {
	return classifyOpenAIImagesStreamTerminal(openAIImagesGenerationCompletedEvent, event, payload)
}

func classifyOpenAIImagesEditStreamTerminal(event string, payload map[string]any) sseTerminalSignal {
	return classifyOpenAIImagesStreamTerminal(openAIImagesEditCompletedEvent, event, payload)
}

func classifyOpenAIImagesStreamTerminal(completedEvent string, event string, payload map[string]any) sseTerminalSignal {
	if isOpenAIImagesCompletedStreamEvent(completedEvent, event, payload) {
		return sseTerminalSignalCompleted
	}
	return sseTerminalSignalNone
}

// The terminal event is recognised from the SSE `event:` name or, when the
// upstream omits it, from the payload's own `type` discriminator.
func isOpenAIImagesCompletedStreamEvent(completedEvent string, event string, payload map[string]any) bool {
	if event == completedEvent {
		return true
	}
	payloadType, _ := payload["type"].(string)
	return payloadType == completedEvent
}

// mergeOpenAIImagesStreamUsage reads usage from either image terminal event.
// Both operations share one merger because ImagesUsage is identical in shape
// and only the event name differs; partial-image events carry no usage.
func mergeOpenAIImagesStreamUsage(rule runtimeUsageNormalizationRule, usage *responseUsage, event string, payload map[string]any) {
	if !isOpenAIImagesCompletedStreamEvent(openAIImagesGenerationCompletedEvent, event, payload) &&
		!isOpenAIImagesCompletedStreamEvent(openAIImagesEditCompletedEvent, event, payload) {
		return
	}
	if usagePayload, ok := runtimeUsagePayloadFromCarrier(payload, runtimeUsageCarrierRootUsage); ok {
		usage.mergeRuntimeUsagePayload(rule, runtimeUsageCarrierRootUsage, usagePayload)
	}
}

func classifyAnthropicMessagesStreamTerminal(event string, payload map[string]any) sseTerminalSignal {
	if anthropicprovider.IsMessagesStreamTerminal(event, payload) {
		return sseTerminalSignalCompleted
	}
	return sseTerminalSignalNone
}

func classifyGeminiStreamGenerateContentTerminal(_ string, payload map[string]any) sseTerminalSignal {
	if geminiprovider.IsStreamGenerateContentTerminal(payload) {
		return sseTerminalSignalCompleted
	}
	return sseTerminalSignalNone
}

func mergeOpenAIChatCompletionsStreamUsage(rule runtimeUsageNormalizationRule, usage *responseUsage, _ string, payload map[string]any) {
	if !isOpenAIChatCompletionsFinalUsageChunk(payload) {
		return
	}
	if usagePayload, ok := runtimeUsagePayloadFromCarrier(payload, runtimeUsageCarrierRootUsage); ok {
		usage.mergeRuntimeUsagePayload(rule, runtimeUsageCarrierRootUsage, usagePayload)
	}
}

func isOpenAIChatCompletionsFinalUsageChunk(payload map[string]any) bool {
	if _, ok := runtimeUsagePayloadFromCarrier(payload, runtimeUsageCarrierRootUsage); !ok {
		return false
	}
	choices, ok := payload["choices"].([]any)
	if !ok {
		return false
	}
	if len(choices) == 0 {
		return true
	}
	for _, choice := range choices {
		choicePayload, ok := choice.(map[string]any)
		if !ok || !hasOpenAIChatCompletionsTerminalFinishReason(choicePayload) {
			return false
		}
	}
	return true
}

func hasOpenAIChatCompletionsTerminalFinishReason(choice map[string]any) bool {
	if finishReason, ok := choice["finish_reason"].(string); ok && finishReason != "" {
		return true
	}
	finishReason, ok := choice["finishReason"].(string)
	return ok && finishReason != ""
}

func mergeOpenAIResponsesStreamUsage(rule runtimeUsageNormalizationRule, usage *responseUsage, event string, payload map[string]any) {
	// response.incomplete (for example max_output_tokens) and response.failed
	// carry the same final usage as response.completed, and the provider bills it.
	if classifyOpenAIResponsesStreamTerminal(event, payload) == sseTerminalSignalNone {
		return
	}
	if usagePayload, ok := runtimeUsagePayloadFromCarrier(payload, runtimeUsageCarrierRootUsage); ok {
		usage.mergeRuntimeUsagePayload(rule, runtimeUsageCarrierRootUsage, usagePayload)
	}
	if usagePayload, ok := runtimeUsagePayloadFromCarrier(payload, runtimeUsageCarrierResponseUsage); ok {
		usage.mergeRuntimeUsagePayload(rule, runtimeUsageCarrierResponseUsage, usagePayload)
	}
}

func mergeAnthropicMessagesStreamUsage(_ runtimeUsageNormalizationRule, usage *responseUsage, event string, payload map[string]any) {
	if usage == nil {
		return
	}
	merged := anthropicprovider.MergeMessagesStreamUsage(providerUsageEnvelope(*usage), event, payload)
	*usage = responseUsageFromProviderUsageEnvelope(merged)
}

func mergeGeminiStreamGenerateContentUsage(_ runtimeUsageNormalizationRule, usage *responseUsage, _ string, payload map[string]any) {
	if usage == nil {
		return
	}
	merged := geminiprovider.MergeStreamGenerateContentUsage(providerUsageEnvelope(*usage), payload)
	*usage = responseUsageFromProviderUsageEnvelope(merged)
}
