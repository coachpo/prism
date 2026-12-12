package runtime

import (
	"fmt"
	"slices"
	"time"
)

// Telemetry outbox item split (Requests SPEC §5.1): the single metadata item per
// ingress never carries raw audit bodies or header blocks. Each request body,
// the final response body, and each launched attempt's irreversibly scrubbed
// header pair is a separate durable artifact item with a stable identity:
//
//	metadata : {profile_id, ingress_request_id, schema_version=2}
//	artifact: {profile_id, ingress_request_id, component_key, artifact_kind}
//
// component_key is `launch:<immutable launch ordinal>` for upstream attempts
// and a stable row-kind key for diagnostic components. The DB UNIQUE
// constraints plus opaque item IDs make enqueue retries idempotent; no bare
// INSERT can create a second ingress metadata row.

// Artifact kinds for runtime_telemetry_artifacts.artifact_kind.
const (
	artifactKindRequestBody  = "request_body"
	artifactKindResponseBody = "response_body"
	artifactKindHeaders      = "headers"
)

// artifactComponentKeyPrefix is the stable upstream launch key prefix.
const artifactComponentKeyPrefix = "launch:"

// outboxMetadataPayload is the serialized core of the unique metadata item. It
// contains the full request/usage/accounting facts and the audit presentation
// metadata, but never raw bodies or pre-scrub header values.
type outboxMetadataPayload struct {
	Envelope  runtimeTelemetryEnvelope   `json:"envelope"`
	Artifacts []outboxArtifactDescriptor `json:"artifacts,omitempty"`
}

// outboxArtifactDescriptor describes one durable artifact item (the bytes live in
// the artifact table, never in the metadata payload).
type outboxArtifactDescriptor struct {
	ComponentKey            string    `json:"component_key"`
	ArtifactKind            string    `json:"artifact_kind"`
	RequestLogAttemptNumber int       `json:"request_log_attempt_number"`
	ProfileID               int       `json:"profile_id"`
	IngressRequestID        string    `json:"ingress_request_id"`
	CreatedAt               time.Time `json:"created_at"`
}

// outboxArtifactPayload is the serialized body of one artifact item.
type outboxArtifactPayload struct {
	// The artifact kind identifies the direction. JSON encodes []byte as
	// base64 so NUL and incomplete UTF-8 prefixes survive PostgreSQL jsonb.
	Body                              []byte  `json:"body_base64,omitempty"`
	RequestHeaders                    *string `json:"request_headers,omitempty"`
	ResponseHeaders                   *string `json:"response_headers,omitempty"`
	ObservedBytes                     int64   `json:"observed_bytes"`
	StoredBytes                       int64   `json:"stored_bytes"`
	Truncated                         bool    `json:"truncated"`
	Encoding                          *string `json:"encoding,omitempty"`
	CaptureStatus                     *string `json:"capture_status,omitempty"`
	CaptureLimitReason                *string `json:"capture_limit_reason,omitempty"`
	CaptureEndState                   *string `json:"capture_end_state,omitempty"`
	RequestBodyTruncated              bool    `json:"request_body_truncated,omitempty"`
	ResponseBodyTruncated             bool    `json:"response_body_truncated,omitempty"`
	RequestHeadersScrubProvenance     string  `json:"request_headers_scrub_provenance,omitempty"`
	ResponseHeadersScrubProvenance    string  `json:"response_headers_scrub_provenance,omitempty"`
	RequestHeadersCaptureStatus       string  `json:"request_headers_capture_status,omitempty"`
	ResponseHeadersCaptureStatus      string  `json:"response_headers_capture_status,omitempty"`
	RequestHeadersCaptureLimitReason  string  `json:"request_headers_capture_limit_reason,omitempty"`
	ResponseHeadersCaptureLimitReason string  `json:"response_headers_capture_limit_reason,omitempty"`
	RequestHeadersTruncated           bool    `json:"request_headers_truncated,omitempty"`
	ResponseHeadersTruncated          bool    `json:"response_headers_truncated,omitempty"`
	RequestHeadersEntriesObserved     *int    `json:"request_headers_entries_observed,omitempty"`
	RequestHeadersEntriesStored       *int    `json:"request_headers_entries_stored,omitempty"`
	ResponseHeadersEntriesObserved    *int    `json:"response_headers_entries_observed,omitempty"`
	ResponseHeadersEntriesStored      *int    `json:"response_headers_entries_stored,omitempty"`
	RequestHeadersBytesObserved       *int64  `json:"request_headers_bytes_observed,omitempty"`
	RequestHeadersBytesStored         *int64  `json:"request_headers_bytes_stored,omitempty"`
	ResponseHeadersBytesObserved      *int64  `json:"response_headers_bytes_observed,omitempty"`
	ResponseHeadersBytesStored        *int64  `json:"response_headers_bytes_stored,omitempty"`
}

// splitEnvelopeIntoOutboxItems splits a runtime telemetry envelope into one
// metadata payload (no raw bodies/headers) plus artifact descriptors whose
// bytes are written separately. The audit metadata rows keep their non-raw
// fields in the envelope; the raw body/header columns are cleared from the
// envelope copy before it enters the metadata payload.
func splitEnvelopeIntoOutboxItems(envelope runtimeTelemetryEnvelope) (outboxMetadataPayload, []envelopeArtifactSplit) {
	metadata := outboxMetadataPayload{Envelope: envelope}
	// A scheduled retry reuses the intent after a failed enqueue. Clearing
	// fields on its shared slice would erase the next attempt's artifacts.
	metadata.Envelope.AuditLogs = slices.Clone(envelope.AuditLogs)
	splits := make([]envelopeArtifactSplit, 0, len(envelope.AuditLogs)*2)
	// Clear raw body/header content from the metadata envelope copy.
	for index := range metadata.Envelope.AuditLogs {
		auditLog := metadata.Envelope.AuditLogs[index]
		attemptNumber := auditLog.RequestLogAttemptNumber
		componentKey := fmt.Sprintf("%s%d", artifactComponentKeyPrefix, attemptNumber)
		descriptor := outboxArtifactDescriptor{
			ComponentKey:            componentKey,
			ProfileID:               auditLog.ProfileID,
			IngressRequestID:        envelope.UsageEvent.IngressRequestID,
			RequestLogAttemptNumber: attemptNumber,
			CreatedAt:               auditLog.CreatedAt,
		}
		// Headers artifact (scrubbed representation only).
		headersPayload := outboxArtifactPayload{
			RequestHeaders:                    auditHeadersJSONPtr(auditLog.RequestHeaders),
			ResponseHeaders:                   auditLog.ResponseHeaders,
			RequestHeadersScrubProvenance:     auditLog.RequestHeadersScrubProvenance,
			ResponseHeadersScrubProvenance:    auditLog.ResponseHeadersScrubProvenance,
			RequestHeadersCaptureStatus:       auditLog.RequestHeadersCaptureStatus,
			ResponseHeadersCaptureStatus:      auditLog.ResponseHeadersCaptureStatus,
			RequestHeadersCaptureLimitReason:  auditLog.RequestHeadersCaptureLimitReason,
			ResponseHeadersCaptureLimitReason: auditLog.ResponseHeadersCaptureLimitReason,
		}
		headersDescriptor := descriptor
		headersDescriptor.ArtifactKind = artifactKindHeaders
		splits = append(splits, envelopeArtifactSplit{Descriptor: headersDescriptor, Payload: headersPayload})
		metadata.Artifacts = append(metadata.Artifacts, headersDescriptor)

		// Request body artifact (exact stored raw prefix).
		if auditLog.RequestBody != nil {
			requestDescriptor := descriptor
			requestDescriptor.ArtifactKind = artifactKindRequestBody
			requestPayload := outboxArtifactPayload{
				Body:               []byte(*auditLog.RequestBody),
				ObservedBytes:      derefInt64(auditLog.RequestBodyBytesObserved),
				StoredBytes:        derefInt64(auditLog.RequestBodyBytesStored),
				Truncated:          auditLog.RequestBodyTruncated,
				Encoding:           auditLog.RequestBodyEncoding,
				CaptureStatus:      optionalStringPtr(auditLog.RequestBodyCaptureStatus),
				CaptureLimitReason: optionalStringPtr(auditLog.RequestBodyCaptureLimitReason),
				CaptureEndState:    auditLog.RequestBodyCaptureEndState,
			}
			splits = append(splits, envelopeArtifactSplit{Descriptor: requestDescriptor, Payload: requestPayload})
			metadata.Artifacts = append(metadata.Artifacts, requestDescriptor)
		}

		// Final response body artifact (only the final attempt may carry one).
		if auditLog.ResponseBody != nil {
			responseDescriptor := descriptor
			responseDescriptor.ArtifactKind = artifactKindResponseBody
			responsePayload := outboxArtifactPayload{
				Body:               []byte(*auditLog.ResponseBody),
				ObservedBytes:      derefInt64(auditLog.ResponseBodyBytesObserved),
				StoredBytes:        derefInt64(auditLog.ResponseBodyBytesStored),
				Truncated:          auditLog.ResponseBodyTruncated,
				Encoding:           auditLog.ResponseBodyEncoding,
				CaptureStatus:      optionalStringPtr(auditLog.ResponseBodyCaptureStatus),
				CaptureLimitReason: optionalStringPtr(auditLog.ResponseBodyCaptureLimitReason),
				CaptureEndState:    auditLog.ResponseBodyCaptureEndState,
			}
			splits = append(splits, envelopeArtifactSplit{Descriptor: responseDescriptor, Payload: responsePayload})
			metadata.Artifacts = append(metadata.Artifacts, responseDescriptor)
		}

		// Clear raw bytes from the envelope copy that enters the metadata
		// payload: the metadata item must never carry raw bodies or headers.
		metadata.Envelope.AuditLogs[index].RequestHeaders = ""
		metadata.Envelope.AuditLogs[index].ResponseHeaders = nil
		metadata.Envelope.AuditLogs[index].RequestBody = nil
		metadata.Envelope.AuditLogs[index].ResponseBody = nil
	}
	return metadata, splits
}

type envelopeArtifactSplit struct {
	Descriptor outboxArtifactDescriptor
	Payload    outboxArtifactPayload
}

func auditHeadersJSONPtr(serialized string) *string {
	if serialized == "" || serialized == "{}" {
		return nil
	}
	return &serialized
}

func derefInt64(value *int64) int64 {
	if value == nil {
		return 0
	}
	return *value
}

func optionalStringPtr(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

type storedArtifactSplit struct {
	Descriptor outboxArtifactDescriptor
	Payload    struct {
		outboxArtifactPayload
		// Existing pending jobs store literal text, even when it happens to
		// be valid base64. Only the distinct body_base64 key is decoded.
		RequestBody  *string `json:"request_body"`
		ResponseBody *string `json:"response_body"`
	}
}

func (artifact *storedArtifactSplit) body() *string {
	if artifact.Payload.Body != nil {
		return stringPtr(string(artifact.Payload.Body))
	}
	if artifact.Descriptor.ArtifactKind == artifactKindRequestBody {
		return artifact.Payload.RequestBody
	}
	return artifact.Payload.ResponseBody
}

// mergeArtifactsIntoEnvelope reattaches scrubbed header/body artifacts to the
// audit rows of the envelope after materialization began (stable-key merge).
func mergeArtifactsIntoEnvelope(envelope *runtimeTelemetryEnvelope, artifacts []storedArtifactSplit) {
	for index := range envelope.AuditLogs {
		attemptNumber := envelope.AuditLogs[index].RequestLogAttemptNumber
		componentKey := fmt.Sprintf("%s%d", artifactComponentKeyPrefix, attemptNumber)
		for _, artifact := range artifacts {
			if artifact.Descriptor.ComponentKey != componentKey {
				continue
			}
			auditLog := &envelope.AuditLogs[index]
			switch artifact.Descriptor.ArtifactKind {
			case artifactKindHeaders:
				auditLog.RequestHeaders = derefString(artifact.Payload.RequestHeaders)
				auditLog.ResponseHeaders = artifact.Payload.ResponseHeaders
				auditLog.RequestHeadersScrubProvenance = artifact.Payload.RequestHeadersScrubProvenance
				auditLog.ResponseHeadersScrubProvenance = artifact.Payload.ResponseHeadersScrubProvenance
				auditLog.RequestHeadersCaptureStatus = artifact.Payload.RequestHeadersCaptureStatus
				auditLog.ResponseHeadersCaptureStatus = artifact.Payload.ResponseHeadersCaptureStatus
				auditLog.RequestHeadersCaptureLimitReason = artifact.Payload.RequestHeadersCaptureLimitReason
				auditLog.ResponseHeadersCaptureLimitReason = artifact.Payload.ResponseHeadersCaptureLimitReason
			case artifactKindRequestBody:
				auditLog.RequestBody = artifact.body()
				auditLog.RequestBodyBytesObserved = int64Ptr(artifact.Payload.ObservedBytes)
				auditLog.RequestBodyBytesStored = int64Ptr(artifact.Payload.StoredBytes)
				auditLog.RequestBodyTruncated = artifact.Payload.Truncated
				auditLog.RequestBodyEncoding = artifact.Payload.Encoding
				auditLog.RequestBodyCaptureStatus = derefString(artifact.Payload.CaptureStatus)
				auditLog.RequestBodyCaptureLimitReason = derefString(artifact.Payload.CaptureLimitReason)
				auditLog.RequestBodyCaptureEndState = artifact.Payload.CaptureEndState
			case artifactKindResponseBody:
				auditLog.ResponseBody = artifact.body()
				auditLog.ResponseBodyBytesObserved = int64Ptr(artifact.Payload.ObservedBytes)
				auditLog.ResponseBodyBytesStored = int64Ptr(artifact.Payload.StoredBytes)
				auditLog.ResponseBodyTruncated = artifact.Payload.Truncated
				auditLog.ResponseBodyEncoding = artifact.Payload.Encoding
				auditLog.ResponseBodyCaptureStatus = derefString(artifact.Payload.CaptureStatus)
				auditLog.ResponseBodyCaptureLimitReason = derefString(artifact.Payload.CaptureLimitReason)
				auditLog.ResponseBodyCaptureEndState = artifact.Payload.CaptureEndState
			}
		}
	}
}

func derefString(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
