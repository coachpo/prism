package runtime

// Buffer before any replay: a streaming ingress can be consumed only once.
// Observe streamed Gemini parameters in transit; use each final body for buffered attempts.
// Keep sources request-local and close a stream after transport finishes with it.
import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"sync"
)

type runtimeRequestBodySource struct {
	bufferedBody         []byte
	streamingBody        io.ReadCloser
	streamingContentSize int64
	useStreamingBody     bool

	mu       sync.Mutex
	consumed bool
}

func newBufferedRuntimeRequestBodySource(body []byte) *runtimeRequestBodySource {
	return &runtimeRequestBodySource{bufferedBody: body}
}

func newStreamingRuntimeRequestBodySource(body io.ReadCloser, contentLength int64, observer *geminiGenerationParamsStreamingObserver, audit *boundedAuditBuffer) *runtimeRequestBodySource {
	if body != nil {
		body = &observedRequestBody{ReadCloser: body, generation: observer, audit: audit}
	}
	return &runtimeRequestBodySource{
		streamingBody:        body,
		streamingContentSize: contentLength,
		useStreamingBody:     true,
	}
}

// Both observers see only bytes read by the transport. Neither may drain the
// upload after an early upstream response or require a second pass.
type observedRequestBody struct {
	io.ReadCloser
	generation *geminiGenerationParamsStreamingObserver
	audit      *boundedAuditBuffer
}

func (body *observedRequestBody) Read(payload []byte) (int, error) {
	n, err := body.ReadCloser.Read(payload)
	body.audit.observe(payload[:n], err)
	body.generation.Observe(payload[:n])
	if err == io.EOF {
		body.generation.Finish()
	}
	return n, err
}

func (source *runtimeRequestBodySource) Open() (io.ReadCloser, int64, error) {
	if source == nil {
		return http.NoBody, 0, nil
	}
	if !source.useStreamingBody {
		return io.NopCloser(bytes.NewReader(source.bufferedBody)), int64(len(source.bufferedBody)), nil
	}
	source.mu.Lock()
	defer source.mu.Unlock()
	if source.consumed {
		return nil, 0, fmt.Errorf("runtime request body already consumed")
	}
	source.consumed = true
	if source.streamingBody == nil {
		return http.NoBody, 0, nil
	}
	return source.streamingBody, source.streamingContentSize, nil
}
