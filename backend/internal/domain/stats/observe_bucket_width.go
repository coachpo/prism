package stats

import (
	"fmt"
	"strings"
	"time"
)

type seriesInterval struct {
	name    string
	size    time.Duration
	literal string
}

// seriesIntervals is ordered from the finest to the coarsest bucket width.
var seriesIntervals = []seriesInterval{
	{"5m", 5 * time.Minute, "5 minutes"},
	{"15m", 15 * time.Minute, "15 minutes"},
	{"1h", time.Hour, "1 hour"},
	{"6h", 6 * time.Hour, "6 hours"},
	{"1d", 24 * time.Hour, "1 day"},
	{"1w", 7 * 24 * time.Hour, "7 days"},
	{"1mo", 30 * 24 * time.Hour, "30 days"},
	{"1y", 365 * 24 * time.Hour, "365 days"},
}

const hourlyIntervalIndex = 2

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
		for _, candidate := range seriesIntervals[hourlyIntervalIndex:] {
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
	last := len(seriesIntervals) - 1
	for _, interval := range seriesIntervals[hourlyIntervalIndex:last] {
		if span <= time.Duration(maxBuckets)*interval.size {
			return interval.name, interval.size
		}
	}
	return seriesIntervals[last].name, seriesIntervals[last].size
}

func bucketDurationLiteral(duration time.Duration) string {
	for _, interval := range seriesIntervals {
		if interval.size == duration {
			return interval.literal
		}
	}
	return seriesIntervals[hourlyIntervalIndex].literal
}
