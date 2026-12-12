# Ingress-chain read-path benchmark

> **读取时机**：更改入口链读取路径或性能测量之前。
>
> **适用路径**：`backend/internal/domain/stats/request_logs_chain*.go`、`backend/internal/httpapi/management/stats/ingress_chain_query.go`、`backend/tests/perf/**`

CI does not run the [benchmark harness](../tests/perf/bench.sh).

Run the harness by hand before and after an ingress-chain read-path change and
keep both sets of numbers.

## Running it

```bash
cd backend/tests/perf
./bench.sh up      # benchmark PostgreSQL + migrations
./bench.sh load    # generate and load the corpus
./bench.sh api     # end-to-end API timings
./bench.sh explain # auto_explain plans for the same statements
./bench.sh down    # tear everything down
```

`./bench.sh all` runs through API timings but does not run `down`. See the
header of `bench.sh`. A quick smoke run:

```bash
BENCH_DAYS=3 BENCH_PER_DAY=2000 ./bench.sh all
```

For concurrent or independent runs, set `BENCH_CONTAINER`, `BENCH_WORK_DIR`,
`BENCH_PORT`, and `BENCH_API_PORT` to names/paths/ports owned by that run.
`up` replaces its named container and `down` removes its work directory; do not
point these knobs at someone else’s resources.

Requirements: Docker, Go, Python 3, curl and GNU-compatible `date -d` on `PATH` for [API timings](../tests/perf/api_suite.sh).

## Fixture Contract

The synthetic corpus includes realistic partitions and a mix of single-attempt, failover and failed ingress chains. Use the same corpus for before/after runs. [Fixture generation](../tests/perf/generate_load.py) and [load lifecycle](../tests/perf/bench.sh) are authoritative; run the load through the harness so coverage is rebuilt before measuring.

## Reading the output

`./bench.sh api` reports the first sample separately from the median: a cold
plan cache, planning time across many partitions, and per-execution JIT
compilation all show up in the spread rather than the mean. Deep-pagination
rows exist to expose per-page recomputation, which page 1 hides by
construction.

`./bench.sh explain` captures plans with `auto_explain` over the real API
surface instead of a hand-copied SQL suite: a copy drifts from the Go query
builders as soon as either changes, and a drifted plan is worse than none.

## Historical reference measurements

The WSL2 results and interpretations below are historical. The repository does not include raw samples or attest to current timings.

Measured on 30 days x 35k ingresses (1,075,260 `request_logs` rows across 45
partitions, 1,050,000 usage events), stock `shared_buffers=128MB` /
`work_mem=4MB`, tmpfs storage, WSL2. Median of six samples per case; "before"
is v1.1.10 and "after" is the ingress-chain read-path change, both run
back to back against the same corpus. These are shape indicators, not
thresholds — absolute numbers depend on the host.

| Case | Before | After |
| --- | --- | --- |
| 24h window, page 1 | 859 ms | 92 ms |
| 7d window, page 1 | 498 ms | 304 ms |
| 30d window, page 1 | 1836 ms | 1559 ms |
| 30d window, page 5 | 2169 ms | 1558 ms |
| 7d + 5xx row filter | 596 ms | 317 ms |
| 7d + 2xx row filter | 4256 ms | 543 ms |
| 7d + final_result filter | 633 ms | 354 ms |
| exact ingress, no window | 63 ms | 85 ms |
| attempts view, 7d, limit 100 | 16 ms | 15 ms |

- Paging is now flat. Before, page 5 cost more than page 1 because the outer
  set was re-derived from a whole-window aggregate on every page; the keyset
  walk reads only the rows it returns.
- The remaining cost on a wide window is the full-cohort totals, an exact
  aggregate over every retained row in the window. At 30 days that is about
  1.5 s of the 1.56 s, and it is the same on every page. Measured
  alternatives on this corpus: the current group-then-sum takes 1.92 s,
  `COUNT(DISTINCT ingress_request_id)` 1.87 s, a flat row aggregate 195 ms,
  and the ingress count read from `usage_request_events` 152 ms. Only the last
  pair is cheap, and it stops counting chains that have no usage event, so the
  totals would no longer match the item list.
- The exact-ingress read costs about 20 ms more than before: it now probes
  `usage_request_events` and `request_logs` instead of only `request_logs`,
  once per partition. The cost grows with the partition count, not the row
  count.
