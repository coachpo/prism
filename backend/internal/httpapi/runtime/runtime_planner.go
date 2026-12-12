package runtime

import "net/http"

// Resolving a route claims the rotation slots for this ingress. Keep the
// resolved candidates across any subsequent request-body read.
type resolvedRequestRoute struct {
	input     requestPlanningInput
	operation resolvedRequestOperation
	target    resolvedExecutionTarget
}

func (s *Service) resolveRequestRouteFromSnapshot(request *http.Request, rawBody []byte, runtimeConfig RuntimeProxyConfigSnapshot, operationMatch RuntimeOperationMatch, activeProfileID int, snapshot *planningSnapshot) (*resolvedRequestRoute, error) {
	routingPlan, err := snapshot.compiledRoutingPlan()
	if err != nil {
		return nil, err
	}
	referenceNow, _ := runtimePlanningReferenceNowFromContext(request.Context())
	if referenceNow.IsZero() {
		return nil, &domainError{StatusCode: http.StatusServiceUnavailable, Detail: "Runtime planning reference clock unavailable"}
	}
	input := requestPlanningInput{
		Request:         request,
		RawBody:         rawBody,
		RuntimeConfig:   runtimeConfig,
		OperationMatch:  operationMatch,
		ActiveProfileID: activeProfileID,
		Snapshot:        snapshot,
		RoutingPlan:     routingPlan,
		ReferenceNow:    referenceNow,
	}
	operation, err := resolveRequestOperation(input)
	if err != nil {
		return nil, err
	}
	requestedModel, err := resolveRequestedModel(input, operation)
	if err != nil {
		return nil, err
	}
	target, err := s.resolveRequestPlanTarget(input, operation, requestedModel)
	if err != nil {
		return nil, attachRuntimePlanningFailureTelemetry(err, input, operation, requestedModel)
	}
	return &resolvedRequestRoute{input: input, operation: operation, target: target}, nil
}
