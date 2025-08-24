package datetime

import "time"

// FormatRFC3339 convert time to string
func FormatRFC3339(t time.Time) string {

	if t.IsZero() {
		return ""
	}

	return t.UTC().Format(time.RFC3339)
}

func FormatDateOnly(t time.Time) string {

	if t.IsZero() {
		return ""
	}

	return t.Format(time.DateOnly)
}

// convert string to time.Time
func ParseTimeRFC3339(timeStr string) (time.Time, error) {
	parsedTime, err := time.Parse(time.RFC3339, timeStr)
	if err != nil {
		return time.Time{}, err
	}
	return parsedTime.UTC(), nil
}

// convert string to date only
func ParseDateOnly(dateStr string) (time.Time, error) {
	return time.Parse("2006-01-02", dateStr)
}

func ParseRFC3339(timeStr string) (time.Time, error) {
	parsedTime, err := time.Parse(time.RFC3339, timeStr)
	if err != nil {
		return time.Time{}, err
	}
	return parsedTime.UTC(), nil
}

func Now() time.Time {
	return time.Now().UTC().Add(time.Hour * 8)
}

func NowString() string {
	now := time.Now().UTC().Add(time.Hour * 8)
	return now.Format(time.RFC3339)
}
