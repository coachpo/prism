package stats

import (
	"fmt"
	"strings"
	"time"
)

type seriesInterval struct {
	name string
	size time.Duration
}

// seriesIntervals is ordered from the finest to the coarsest bucket width.
var seriesIntervals = []seriesInterval{
	{"5m", 5 * time.Minute}, {"15m", 15 * time.Minute}, {"1h", time.Hour}, {"6h", 6 * time.Hour},
	{"1d", 24 * time.Hour}, {"1w", 7 * 24 * time.Hour}, {"1mo", 30 * 24 * time.Hour}, {"1y", 365 * 24 * time.Hour},
}

// seriesMaxBuckets bounds every series so the bucket statement needs no row
// limit that could silently drop the tail of a chart.
const seriesMaxBuckets = 400

// ResolveSeriesInterval resolves a series interval into a concrete bucket
// size. interval=auto prefers the finest width from 1h up that yields 24..120
// buckets; when none does, it takes the coarsest width that still yields at
// least 24 buckets (at most a few hundred), or 5m for a short span. An
// explicit width that would exceed seriesMaxBuckets is coarsened to the finest
// width within it; the result reports the width actually used. A zero-length
// span is the query context's empty half-open interval for a domain with no
// retained rows; it resolves to the finest bucket and yields an empty chart,
// not an error.
func ResolveSeriesInterval(interval string, from time.Time, to time.Time) (string, time.Duration, error) {
	span := to.Sub(from)
	if span < 0 {
		return "", 0, &HTTPError{StatusCode: 422, Detail: "invalid_time_range"}
	}
	normalized := strings.TrimSpace(interval)
	if normalized == "" || normalized == "auto" {
		for _, candidate := range seriesIntervals[2:] {
			if buckets := span / candidate.size; buckets >= 24 && buckets <= 120 {
				return candidate.name, candidate.size, nil
			}
		}
		for index := len(seriesIntervals) - 1; index >= 0; index-- {
			if candidate := seriesIntervals[index]; span/candidate.size >= 24 {
				return candidate.name, candidate.size, nil
			}
		}
		return seriesIntervals[0].name, seriesIntervals[0].size, nil
	}
	for index, candidate := range seriesIntervals {
		if candidate.name != normalized {
			continue
		}
		for _, coarser := range seriesIntervals[index:] {
			if span/coarser.size <= seriesMaxBuckets {
				return coarser.name, coarser.size, nil
			}
		}
		last := seriesIntervals[len(seriesIntervals)-1]
		return last.name, last.size, nil
	}
	return "", 0, &HTTPError{StatusCode: 422, Detail: fmt.Sprintf("unknown interval %q", normalized)}
}

// resolveBoundedInterval keeps hourly buckets while the window fits maxBuckets
// of them and otherwise widens to the finest usage-series interval that does.
// The width alone bounds a statement binned by it, so that statement carries
// no row limit that could cut off its newest buckets.
func resolveBoundedInterval(from time.Time, to time.Time, maxBuckets int) (string, time.Duration) {
	span := to.Sub(from)
	for _, interval := range []struct {
		name string
		size time.Duration
	}{
		{"1h", time.Hour}, {"6h", 6 * time.Hour}, {"1d", 24 * time.Hour},
		{"1w", 7 * 24 * time.Hour}, {"1mo", 30 * 24 * time.Hour},
	} {
		if span <= time.Duration(maxBuckets)*interval.size {
			return interval.name, interval.size
		}
	}
	return "1y", 365 * 24 * time.Hour
}

func bucketDurationLiteral(duration time.Duration) string {
	switch duration {
	case 5 * time.Minute:
		return "5 minutes"
	case 15 * time.Minute:
		return "15 minutes"
	case time.Hour:
		return "1 hour"
	case 6 * time.Hour:
		return "6 hours"
	case 24 * time.Hour:
		return "1 day"
	case 7 * 24 * time.Hour:
		return "7 days"
	case 30 * 24 * time.Hour:
		return "30 days"
	case 365 * 24 * time.Hour:
		return "365 days"
	default:
		return "1 hour"
	}
}
