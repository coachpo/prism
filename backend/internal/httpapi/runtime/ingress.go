package runtime

import (
	"io"
	"net/http"
	"strings"

	"github.com/coachpo/prism/backend/internal/platform/bodylimits"
)

const (
	runtimeOperationNotFoundDetail          = "Runtime operation not found"
	runtimeOperationMethodNotAllowedDetail  = "Method not allowed for runtime operation"
	runtimeContentEncodingUnsupportedDetail = "Content-Encoding is not supported when custom request parameters are configured"
)

func resolveRuntimeOperationAtIngress(method string, requestPath string) (*RuntimeOperationMatch, []string) {
	if match, ok := ResolveRuntimeOperation(method, requestPath); ok {
		return &match, nil
	}
	allowedMethods := make([]string, 0, 1)
	seenMethods := map[string]struct{}{}
	for _, operation := range runtimeOperationCatalog {
		if _, ok := operation.PathMatcher.Match(requestPath); !ok {
			continue
		}
		if _, seen := seenMethods[operation.Method]; seen {
			continue
		}
		seenMethods[operation.Method] = struct{}{}
		allowedMethods = append(allowedMethods, operation.Method)
	}
	return nil, allowedMethods
}

func (s *Service) handleStreamingProxy(w http.ResponseWriter, r *http.Request) {
	if r.Body != nil {
		defer func() { _ = r.Body.Close() }()
	}
	operationMatch, allowedMethods := resolveRuntimeOperationAtIngress(r.Method, r.URL.Path)
	if len(allowedMethods) > 0 {
		w.Header().Set("Allow", strings.Join(allowedMethods, ", "))
		writeError(w, http.StatusMethodNotAllowed, "", runtimeOperationMethodNotAllowedDetail, nil)
		return
	}
	if operationMatch == nil {
		writeError(w, http.StatusNotFound, "", runtimeOperationNotFoundDetail, nil)
		return
	}

	if operationMatch.Operation.Name == runtimeOperationOpenAIModels {
		s.handleOpenAIModelsList(w, r)
		return
	}

	// Canonical accepted-operation identity: a lowercase UUIDv4 generated at
	// the runtime-operation boundary before planning. It is the grouping key
	// for all request/usage/audit rows and outbox items. Caller-supplied
	// X-Request-ID never becomes the grouping key; it is captured separately
	// as a scrubbed, bounded caller_request_id value.
	planningStartedAt := s.nowUTC()
	ingress := newRuntimeIngressContext(planningStartedAt)
	if callerRequestID := strings.TrimSpace(r.Header.Get("X-Request-ID")); callerRequestID != "" {
		ingress.callerRequestID = callerRequestID
	}
	r = r.WithContext(withRuntimeIngressContext(r.Context(), ingress))
	bindRuntimeIngressResponseID(w, ingress.ingressRequestID)

	requestBodyLimit := runtimeRequestBodyLimitBytes(operationMatch.Operation, r.Header.Get("Content-Type"))
	if !limitRuntimeRequestBody(w, r, requestBodyLimit) {
		return
	}

	plan, body, err := s.prepareProxyRequest(r, *operationMatch)
	if err != nil {
		if !bodylimits.WriteMaxBytesError(w, err, requestBodyLimit) {
			s.recordRuntimePlanningFailure(r, planningStartedAt, err)
			writeDomainError(w, err)
		}
		return
	}
	s.handlePlannedProxy(w, r, plan, body)
}

func (s *Service) prepareProxyRequest(r *http.Request, match RuntimeOperationMatch) (requestPlan, *runtimeRequestBodySource, error) {
	config := s.runtimeProxyConfigSnapshot()
	pathBound := match.Operation.ModelBindingSource == RuntimeOperationModelBindingPath
	var rawBody []byte
	var err error
	if !pathBound {
		rawBody, err = readBufferedRequestBody(r.Body)
		if err != nil {
			return requestPlan{}, nil, err
		}
	}
	profile, snapshot, err := s.cache.LoadFreshDefaultRuntimePlan(r.Context())
	if err != nil {
		return requestPlan{}, nil, runtimeSnapshotDomainError(err)
	}
	route, err := s.resolveRequestRouteFromSnapshot(r, rawBody, config, match, profile.ID, snapshot)
	if err != nil {
		return requestPlan{}, nil, err
	}

	// Path-bound operations know their targets before reading a byte. Use
	// that same order for replay, native rewrite and per-target overlays.
	var observer *geminiGenerationParamsStreamingObserver
	if pathBound {
		if route.target.requiresCustomRequestParametersOverlay() && !requestContentEncodingIsSupported(r) {
			return requestPlan{}, nil, &domainError{StatusCode: http.StatusUnsupportedMediaType, Detail: runtimeContentEncodingUnsupportedDetail}
		}
		if canStreamIncomingRequestBody(route.target, match.Operation) {
			observer, _ = newRequestGenerationParamsStreamingObserver(match.Operation)
		}
		if observer == nil {
			route.input.RawBody, err = readBufferedRequestBody(r.Body)
			if err != nil {
				return requestPlan{}, nil, err
			}
		}
	}
	plan, err := route.assemble()
	if err != nil {
		return requestPlan{}, nil, err
	}
	if observer != nil {
		plan.RequestGenerationSnapshot = observer.Snapshot
		if plan.AuditCaptureBodiesAtRequest {
			plan.streamingRequestAudit = newBoundedAuditBuffer(true)
		}
		return plan, newStreamingRuntimeRequestBodySource(r.Body, r.ContentLength, observer, plan.streamingRequestAudit), nil
	}
	return plan, newBufferedRuntimeRequestBodySource(plan.UpstreamBody), nil
}

func readBufferedRequestBody(body io.Reader) ([]byte, error) {
	rawBody, err := io.ReadAll(body)
	if err != nil && !bodylimits.IsRequestBodyTooLarge(err) {
		return nil, &domainError{StatusCode: http.StatusBadRequest, Detail: "Invalid request body"}
	}
	if len(rawBody) == 0 || err != nil {
		return nil, err
	}
	return rawBody, nil
}

func runtimeRequestBodyLimitBytes(RuntimeOperation, string) int64 {
	return bodylimits.RuntimeJSONRequestBodyLimitBytes
}

func limitRuntimeRequestBody(w http.ResponseWriter, r *http.Request, limitBytes int64) bool {
	if r == nil || limitBytes <= 0 {
		return true
	}
	if r.ContentLength > limitBytes {
		bodylimits.WriteRequestBodyTooLarge(w, limitBytes)
		return false
	}
	bodylimits.LimitRequestBody(w, r, limitBytes)
	return true
}

func requestContentEncodingIsSupported(request *http.Request) bool {
	encoding := strings.TrimSpace(request.Header.Get("Content-Encoding"))
	return encoding == "" || strings.EqualFold(encoding, "identity")
}

func canStreamIncomingRequestBody(target resolvedExecutionTarget, operation RuntimeOperation) bool {
	if operation.ModelBindingSource != RuntimeOperationModelBindingPath || !operation.Streaming {
		return false
	}
	if !strings.EqualFold(target.TargetModel.APIFamily, operation.APIFamily) {
		return false
	}
	hooks, ok := requestHooksForOperation(operation)
	return ok && hooks.NewGenerationParamsStreamingObserver != nil &&
		len(target.TerminalAttempts) == 1 && !target.requiresCustomRequestParametersOverlay()
}

// Streaming-first keeps downstream response passthrough as the default while
// buffering request bodies only for the cases that still need replayable or
// rewritable bytes: body-based model extraction, model rewrite safety, or any
// multi-connection plan that may fail over or reroute.
func (s *Service) handlePlannedProxy(w http.ResponseWriter, r *http.Request, plan requestPlan, bodySource *runtimeRequestBodySource) {
	startedAt := s.nowUTC()
	execution, err := s.executeRequest(r.Context(), r.Method, plan, r.URL.RawQuery, bodySource)
	if err != nil {
		if sizeErr, ok := bodylimits.MaxBytesError(err); ok {
			s.recordRuntimeExecutionFailure(plan, execution, r, startedAt, &domainError{
				StatusCode: http.StatusRequestEntityTooLarge, ErrorCode: bodylimits.RequestBodyTooLargeCode,
			})
			bodylimits.WriteRequestBodyTooLarge(w, sizeErr.Limit)
			return
		}
		s.recordRuntimeExecutionFailure(plan, execution, r, startedAt, err)
		writeDomainError(w, err)
		return
	}
	defer func() { _ = execution.Response.Body.Close() }()
	s.writeProxyResponse(w, r, plan, execution, startedAt)
}
