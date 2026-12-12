package stats

import (
	"testing"
	"time"
)

func TestResolveSeriesIntervalBoundsBucketCount(t *testing.T) {
	from := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	day := 24 * time.Hour
	tests := []struct {
		interval string
		span     time.Duration
		want     string
	}{
		{"auto", 0, "5m"},
		{"auto", time.Hour, "5m"},
		{"auto", 6 * time.Hour, "15m"},
		{"auto", day, "1h"},
		{"auto", 7 * day, "6h"},
		{"auto", 30 * day, "6h"},
		{"auto", 125 * time.Hour, "1h"},
		{"auto", 125 * day, "1d"},
		{"auto", 167 * day, "1d"},
		{"5m", 6 * time.Hour, "5m"},
		{"1h", 7 * day, "1h"},
		{"5m", 30 * day, "6h"},
	}
	for _, test := range tests {
		name, size, err := ResolveSeriesInterval(test.interval, from, from.Add(test.span))
		if err != nil || name != test.want || test.span/size > seriesMaxBuckets {
			t.Errorf("interval %s over %s: got %s (%s) err=%v, want %s", test.interval, test.span, name, size, err, test.want)
		}
	}
}

func TestBoundedIntervalCountsPartialBuckets(t *testing.T) {
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		span time.Duration
		want string
	}{
		{0, "1h"},
		{120 * time.Hour, "1h"},
		{120*time.Hour + time.Nanosecond, "6h"},
		{120 * 30 * 24 * time.Hour, "1mo"},
		{120*30*24*time.Hour + time.Second, "1y"},
	} {
		if got, _ := resolveBoundedInterval(from, from.Add(tc.span), 120); got != tc.want {
			t.Errorf("120 buckets over %s: got %s, want %s", tc.span, got, tc.want)
		}
	}
}
