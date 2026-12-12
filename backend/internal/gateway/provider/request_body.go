package provider

import (
	"bytes"
	"encoding/json"
)

// ReplaceJSONModel returns body with its top-level "model" member set to
// modelID. Every other member keeps its raw JSON: decoding the whole body into
// Go values would sort nested object keys (schema property order steers
// OpenAI Structured Outputs), round integers above 2^53 and escape HTML
// characters. ok is false when body is not a JSON object.
func ReplaceJSONModel(body []byte, modelID string) ([]byte, bool) {
	var members map[string]json.RawMessage
	if err := json.Unmarshal(body, &members); err != nil || members == nil {
		return nil, false
	}
	model, ok := EncodeJSON(modelID)
	if !ok {
		return nil, false
	}
	members["model"] = model
	return EncodeJSON(members)
}

// EncodeJSON encodes value as compact JSON without escaping HTML characters,
// so raw members of a forwarded request body keep their text.
func EncodeJSON(value any) ([]byte, bool) {
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		return nil, false
	}
	return bytes.TrimSuffix(buffer.Bytes(), []byte("\n")), true
}
