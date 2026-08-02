package service

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func mustParseRFC3339(t *testing.T, s string) time.Time {
	t.Helper()
	tm, err := time.Parse(time.RFC3339, s)
	require.NoError(t, err)
	return tm
}

func TestResolveLocalDateAt(t *testing.T) {
	tests := []struct {
		name     string
		nowUTC   string
		timezone string
		want     string
	}{
		{
			name:     "UTC instant just before midnight is still previous day in New York",
			nowUTC:   "2026-03-02T02:30:00Z",
			timezone: "America/New_York",
			want:     "2026-03-01",
		},
		{
			name:     "same instant is already next day in Tokyo",
			nowUTC:   "2026-03-02T02:30:00Z",
			timezone: "Asia/Tokyo",
			want:     "2026-03-02",
		},
		{
			name:     "far-ahead offset (UTC+14) rolls to next calendar day before UTC does",
			nowUTC:   "2026-01-15T23:30:00Z",
			timezone: "Pacific/Kiritimati",
			want:     "2026-01-16",
		},
		{
			name:     "invalid IANA name falls back to UTC instead of erroring",
			nowUTC:   "2026-06-15T12:00:00Z",
			timezone: "Not/ARealZone",
			want:     "2026-06-15",
		},
		{
			name:     "empty timezone falls back to UTC",
			nowUTC:   "2026-06-15T12:00:00Z",
			timezone: "",
			want:     "2026-06-15",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := resolveLocalDateAt(mustParseRFC3339(t, tc.nowUTC), tc.timezone)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestParseDoodleDateAt(t *testing.T) {
	t.Run("today is allowed", func(t *testing.T) {
		now := mustParseRFC3339(t, "2026-06-15T12:00:00Z")
		got, err := parseDoodleDateAt(now, "2026-06-15", "UTC")
		require.NoError(t, err)
		assert.Equal(t, 2026, got.Year())
		assert.Equal(t, time.June, got.Month())
		assert.Equal(t, 15, got.Day())
	})

	t.Run("past date is allowed (backfill)", func(t *testing.T) {
		now := mustParseRFC3339(t, "2026-06-15T12:00:00Z")
		_, err := parseDoodleDateAt(now, "2020-01-01", "UTC")
		assert.NoError(t, err)
	})

	t.Run("tomorrow is rejected", func(t *testing.T) {
		now := mustParseRFC3339(t, "2026-06-15T12:00:00Z")
		_, err := parseDoodleDateAt(now, "2026-06-16", "UTC")
		assert.ErrorIs(t, err, ErrInvalidDate)
	})

	t.Run("malformed date string is rejected", func(t *testing.T) {
		now := mustParseRFC3339(t, "2026-06-15T12:00:00Z")
		_, err := parseDoodleDateAt(now, "06/15/2026", "UTC")
		assert.ErrorIs(t, err, ErrInvalidDate)
	})

	t.Run("nonexistent leap day in a non-leap year is rejected", func(t *testing.T) {
		now := mustParseRFC3339(t, "2027-06-15T12:00:00Z")
		_, err := parseDoodleDateAt(now, "2027-02-29", "UTC")
		assert.ErrorIs(t, err, ErrInvalidDate)
	})

	t.Run("valid leap day in a leap year is allowed", func(t *testing.T) {
		now := mustParseRFC3339(t, "2028-03-01T12:00:00Z")
		_, err := parseDoodleDateAt(now, "2028-02-29", "UTC")
		assert.NoError(t, err)
	})

	t.Run("timezone offset that has already rolled to tomorrow in UTC still allows that local date", func(t *testing.T) {
		// At this UTC instant it's already 2026-01-16 local time in
		// Kiritimati (UTC+14), so a doodle dated 2026-01-16 must be
		// accepted as "today", not rejected as a future date.
		now := mustParseRFC3339(t, "2026-01-15T23:30:00Z")
		_, err := parseDoodleDateAt(now, "2026-01-16", "Pacific/Kiritimati")
		assert.NoError(t, err)
	})

	t.Run("DST spring-forward day in New York does not shift the calendar day", func(t *testing.T) {
		// 2026-03-08 is the US DST transition date; local-day resolution
		// must be unaffected by the clock skipping an hour.
		now := mustParseRFC3339(t, "2026-03-08T10:00:00Z") // 05:00 EST -> transitions at 07:00 local
		_, err := parseDoodleDateAt(now, "2026-03-08", "America/New_York")
		assert.NoError(t, err)
	})

	t.Run("wraps ErrInvalidDate so errors.Is matches through the API error type", func(t *testing.T) {
		now := mustParseRFC3339(t, "2026-06-15T12:00:00Z")
		_, err := parseDoodleDateAt(now, "2026-06-16", "UTC")
		var target error = ErrInvalidDate
		assert.True(t, errors.Is(err, target))
	})
}

func TestParseDateRange(t *testing.T) {
	t.Run("valid range within 366 days is accepted", func(t *testing.T) {
		start, end, err := ParseDateRange("2026-07-01", "2026-08-31")
		require.NoError(t, err)
		assert.True(t, start.Before(end))
	})

	t.Run("end before start is rejected", func(t *testing.T) {
		_, _, err := ParseDateRange("2026-08-31", "2026-07-01")
		assert.ErrorIs(t, err, ErrInvalidDateRange)
	})

	t.Run("range longer than 366 days is rejected", func(t *testing.T) {
		_, _, err := ParseDateRange("2020-01-01", "2026-01-01")
		assert.ErrorIs(t, err, ErrInvalidDateRange)
	})

	t.Run("malformed dates are rejected", func(t *testing.T) {
		_, _, err := ParseDateRange("not-a-date", "2026-08-31")
		assert.ErrorIs(t, err, ErrInvalidDateRange)
	})
}
