package odoo

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

const odooDateTimeLayout = "2006-01-02 15:04:05"

// ParseDeadline parses today, tomorrow, yesterday, relative offsets (+3d, +2w, +4h),
// YYYY-MM-DD, "YYYY-MM-DD HH:MM", "YYYY-MM-DD HH:MM:SS", or RFC3339 into Odoo's UTC string.
func ParseDeadline(input string, now time.Time) (string, error) {
	s := strings.TrimSpace(input)
	if s == "" {
		return "", fmt.Errorf("empty date")
	}
	localNow := now.Local()
	switch strings.ToLower(s) {
	case "today":
		t := time.Date(localNow.Year(), localNow.Month(), localNow.Day(), 23, 59, 59, 0, time.Local)
		return t.UTC().Format(odooDateTimeLayout), nil
	case "tomorrow":
		t := time.Date(localNow.Year(), localNow.Month(), localNow.Day()+1, 23, 59, 59, 0, time.Local)
		return t.UTC().Format(odooDateTimeLayout), nil
	case "yesterday":
		t := time.Date(localNow.Year(), localNow.Month(), localNow.Day()-1, 23, 59, 59, 0, time.Local)
		return t.UTC().Format(odooDateTimeLayout), nil
	}
	if strings.HasPrefix(s, "+") {
		if len(s) < 3 {
			return "", fmt.Errorf("invalid relative date %q", input)
		}
		unit := s[len(s)-1]
		n, err := strconv.Atoi(s[1 : len(s)-1])
		if err != nil || n < 0 {
			return "", fmt.Errorf("invalid relative date %q", input)
		}
		var t time.Time
		switch unit {
		case 'd':
			t = now.AddDate(0, 0, n)
		case 'w':
			t = now.AddDate(0, 0, n*7)
		case 'h':
			t = now.Add(time.Duration(n) * time.Hour)
		default:
			return "", fmt.Errorf("unknown relative unit %q in %q (use d, w, or h)", unit, input)
		}
		return t.UTC().Format(odooDateTimeLayout), nil
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t.UTC().Format(odooDateTimeLayout), nil
	}
	for _, layout := range []string{"2006-01-02", "2006-01-02 15:04", odooDateTimeLayout} {
		if t, err := time.ParseInLocation(layout, s, time.Local); err == nil {
			return t.UTC().Format(odooDateTimeLayout), nil
		}
	}
	return "", fmt.Errorf("invalid date %q (expected today, +Nd/+Nw/+Nh, YYYY-MM-DD, or RFC3339)", input)
}

// ParseDate parses YYYY-MM-DD (used for date-only fields like project date_start/date or milestone deadline).
func ParseDate(input string, now time.Time) (string, error) {
	dt, err := ParseDeadline(input, now)
	if err != nil {
		return "", err
	}
	return dt[:10], nil
}

// FormatRelative formats an Odoo UTC datetime string as "in 3d", "2d ago", or "today".
func FormatRelative(odooDT string, now time.Time) string {
	if odooDT == "" {
		return "-"
	}
	t, err := time.ParseInLocation(odooDateTimeLayout, odooDT, time.UTC)
	if err != nil {
		if t2, err2 := time.Parse("2006-01-02", odooDT); err2 == nil {
			t = t2
		} else {
			return odooDT
		}
	}
	days := int(t.Local().Sub(now.Local()).Hours() / 24)
	switch {
	case days == 0:
		return "today"
	case days > 0:
		return fmt.Sprintf("in %dd", days)
	default:
		return fmt.Sprintf("%dd ago", -days)
	}
}
