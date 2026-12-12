# Get Connection Success Rates

[Connection success](../../backend/internal/domain/stats/throughput.go) counts completed upstream attempts per actual Terminal Target, **not** HTTP 2xx responses. Other outcomes count as errors. It reports no served-final cost. Do not invent a rate for a target absent from the sample.

Without explicit bounds the window is 24 hours, not the entire history. Check retained request coverage and latency sample counts.
