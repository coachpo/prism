package contracttest

import (
	"net/http"
	"reflect"
	"testing"
)

func TestOpenAIImageOperationsChange(t *testing.T) {
	h := newEndpointConnectionContractHarness(t)
	profile := modelLoadDefaultProfileID(t, h)
	strategy := modelInsertLoadbalanceStrategy(t, h, profile, "Image containment")
	create := func(name string, images any) int {
		t.Helper()
		body := openAIModelBody(strategy, name, map[string]any{"openai_image_operations": images})
		return jsonInt(t, modelMutationModel(t, h, profile, http.MethodPost, "/api/models", body, http.StatusCreated)["id"])
	}
	owner := create("owner", "generations")
	endpoint := modelInsertEndpoint(t, h, profile, "Images")
	addTerminal := func(id int) map[string]any {
		t.Helper()
		return connectionMutationConnection(t, modelResponse(t, h, profile, http.MethodPost, modelPath(id)+"/connections", map[string]any{"endpoint_id": endpoint, "is_active": false, "openai_text_capability": "dual_native"}))
	}
	t.Run("clearing the only image capability names its referrer", func(t *testing.T) {
		imageOnly := func(name string) int {
			t.Helper()
			body := openAIModelBody(strategy, name, map[string]any{"openai_accepted_format": nil, "openai_image_operations": "edits"})
			return jsonInt(t, modelMutationModel(t, h, profile, http.MethodPost, "/api/models", body, http.StatusCreated)["id"])
		}
		child := imageOnly("image-child")
		// Keep the absent text mode explicit; the contract harness supplies a
		// default text mode for OpenAI updates that omit it.
		clear := map[string]any{"openai_image_operations": nil, "openai_accepted_format": nil}
		assertStatus(t, modelResponse(t, h, profile, http.MethodPut, modelPath(child), clear), http.StatusBadRequest)
		modelInsertModelTarget(t, h, profile, imageOnly("image-parent"), child, 0, false)
		got := modelJSON[map[string]any](t, h, profile, http.MethodPut, modelPath(child), clear, http.StatusConflict)
		if got["code"] != "openai_image_operations_conflict" || !reflect.DeepEqual(asMap(t, got["details"])["referring_model_ids"], []any{"image-parent"}) {
			t.Fatalf("missing image-only referrer: %v", got)
		}
	})
	t.Run("clearing text alone still reports a persisted relation conflict", func(t *testing.T) {
		id := create("clear-text-only", nil)
		addTerminal(id)
		response := modelResponse(t, h, profile, http.MethodPut, modelPath(id), map[string]any{"openai_accepted_format": nil})
		assertErrorResponse(t, response, http.StatusConflict, "Cannot change openai_accepted_format while connection access targets exist with a different openai_text_capability")
		assertStoredModelMode(t, h, id, "dual_native")
	})
	t.Run("text-only terminal cannot serve images", func(t *testing.T) {
		id := create("text-only", nil)
		terminal := addTerminal(id)
		assertStatus(t, modelResponse(t, h, profile, http.MethodPut, modelPath(id), map[string]any{"openai_image_operations": "edits"}), http.StatusConflict)
		both := modelJSON[map[string]any](t, h, profile, http.MethodPut, modelPath(id), map[string]any{
			"openai_accepted_format": nil, "openai_image_operations": "edits",
		}, http.StatusConflict)
		if both["code"] != "openai_image_operations_conflict" {
			t.Fatalf("missing image references on combined change: %v", both)
		}
		conflicts := asMap(t, both["details"])["terminal_targets"].([]any)
		if len(conflicts) != 1 || asMap(t, conflicts[0])["id"] != terminal["id"] {
			t.Fatalf("wrong terminal targets on combined change: %v", conflicts)
		}
	})
	conn := addTerminal(owner)
	modelInsertModelTarget(t, h, profile, owner, create("narrow", "generations"), 1, false)
	modelInsertModelTarget(t, h, profile, owner, create("wide", "generations_and_edits"), 2, true)
	// A second connection on the same endpoint is compatible. Only the first
	// position should be identified, not the endpoint as a whole.
	connectionMutationConnection(t, modelResponse(t, h, profile, http.MethodPost, modelPath(owner)+"/connections", map[string]any{
		"endpoint_id": endpoint, "openai_text_capability": "dual_native", "openai_image_capability": "generations_and_edits",
	}))
	modelInsertModelTarget(t, h, profile, create("parent", "generations"), owner, 0, false)
	modelInsertModelTarget(t, h, profile, create("text", nil), owner, 0, true)

	for _, tc := range []struct {
		name              string
		next              any
		inbound, outbound bool
	}{
		{"expand", "generations_and_edits", false, true},
		{"switch", "edits", true, true},
		{"clear", nil, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := modelJSON[map[string]any](t, h, profile, http.MethodPut, modelPath(owner), map[string]any{"openai_image_operations": tc.next}, http.StatusConflict)
			want := map[string]any{"referring_model_ids": []any{}, "target_model_ids": []any{}, "terminal_targets": []any{}}
			if tc.inbound {
				want["referring_model_ids"] = []any{"parent"}
			}
			if tc.outbound {
				want["target_model_ids"] = []any{"narrow"}
				want["terminal_targets"] = []any{map[string]any{"id": conn["id"], "endpoint_name": "Images", "position": float64(0)}}
			}
			if got["code"] != "openai_image_operations_conflict" || !reflect.DeepEqual(got["details"], want) {
				t.Fatalf("unexpected conflict: %+v, want %+v", got, want)
			}
			stored := modelJSON[map[string]any](t, h, profile, http.MethodGet, modelPath(owner), nil, http.StatusOK)
			if stored["openai_image_operations"] != "generations" {
				t.Fatal("conflicting change persisted")
			}
		})
	}

	flexible := create("flexible", "generations_and_edits")
	modelInsertModelTarget(t, h, profile, flexible, create("superset", "generations_and_edits"), 0, true)
	for _, next := range []any{"edits", nil, "generations"} {
		modelMutationModel(t, h, profile, http.MethodPut, modelPath(flexible), map[string]any{"openai_image_operations": next}, http.StatusOK)
	}
}
