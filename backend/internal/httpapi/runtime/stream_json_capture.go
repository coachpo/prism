package runtime

import (
	"bufio"
	"context"
	"io"
	"time"
)

func proxyPassthroughResponse(ctx context.Context, plan requestPlan, dst io.Writer, src io.Reader, contentType string, now func() time.Time, captureAuditBody bool) (runtimeResponseCapture, error) {
	hooks, ok := streamHooksForProxyResponse(plan.RuntimeOperation, plan.IsStreamingRequest)
	if !ok || hooks.ReadJSONArray == nil || !responseMayContainJSONUsage(contentType) {
		return proxyNonEventResponseAndCaptureByOperation(plan.RuntimeOperation, dst, src, contentType, now, captureAuditBody)
	}

	// Forward the wire bytes as they arrive, including whitespace and data
	// beyond a malformed element. JSON framing is only for observation.
	relay := jsonStreamRelay{src: src, dst: dst, audit: newBoundedAuditBuffer(captureAuditBody)}
	reader := bufio.NewReader(&relay)
	var result runtimeResponseCapture
	if startsJSONObject(reader) {
		// A single JSON response still uses the operation's root usage parser.
		result, _ = proxyNonEventResponseAndCaptureByOperation(plan.RuntimeOperation, io.Discard, reader, contentType, now, false)
	} else {
		capture := sseCompletedResponseCapture{streamHooks: hooks}
		stream := hooks.ReadJSONArray(reader, func(payload map[string]any) {
			// Array elements may carry only response IDs, usage or model
			// metadata. Use the operation's output evidence, not arbitrary strings.
			observation := hooks.collectOutputEvent("", payload)
			capture.observeOutput(observation, now(), observation.VisibleOutput || observation.ReasoningObserved)
		})
		if stream.Completed || stream.TerminalSignal == runtimeStreamOutcomeProviderIncomplete {
			completedAt := now()
			capture.completedAt = &completedAt
			capture.terminalSignal = sseTerminalSignalCompleted
			if !stream.Completed {
				capture.terminalSignal = sseTerminalSignalProviderIncomplete
			}
			capture.usage = responseUsageFromProviderUsageEnvelope(stream.Usage)
			capture.completedResponse = buildUsageBodyFromResponseUsage(capture.usage)
		}
		_, _ = io.Copy(io.Discard, reader)
		result = capture.runtimeResponseCapture(classifySSEStreamOutcome(ctx, capture.terminalSignal, relay.readErr, relay.writeErr))
		// Canonicalization clears rejected counts. Keep the provider's rejection
		// evidence for accounting only if the entire snapshot was delivered.
		if result.StreamOutcome == runtimeStreamOutcomeCompleted && capture.usage.discarded {
			result.UsageSource = runtimeUsageSourceFromUsage(capture.usage, result.StreamOutcome)
		}
	}
	result.AuditBody, result.AuditBodyObserved, result.AuditBodyStored, result.AuditBodyTruncated = relay.audit.snapshot()
	if relay.writeErr != nil {
		return result, relay.writeErr
	}
	if relay.readErr == io.EOF {
		return result, nil
	}
	return result, relay.readErr
}

func startsJSONObject(reader *bufio.Reader) bool {
	for {
		first, err := reader.ReadByte()
		if err != nil {
			return false
		}
		if !isJSONWhitespace(first) {
			_ = reader.UnreadByte()
			return first == '{'
		}
	}
}

// Keep transport errors separate from syntax errors and from each other:
// the decoder can read ahead or stop before consuming the whole response.
type jsonStreamRelay struct {
	src      io.Reader
	dst      io.Writer
	audit    *boundedAuditBuffer
	readErr  error
	writeErr error
}

func (r *jsonStreamRelay) Read(p []byte) (int, error) {
	if r.readErr != nil || r.writeErr != nil {
		return 0, io.EOF
	}
	n, err := r.src.Read(p)
	r.readErr = err
	if n > 0 {
		written, writeErr := r.dst.Write(p[:n])
		_, _ = r.audit.Write(p[:written])
		if writeErr == nil && written != n {
			writeErr = io.ErrShortWrite
		}
		if writeErr != nil {
			r.writeErr = writeErr
			return written, writeErr
		}
	}
	return n, err
}
