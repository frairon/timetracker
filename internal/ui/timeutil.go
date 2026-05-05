// ABOUTME: Utility functions for time parsing and UTC helpers used across the UI.
// ABOUTME: Provides human-readable duration parsing (e.g. "1h30m", "45m") and a nowUTC helper.

package ui

import (
	"fmt"
	"regexp"
	"strconv"
	"time"
)

// nowUTC returns the current time in UTC.
func nowUTC() time.Time {
	return time.Now().UTC()
}

var durationPattern = regexp.MustCompile(
	`^(?:(\d+)h)?(?:(\d+)m)?(?:(\d+)s)?$`,
)

// parseDuration parses human-written durations like "1h30m", "45m", "2h", "90s".
// It falls back to Go's time.ParseDuration for formats not matched by the pattern.
func parseDuration(s string) (time.Duration, error) {
	if s == "" {
		return 0, fmt.Errorf("duration must not be empty")
	}

	// Try Go's built-in parser first (handles "1h30m0s", "90m", etc.).
	if d, err := time.ParseDuration(s); err == nil {
		if d <= 0 {
			return 0, fmt.Errorf("duration must be positive")
		}
		return d, nil
	}

	m := durationPattern.FindStringSubmatch(s)
	if m == nil || (m[1] == "" && m[2] == "" && m[3] == "") {
		return 0, fmt.Errorf("unrecognised duration format %q — use e.g. 1h30m, 45m, 2h", s)
	}

	var total time.Duration
	if m[1] != "" {
		h, _ := strconv.Atoi(m[1])
		total += time.Duration(h) * time.Hour
	}
	if m[2] != "" {
		mins, _ := strconv.Atoi(m[2])
		total += time.Duration(mins) * time.Minute
	}
	if m[3] != "" {
		secs, _ := strconv.Atoi(m[3])
		total += time.Duration(secs) * time.Second
	}
	if total <= 0 {
		return 0, fmt.Errorf("duration must be positive")
	}
	return total, nil
}
