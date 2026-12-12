package gemini

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"math"
	"strconv"
	"strings"

	"github.com/coachpo/prism/backend/internal/gateway/provider"
)

// ReadStreamGenerateContentArray decodes one response at a time. Usage is a
// cumulative snapshot, not a delta. Only trust it after the entire array has
// closed, even if an earlier element already reported usage.
func ReadStreamGenerateContentArray(reader io.Reader, observe func(map[string]any)) provider.StreamResult {
	decoder := json.NewDecoder(reader)
	decoder.UseNumber()
	if token, err := decoder.Token(); err != nil || token != json.Delim('[') {
		return provider.StreamResult{}
	}
	var result provider.StreamResult
	for decoder.More() {
		var payload map[string]any
		if err := decoder.Decode(&payload); err != nil || payload == nil {
			return provider.StreamResult{}
		}
		if isStreamError(payload) {
			// Earlier chunks may have reported provisional counts.
			return provider.StreamResult{TerminalSignal: StreamTerminalProviderIncomplete}
		}
		if observe != nil {
			observe(payload)
		}
		raw, present := payload["usageMetadata"]
		if !present {
			raw, present = payload["usage_metadata"]
		}
		if present {
			// A malformed snapshot supersedes an earlier provisional one.
			// Only a chunk with no usage field leaves the previous snapshot intact.
			result.Usage = arrayUsageSnapshot(raw)
		}
		if present || payload["done"] == true {
			result.Completed = true
			result.TerminalSignal = StreamTerminalCompleted
		}
	}
	if token, err := decoder.Token(); err != nil || token != json.Delim(']') {
		return provider.StreamResult{}
	}
	if _, err := decoder.Token(); err != io.EOF {
		return provider.StreamResult{}
	}
	return result
}

func arrayUsageSnapshot(raw any) provider.UsageEnvelope {
	metadata, ok := raw.(map[string]any)
	if !ok {
		return provider.UsageEnvelope{NormalizationRejected: true}
	}
	// Both individual counters and a derived total must fit the telemetry
	// integer fields. A malformed explicit total must not become an omitted one.
	invalid := false
	usage := parseUsageMetadata(metadata, OperationStreamGenerateContent, func(value any) *int {
		if value == nil {
			return nil
		}
		n, ok := value.(json.Number)
		if !ok {
			invalid = true
			return nil
		}
		count := arrayTokenCount(n)
		if count == nil {
			invalid = true
		}
		return count
	})
	if invalid || intValue(usage.TotalTokens) > math.MaxInt32 {
		return provider.UsageEnvelope{NormalizationRejected: true}
	}
	return usage
}

// Count decimal places exactly: float64 can round a fractional count into
// an integer. Bound the digit count before expanding any exponent.
func arrayTokenCount(number json.Number) *int {
	mantissa, power := number.String(), "0"
	if i := strings.IndexAny(mantissa, "eE"); i >= 0 {
		mantissa, power = mantissa[:i], mantissa[i+1:]
	}
	whole, fraction, _ := strings.Cut(mantissa, ".")
	digits := strings.TrimLeft(whole+fraction, "0")
	if strings.Trim(digits, "-0") == "" {
		return new(int)
	}
	exponent, err := strconv.ParseInt(power, 10, 32)
	if err != nil {
		return nil
	}
	width := int64(len(digits)-len(fraction)) + exponent
	significant := strings.TrimRight(digits, "0")
	if width < int64(len(significant)) || width > 10 {
		return nil
	}
	value, err := strconv.ParseUint(significant+strings.Repeat("0", int(width)-len(significant)), 10, 31)
	if err != nil {
		return nil
	}
	count := int(value)
	return &count
}

func isStreamError(payload map[string]any) bool {
	if payload["type"] == "error" {
		return true
	}
	switch value := payload["error"].(type) {
	case map[string]any:
		return true
	case string:
		return strings.TrimSpace(value) != ""
	}
	return false
}

func usageMetadata(payload map[string]any) (map[string]any, bool) {
	metadata, ok := payload["usageMetadata"].(map[string]any)
	if !ok {
		metadata, ok = payload["usage_metadata"].(map[string]any)
	}
	return metadata, ok
}

func ParseStreamGenerateContent(streamBody []byte) (provider.UsageEnvelope, bool, string) {
	if bytes.HasPrefix(bytes.TrimSpace(streamBody), []byte("[")) {
		result := ReadStreamGenerateContentArray(bytes.NewReader(streamBody), nil)
		return result.Usage, result.Completed, result.TerminalSignal
	}
	usage := provider.UsageEnvelope{}
	completed := false
	terminal := StreamTerminalNone
	scanner := bufio.NewScanner(bytes.NewReader(streamBody))
	dataLines := make([]string, 0, 1)
	flush := func() {
		if len(dataLines) == 0 {
			return
		}
		payload := map[string]any{}
		if err := json.Unmarshal([]byte(strings.Join(dataLines, "\n")), &payload); err == nil {
			usage = MergeStreamGenerateContentUsage(usage, payload)
			if IsStreamGenerateContentTerminal(payload) {
				completed = true
				terminal = StreamTerminalCompleted
			}
		}
		dataLines = dataLines[:0]
	}
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			flush()
			continue
		}
		if value, ok := strings.CutPrefix(line, "data:"); ok {
			dataLines = append(dataLines, strings.TrimSpace(value))
		}
	}
	flush()
	return usage, completed, terminal
}

func MergeStreamGenerateContentUsage(current provider.UsageEnvelope, payload map[string]any) provider.UsageEnvelope {
	if current.NormalizationRejected {
		return current
	}
	usagePayload, ok := usageMetadata(payload)
	if !ok {
		return current
	}
	return mergeUsage(current, ParseUsageMetadata(usagePayload, OperationStreamGenerateContent))
}

func IsStreamGenerateContentTerminal(payload map[string]any) bool {
	if done, _ := payload["done"].(bool); done {
		return true
	}
	_, ok := usageMetadata(payload)
	return ok
}

func mergeUsage(current provider.UsageEnvelope, parsed provider.UsageEnvelope) provider.UsageEnvelope {
	if current.NormalizationRejected || parsed.NormalizationRejected {
		return provider.UsageEnvelope{NormalizationRejected: true}
	}
	if parsed.InputTokens != nil {
		current.InputTokens = parsed.InputTokens
	}
	if parsed.OutputTokens != nil {
		current.OutputTokens = parsed.OutputTokens
	}
	if parsed.TotalTokens != nil {
		current.TotalTokens = parsed.TotalTokens
	}
	if parsed.CacheReadInputTokens != nil {
		current.CacheReadInputTokens = parsed.CacheReadInputTokens
	}
	if parsed.ReasoningTokens != nil {
		current.ReasoningTokens = parsed.ReasoningTokens
	}
	return normalizeGenerationUsage(current, OperationStreamGenerateContent)
}
