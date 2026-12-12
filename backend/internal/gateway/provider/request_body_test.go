package provider

import "testing"

func TestReplaceJSONModelKeepsOtherMembersVerbatim(t *testing.T) {
	body := `{"model":"client","seed":9007199254740993,"response_format":{"json_schema":{"schema":{"properties":{"reasoning":{"type":"string"},"answer":{"type":"string"}}}}},"messages":[{"role":"user","content":"a<b & c"}]}`
	want := `{"messages":[{"role":"user","content":"a<b & c"}],"model":"target","response_format":{"json_schema":{"schema":{"properties":{"reasoning":{"type":"string"},"answer":{"type":"string"}}}}},"seed":9007199254740993}`

	got, ok := ReplaceJSONModel([]byte(body), "target")
	if !ok || string(got) != want {
		t.Fatalf("expected only the model member to change, got ok=%t body=%s", ok, got)
	}
}

func TestReplaceJSONModelRejectsNonObjects(t *testing.T) {
	for _, body := range []string{`not json`, `null`, `[{"model":"client"}]`, `"client"`} {
		if got, ok := ReplaceJSONModel([]byte(body), "target"); ok {
			t.Fatalf("expected %s to be left to the caller, got %s", body, got)
		}
	}
}
