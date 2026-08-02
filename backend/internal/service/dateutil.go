package service

import "time"

const dateLayout = "2006-01-02"

// ResolveLocalDate returns the current local calendar day for the given
// IANA timezone, formatted YYYY-MM-DD. Falls back to UTC if the timezone
// string fails to load (defensive only — user timezones are validated at
// write time) since resolving "today" must never error.
func ResolveLocalDate(timezone string) string {
	return resolveLocalDateAt(time.Now(), timezone)
}

func resolveLocalDateAt(now time.Time, timezone string) string {
	return now.In(loadLocationOrUTC(timezone)).Format(dateLayout)
}

// ParseDoodleDate parses a YYYY-MM-DD date string and rejects it if it
// falls strictly after the user's current local day. Past dates are
// allowed — backfilling a missed day is intentional.
func ParseDoodleDate(dateStr, timezone string) (time.Time, error) {
	return parseDoodleDateAt(time.Now(), dateStr, timezone)
}

// parseDoodleDateAt is the injectable-clock core of ParseDoodleDate, split
// out so unit tests can exercise DST/leap-day/timezone-offset boundary
// behavior deterministically instead of depending on the real wall clock.
func parseDoodleDateAt(now time.Time, dateStr, timezone string) (time.Time, error) {
	parsed, err := time.Parse(dateLayout, dateStr)
	if err != nil {
		return time.Time{}, ErrInvalidDate
	}

	today := now.In(loadLocationOrUTC(timezone))
	todayUTC := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.UTC)

	if parsed.After(todayUTC) {
		return time.Time{}, ErrInvalidDate
	}
	return parsed, nil
}

// ParseDateRange parses start/end YYYY-MM-DD query params and enforces a
// sane inclusive span (max 366 days) to bound the calendar-view query.
func ParseDateRange(startStr, endStr string) (start, end time.Time, err error) {
	start, err = time.Parse(dateLayout, startStr)
	if err != nil {
		return time.Time{}, time.Time{}, ErrInvalidDateRange
	}
	end, err = time.Parse(dateLayout, endStr)
	if err != nil {
		return time.Time{}, time.Time{}, ErrInvalidDateRange
	}
	if end.Before(start) {
		return time.Time{}, time.Time{}, ErrInvalidDateRange
	}
	if end.Sub(start) > 366*24*time.Hour {
		return time.Time{}, time.Time{}, ErrInvalidDateRange
	}
	return start, end, nil
}

func loadLocationOrUTC(timezone string) *time.Location {
	loc, err := time.LoadLocation(timezone)
	if err != nil {
		return time.UTC
	}
	return loc
}
