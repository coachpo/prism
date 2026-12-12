package runtime

// Rewrite only the chosen model; preserve nested property order and numeric literals.
// Keep planning and response rewriting out of this boundary.
// Leave malformed input intact for the caller’s error classification.
// Treat returned bytes as immutable; unchanged or invalid input can alias the original.
import (
	"encoding/json"
	"strings"

	"github.com/coachpo/prism/backend/internal/gateway/provider"
)

func extractModelFromBody(rawBody []byte) string {
	if len(rawBody) == 0 {
		return ""
	}
	var payload map[string]any
	if err := json.Unmarshal(rawBody, &payload); err != nil {
		return ""
	}
	modelID, _ := payload["model"].(string)
	return strings.TrimSpace(modelID)
}

func rewriteModelInBody(rawBody []byte, targetModelID string) []byte {
	if len(rawBody) == 0 {
		return rawBody
	}
	rewritten, ok := provider.ReplaceJSONModel(rawBody, targetModelID)
	if !ok {
		return rawBody
	}
	return rewritten
}

func rewriteModelInPath(requestPath string, originalModel string, targetModel string) string {
	if originalModel == targetModel {
		return requestPath
	}
	return strings.Replace(requestPath, "/models/"+originalModel, "/models/"+targetModel, 1)
}
