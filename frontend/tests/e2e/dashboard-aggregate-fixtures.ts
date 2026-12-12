import type {
  DashboardMetricSnapshot,
  DashboardRecentActivityItem,
  DashboardRecentActivityResponse,
  DashboardRoutingHealthMap,
  DashboardSnapshot,
  ModelMetricsBatchResponse,
  ScopeCaliber,
  ScopeMetricBlock,
  StatGroup,
} from "../../src/lib/types";

export const dashboardAggregateTimestamp = "2026-04-11T00:00:00Z";

const qualityWindow = {
  requested_preset: "custom", from_time: "2026-04-10T00:00:00Z", to_time: dashboardAggregateTimestamp,
  retention_from_time: null, source: "raw", complete: true, gaps: [],
};
const sampleWindow = { ...qualityWindow, requested_preset: "30d", from_time: "2026-03-12T00:00:00Z" };
const noSamples = {
  observation_count: 0, latency_sample_count: 0, latency_missing_count: 0,
  cost_sample_count: 0, cost_missing_count: 0,
};
const ingress: ScopeCaliber = {
  scope: "ingress", grain: "ingress_request", identity_basis: "ingress_model_id",
  outcome_basis: "final_result", latency_basis: "ingress_end_to_end",
  cost_basis: "served_final_trusted_cost", datasets: ["usage_request_events"],
};
const finalExecution: ScopeCaliber = {
  ...ingress,
  scope: "final_execution", grain: "finalized_execution", identity_basis: "final_target_model_id",
  latency_basis: "final_attempt_duration", datasets: ["usage_request_events", "request_logs"],
};
const routeAttempt: ScopeCaliber = {
  scope: "route_attempt", grain: "upstream_attempt", identity_basis: "attempt_target_model_id",
  outcome_basis: "attempt_result", latency_basis: "attempt_duration",
  cost_basis: "none", datasets: ["request_logs"],
};

export function emptyModelMetrics(modelIds: string[]): ModelMetricsBatchResponse {
  const ids = [...new Set(modelIds.map((id) => id.trim()).filter(Boolean))];
  if (!ids.length) return { items: [], coverage: { quality: {}, spending: {} } };
  const block = (caliber: ScopeCaliber): ScopeMetricBlock => ({
    request_count: 0, success_rate: null, p95_latency_ms: null, caliber, samples: noSamples,
  });
  return {
    items: ids.map((model_id) => ({
      model_id,
      ingress: block(ingress),
      final_execution: block(finalExecution),
      route_attempt: block(routeAttempt),
    })),
    coverage: {
      quality: { usage_request_events: qualityWindow, request_logs: qualityWindow },
      spending: { usage_request_events: sampleWindow },
    },
  };
}

type DashboardSnapshotOptions = {
  apiFamilyRows?: StatGroup[];
  metricSnapshot?: Partial<DashboardMetricSnapshot>;
  routingHealthMap?: DashboardRoutingHealthMap;
  samples?: DashboardSnapshot["samples"];
  sourceWatermark?: DashboardSnapshot["source_watermark"];
};
export function createRoutingHealthMap(): DashboardRoutingHealthMap {
  return {
    nodes: [
      {
        id: "endpoint-201",
        name: "Endpoint A",
        kind: "endpoint",
        label: "Endpoint A",
        sublabel: "https://endpoint-a.example",
        endpointId: 201,
        modelId: null,
        modelConfigId: null,
        activeConnectionCount: 1,
        activeTerminalTargetCount: 1,
        trafficRequestCount24h: 42,
        requestCount24h: 42,
        successCount24h: 41,
        errorCount24h: 1,
        successRate24h: 97.6,
      },
      {
        id: "model-101",
        name: "Model A",
        kind: "model",
        label: "Model A",
        sublabel: "model-a",
        endpointId: null,
        modelId: "model-a",
        modelConfigId: 101,
        activeConnectionCount: 1,
        activeTerminalTargetCount: 1,
        trafficRequestCount24h: 42,
        requestCount24h: 42,
        successCount24h: 41,
        errorCount24h: 1,
        successRate24h: 97.6,
      },
    ],
    links: [
      {
        id: "endpoint-201:model-101",
        sourceNodeId: "endpoint-201",
        targetNodeId: "model-101",
        modelId: "model-a",
        modelLabel: "Model A",
        modelConfigId: 101,
        endpointId: 201,
        endpointLabel: "Endpoint A",
        activeConnectionCount: 1,
        activeTerminalTargetCount: 1,
        trafficRequestCount24h: 42,
        requestCount24h: 42,
        successCount24h: 41,
        errorCount24h: 1,
        successRate24h: 97.6,
      },
    ],
    endpointCount: 1,
    modelCount: 1,
    activeConnectionTotal: 1,
    activeTerminalTargetTotal: 1,
    trafficRequestTotal24h: 42,
  };
}

export function createEmptyRoutingHealthMap(): DashboardRoutingHealthMap {
  return {
    nodes: [],
    links: [],
    endpointCount: 0,
    modelCount: 0,
    activeConnectionTotal: 0,
    activeTerminalTargetTotal: 0,
    trafficRequestTotal24h: 0,
  };
}

export function createDashboardRecentActivityItem(
  overrides: Partial<DashboardRecentActivityItem> = {},
): DashboardRecentActivityItem {
  return {
    request_log_id: 301,
    created_at: dashboardAggregateTimestamp,
    ingress_model_id: "model-a",
    ingress_model_label: "Model A",
    attempt_target_model_id: null,
    attempt_target_model_label: null,
    endpoint_id: 201,
    endpoint_label: "Endpoint A",
    status_code: 200,
    response_time_ms: 640,
    ttft_ms: 80,
    completion_duration_ms: 240,
    is_stream: false,
    stream_outcome: "not_streaming",
    total_tokens: 120,
    total_cost_user_currency_micros: 250000,
    pricing_status: "priced",
    unpriced_reason: null,
    report_currency_symbol: "$",
    ...overrides,
  };
}

export function createDashboardRecentActivityResponse(
  items: DashboardRecentActivityItem[] = [createDashboardRecentActivityItem()],
): DashboardRecentActivityResponse {
  return {
    generated_at: dashboardAggregateTimestamp,
    activity_watermark: {
      latest_request_log_created_at: items[0]?.created_at ?? null,
      latest_request_log_id: items[0]?.request_log_id ?? null,
    },
    caliber: routeAttempt,
    dataset_coverage: {
      request_logs: {
        ...qualityWindow,
        requested_preset: "all",
        from_time: items.length ? qualityWindow.from_time : dashboardAggregateTimestamp,
      },
    },
    samples: { ...noSamples, observation_count: items.length },
    items,
  };
}

export function createDashboardSnapshot(
  options: DashboardSnapshotOptions = {},
): DashboardSnapshot {
  return {
    generated_at: dashboardAggregateTimestamp,
    snapshot_revision: "01J2DASHBOARD000000000000",
    source_watermark: options.sourceWatermark ?? {
      latest_usage_event_created_at: dashboardAggregateTimestamp,
      latest_usage_event_id: 42,
    },
    coverage_24h: {
      from: qualityWindow.from_time,
      to: dashboardAggregateTimestamp,
    },
    coverage_30d: {
      from: sampleWindow.from_time,
      to: dashboardAggregateTimestamp,
    },
    health: {
      lag_seconds: 0,
      stale: false,
      stale_after_seconds: 120,
    },
    metric_snapshot: {
      active_models: 1,
      average_rpm: 1.2,
      average_rpm_request_total: 42,
      avg_latency: 123,
      error_rate: 2.4,
      p95_latency: 180,
      priced_request_count: 41,
      stream_share: 0,
      success_rate: 97.6,
      total_models: 1,
      total_requests: 42,
      unpriced_request_count: 0,
      ...options.metricSnapshot,
    },
    api_family_rows: options.apiFamilyRows ?? [],
    routing_health_map: options.routingHealthMap ?? createRoutingHealthMap(),
    caliber: ingress,
    dataset_coverage: { usage_request_events: qualityWindow },
    samples: options.samples ?? {
      ...noSamples, observation_count: 42, latency_sample_count: 42, cost_sample_count: 41,
    },
    routing_health_caliber: finalExecution,
  };
}
export function createEmptyDashboardSnapshot(): DashboardSnapshot {
  return createDashboardSnapshot({
    sourceWatermark: { latest_usage_event_created_at: null, latest_usage_event_id: null },
    samples: noSamples,
    metricSnapshot: {
      active_models: 0,
      average_rpm: 0,
      average_rpm_request_total: 0,
      avg_latency: null,
      error_rate: null,
      p95_latency: null,
      priced_request_count: 0,
      stream_share: 0,
      success_rate: null,
      total_models: 0,
      total_requests: 0,
      unpriced_request_count: 0,
    },
    routingHealthMap: createEmptyRoutingHealthMap(),
  });
}
