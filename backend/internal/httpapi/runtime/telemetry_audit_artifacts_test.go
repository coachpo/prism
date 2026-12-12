package runtime

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestAuditArtifactRetryKeepsOriginalBytesOutsideMetadata(t *testing.T) {
	request, response := "request\xff\x00", "response\xe4\xb8"
	envelope := runtimeTelemetryEnvelope{AuditLogs: []auditLogInsert{{
		RequestLogAttemptNumber: 1, RequestBody: &request, ResponseBody: &response, RequestHeaders: "[]",
	}}}
	metadata, first := splitEnvelopeIntoOutboxItems(envelope)
	if row := metadata.Envelope.AuditLogs[0]; row.RequestBody != nil || row.ResponseBody != nil || row.RequestHeaders != "" {
		t.Fatal("body and header content must stay out of metadata")
	}
	_, retry := splitEnvelopeIntoOutboxItems(envelope)
	if !reflect.DeepEqual(first, retry) {
		t.Error("retrying the same intent changed the audit artifacts")
	}
	for _, split := range first {
		raw, err := json.Marshal(split.Payload)
		if err != nil {
			t.Fatal(err)
		}
		stored := storedArtifactSplit{Descriptor: split.Descriptor}
		if err := json.Unmarshal(raw, &stored.Payload); err != nil {
			t.Fatal(err)
		}
		mergeArtifactsIntoEnvelope(&metadata.Envelope, []storedArtifactSplit{stored})
	}
	row := metadata.Envelope.AuditLogs[0]
	if row.RequestBody == nil || *row.RequestBody != request || row.ResponseBody == nil || *row.ResponseBody != response {
		t.Error("stored audit prefixes must survive JSON encoding byte-for-byte")
	}
}

func TestAuditArtifactsDrainQueuedTextWithoutGuessingBase64(t *testing.T) {
	envelope := runtimeTelemetryEnvelope{AuditLogs: []auditLogInsert{{RequestLogAttemptNumber: 1}}}
	for kind, raw := range map[string]string{
		"request_body":  `{"request_body":"YWJj","stored_bytes":4}`,
		"response_body": `{"response_body":"中文","stored_bytes":6}`,
	} {
		stored := storedArtifactSplit{Descriptor: outboxArtifactDescriptor{ComponentKey: "launch:1", ArtifactKind: kind}}
		if err := json.Unmarshal([]byte(raw), &stored.Payload); err != nil {
			t.Fatal(err)
		}
		mergeArtifactsIntoEnvelope(&envelope, []storedArtifactSplit{stored})
	}
	if row := envelope.AuditLogs[0]; dereferenceString(row.RequestBody) != "YWJj" || dereferenceString(row.ResponseBody) != "中文" {
		t.Fatal("pending text artifacts must materialize as originally stored")
	}
}
