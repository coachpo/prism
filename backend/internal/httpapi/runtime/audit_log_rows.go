package runtime

import (
	"net/http"
	"unicode/utf8"

	"github.com/coachpo/prism/backend/internal/domain/safediag"
)

func buildRuntimeAuditLogRows(plan requestPlan, request *http.Request, telemetry runtimeTelemetryEnvelopeContext) []auditLogInsert {
	auditLogs := make([]auditLogInsert, 0, len(telemetry.attempts))
	requestBudgetRemaining := ingressAuditRequestBudgetBytes
	for index := range telemetry.attempts {
		attempt := telemetry.attemptContext(index)
		if !attempt.attempt.AuditEnabledAtRequest {
			continue
		}
		auditLogs = append(auditLogs, buildRuntimeAuditLogRow(plan, request, telemetry, attempt, &requestBudgetRemaining))
	}
	return auditLogs
}

func buildRuntimeAuditLogRow(plan requestPlan, request *http.Request, telemetry runtimeTelemetryEnvelopeContext, attempt runtimeTelemetryAttemptContext, requestBudgetRemaining *int64) auditLogInsert {
	scrubbedRequestURL, requestURLTruncated := safediag.ScrubRequestURL(runtimeAuditRequestURL(attempt.attempt.RequestURL, request))
	scrubbedBaseURL, baseURLTruncated := safediag.ScrubEndpointBaseURL(attempt.attempt.Connection.Endpoint.BaseURL)
	auditHeaderRules := planBlocklistSensitiveRules(plan)
	requestHeaders := marshalAuditHeaders(auditableAttemptHeaders(plan.ClientHeaders, attempt.attempt.RequestHeaders), auditHeaderRules)
	responseHeaders := marshalAuditHTTPHeaders(attempt.attempt.ResponseHeaders, auditHeaderRules)
	requestBodyBytes, requestBodyObserved, uploadEnd := auditRequestBodySnapshot(plan, attempt.attempt, request.ContentLength)
	requestBodyStoredBytes := int64(0)
	requestBodyTruncated := false
	requestBodyStatus := "not_requested"
	requestBodyLimitReason := "none"
	requestBodyEndState := ""
	requestBodyEncoding := ""
	if len(requestBodyBytes) > 0 {
		// Per-body 4 MiB cap then shared 12 MiB ingress budget in immutable
		// launch order (Requests SPEC §5.2 allocation formula).
		perBodyCap := int64(auditBodyCapBytes)
		stored := int64(len(requestBodyBytes))
		if stored > perBodyCap {
			stored = perBodyCap
		}
		if requestBudgetRemaining != nil && stored > *requestBudgetRemaining {
			stored = *requestBudgetRemaining
		}
		if requestBudgetRemaining != nil {
			*requestBudgetRemaining -= stored
		}
		if stored > 0 {
			requestBodyBytes = requestBodyBytes[:stored]
			// Charge the bounded wire prefix, not its redacted representation.
			// Incomplete image JSON must go through the same fail-closed redactor.
			if runtimeOperationCapturesImageBodies(plan.RuntimeOperation) {
				redacted := runtimeCapturedAuditRequestBodyForOperation(plan.RuntimeOperation, true, requestBodyBytes)
				requestBodyBytes = []byte(dereferenceString(redacted))
			}
		}
		switch {
		case stored == 0:
			requestBodyBytes = nil
			requestBodyStatus = "omitted_ingress_budget"
			requestBodyLimitReason = "ingress_budget"
		case len(requestBodyBytes) == 0:
			requestBodyStatus = "metadata_only"
			requestBodyEndState = uploadEnd
		default:
			requestBodyStoredBytes = stored
			requestBodyStatus = "captured"
			requestBodyEndState = uploadEnd
			requestBodyEncoding = auditPrefixEncoding(requestBodyBytes)
			if stored < requestBodyObserved {
				requestBodyStatus = "truncated"
				requestBodyTruncated = true
				switch {
				case requestBodyObserved > perBodyCap && stored >= perBodyCap:
					requestBodyLimitReason = "body_cap"
				case requestBodyObserved > perBodyCap && stored < perBodyCap:
					requestBodyLimitReason = "both"
				default:
					requestBodyLimitReason = "ingress_budget"
				}
			}
		}
	}
	responseBodyBytes := []byte(nil)
	responseBodyObserved := int64(0)
	responseBodyStoredBytes := int64(0)
	responseBodyTruncated := false
	responseBodyStatus := "not_requested"
	responseBodyLimitReason := "none"
	responseBodyEndState := ""
	responseBodyEncoding := ""
	if attempt.isWinner && attempt.attempt.AuditCaptureBodiesAtRequest {
		if telemetry.capturedResponseBody != nil {
			responseBodyBytes = []byte(*telemetry.capturedResponseBody)
		}
		responseBodyObserved = telemetry.capturedResponseObserved
		if len(responseBodyBytes) > 0 {
			responseBodyStoredBytes = telemetry.capturedResponseStored
			responseBodyStatus = "captured"
			responseBodyEndState = auditResponseEndState(telemetry.streamOutcome)
			responseBodyEncoding = auditPrefixEncoding(responseBodyBytes)
			if telemetry.capturedResponseTruncated {
				responseBodyStatus = "truncated"
				responseBodyTruncated = true
				responseBodyLimitReason = "body_cap"
			}
		} else if responseBodyObserved > 0 {
			// The image redactor discards whitespace-only responses.
			responseBodyStatus = "metadata_only"
			responseBodyEndState = auditResponseEndState(telemetry.streamOutcome)
		}
	}
	storedRequestBody := auditBodyString(requestBodyBytes)
	auditLog := auditLogInsert{
		RequestLogAttemptNumber:           attempt.attemptNumber,
		ProfileID:                         plan.ProfileID,
		ModelID:                           plan.RequestedModelID,
		EndpointID:                        attempt.attempt.Connection.Endpoint.ID,
		ConnectionID:                      attempt.attempt.Connection.ID,
		EndpointBaseURL:                   scrubbedBaseURL,
		EndpointBaseURLTruncated:          baseURLTruncated,
		EndpointDescription:               attempt.attempt.Connection.Endpoint.Name,
		RequestMethod:                     request.Method,
		RequestURL:                        scrubbedRequestURL,
		RequestURLTruncated:               requestURLTruncated,
		RequestHeaders:                    requestHeaders,
		RequestBody:                       storedRequestBody,
		RequestBodyStored:                 requestBodyStoredBytes > 0,
		ResponseStatus:                    attempt.attempt.StatusCode,
		ResponseHeaders:                   responseHeaders,
		ResponseBody:                      auditBodyString(responseBodyBytes),
		ResponseBodyStored:                responseBodyStoredBytes > 0,
		IsStream:                          telemetry.isStream,
		DurationMS:                        attempt.responseTimeMS,
		CreatedAt:                         attempt.createdAt,
		AuditEnabledAtRequest:             attempt.attempt.AuditEnabledAtRequest,
		AuditCaptureBodiesAtRequest:       attempt.attempt.AuditCaptureBodiesAtRequest,
		RowKind:                           requestLogRowKindUpstream,
		AttemptNumber:                     intPtr(attempt.attemptNumber),
		AttemptDurationMS:                 nonNegativeIntPointer(attempt.attempt.AttemptDurationMS),
		UpstreamStatusCode:                upstreamStatusPointer(attempt.attempt),
		URLScrubProvenance:                runtimeURLScrubProvenanceRuntime,
		RequestHeadersScrubProvenance:     runtimeURLScrubProvenanceRuntime,
		ResponseHeadersScrubProvenance:    runtimeURLScrubProvenanceRuntime,
		RequestHeadersCaptureStatus:       runtimeAuditHeadersCaptureStatus(requestHeaders),
		ResponseHeadersCaptureStatus:      runtimeAuditHeadersCaptureStatusOptional(responseHeaders),
		RequestHeadersCaptureLimitReason:  "none",
		ResponseHeadersCaptureLimitReason: "none",
		RequestBodyCaptureProvenance:      "runtime_bytes",
		ResponseBodyCaptureProvenance:     "runtime_bytes",
		RequestBodyCaptureStatus:          requestBodyStatus,
		ResponseBodyCaptureStatus:         responseBodyStatus,
		RequestBodyCaptureLimitReason:     requestBodyLimitReason,
		ResponseBodyCaptureLimitReason:    responseBodyLimitReason,
		RequestBodyCaptureEndState:        optionalTrimmedStringPointer(requestBodyEndState),
		ResponseBodyCaptureEndState:       optionalTrimmedStringPointer(responseBodyEndState),
		RequestBodyEncoding:               optionalTrimmedStringPointer(requestBodyEncoding),
		ResponseBodyEncoding:              optionalTrimmedStringPointer(responseBodyEncoding),
		RequestBodyBytesObserved:          int64Ptr(requestBodyObserved),
		RequestBodyBytesStored:            int64Ptr(requestBodyStoredBytes),
		ResponseBodyBytesObserved:         int64Ptr(responseBodyObserved),
		ResponseBodyBytesStored:           int64Ptr(responseBodyStoredBytes),
		RequestBodyTruncated:              requestBodyTruncated,
		ResponseBodyTruncated:             responseBodyTruncated,
	}
	return auditLog
}

func auditRequestBodySnapshot(plan requestPlan, attempt executionAttempt, contentLength int64) ([]byte, int64, string) {
	if !attempt.AuditCaptureBodiesAtRequest {
		return nil, 0, ""
	}
	if plan.streamingRequestAudit != nil {
		return plan.streamingRequestAudit.requestSnapshot(contentLength)
	}
	return attempt.RequestBody, int64(len(attempt.RequestBody)), "complete"
}

// The prefix, not the upstream media type, determines whether detail and
// comparison clients can strictly decode the retained bytes.
func auditPrefixEncoding(data []byte) string {
	if !utf8.Valid(data) {
		return "binary"
	}
	return "utf8"
}

func auditResponseEndState(outcome string) string {
	switch outcome {
	case runtimeStreamOutcomeNotStreaming, runtimeStreamOutcomeCompleted:
		return "complete"
	case runtimeStreamOutcomeProviderIncomplete, runtimeStreamOutcomeClientDisconnected:
		return outcome
	case runtimeStreamOutcomeUpstreamReadError:
		return "read_error"
	default:
		// A gateway deadline or missing terminal event does not establish
		// completion. The request log carries the more precise stream reason.
		return "unknown"
	}
}

func auditBodyString(bytes []byte) *string {
	if len(bytes) == 0 {
		return nil
	}
	resolved := string(bytes)
	return &resolved
}

// upstreamStatusPointer returns the real upstream HTTP status when response
// headers were received; transport/no-response attempts stay null (Requests
// SPEC §5.2: never copy gateway 502 into an attempt HTTP status).
func upstreamStatusPointer(attempt executionAttempt) *int {
	if !attempt.ResponseHeadersReceived {
		return nil
	}
	return intPtr(attempt.StatusCode)
}
