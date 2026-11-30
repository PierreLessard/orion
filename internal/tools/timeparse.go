package tools

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var timeLayouts = []string{
	time.RFC3339Nano, "2006-01-02T15:04:05", "2006-01-02T15:04:05.999999999", "2006-01-02T15:04",
	"2006-01-02 15:04:05Z07:00", "2006-01-02 15:04:05 -0700", "2006-01-02 15:04:05 -0700 MST", "2006-01-02 15:04:05 MST",
	"2006-01-02 15:04:05.999999999 -0700 MST", "2006-01-02 15:04:05.999999999", "2006-01-02 15:04:05", "2006-01-02 15:04",
	"2006-01-02", "2006/01/02 15:04:05", "2006/01/02 15:04", "2006/01/02", "20060102T150405Z0700", "20060102",
	time.RFC1123, time.RFC1123Z, time.RFC822, time.RFC822Z, time.RFC850, time.ANSIC, time.UnixDate, time.RubyDate,
	"Mon, 2 Jan 2006 15:04:05 -0700", "Mon, 2 Jan 2006 15:04:05 MST", "Mon Jan 2 2006 15:04:05 GMT-0700",
	"Jan 2, 2006", "Jan 2, 2006 15:04", "Jan 2, 2006 3:04 PM", "January 2, 2006", "January 2, 2006 15:04",
	"2 Jan 2006", "2 January 2006", "02 Jan 2006 15:04:05", "2 Jan 2006 15:04", "Jan 2 2006", "Jan 2 2006 15:04",
	"01/02/2006", "01/02/2006 15:04", "01/02/2006 15:04:05", "02.01.2006", "02.01.2006 15:04",
}

var clockLayouts = []string{"15:04", "15:04:05", "3:04pm", "3:04 pm", "3:04PM", "3:04 PM", "3pm", "3 pm", "3PM", "3 PM"}

var offsetRe = regexp.MustCompile(`(?i)\s([+-])\s*(\d+(?:\.\d+)?)\s*(ns|us|µs|ms|seconds?|secs?|s|minutes?|mins?|m|hours?|hrs?|h|days?|d|weeks?|wks?|w|months?|mo|years?|yrs?|y)\b`)

// ParseTime understands "now", unix timestamps (s/ms/µs/ns), many date formats,
// clock times (today) and trailing offsets like "now - 1d 3h" or "2026-01-01 + 2w".
// unit reports how a numeric input was read.
func ParseTime(s string, now time.Time, loc *time.Location) (t time.Time, unit string, err error) {
	s = strings.TrimSpace(s)
	base := s
	var offs [][]string
	padded := " " + s // lets "-1d" alone mean "now - 1d"
	if m := offsetRe.FindStringIndex(padded); m != nil {
		base = strings.TrimSpace(padded[:m[0]])
		offs = offsetRe.FindAllStringSubmatch(padded[m[0]:], -1)
	}
	t, unit, err = parseBase(base, now, loc)
	if err != nil {
		return t, unit, err
	}
	for _, o := range offs {
		n, _ := strconv.ParseFloat(o[2], 64)
		if o[1] == "-" {
			n = -n
		}
		t = applyOffset(t, n, strings.ToLower(o[3]))
	}
	return t, unit, nil
}

func applyOffset(t time.Time, n float64, u string) time.Time {
	d := func(x time.Duration) time.Time { return t.Add(time.Duration(n * float64(x))) }
	switch {
	case u == "ns":
		return d(time.Nanosecond)
	case u == "us" || u == "µs":
		return d(time.Microsecond)
	case u == "ms":
		return d(time.Millisecond)
	case u == "s" || strings.HasPrefix(u, "sec"):
		return d(time.Second)
	case u == "m" || strings.HasPrefix(u, "min"):
		return d(time.Minute)
	case u == "h" || strings.HasPrefix(u, "h"):
		return d(time.Hour)
	case u == "d" || strings.HasPrefix(u, "day"):
		return t.AddDate(0, 0, int(n))
	case u == "w" || strings.HasPrefix(u, "w"):
		return t.AddDate(0, 0, int(n*7))
	case u == "mo" || strings.HasPrefix(u, "month"):
		return t.AddDate(0, int(n), 0)
	default:
		return t.AddDate(int(n), 0, 0)
	}
}

func parseBase(s string, now time.Time, loc *time.Location) (time.Time, string, error) {
	now = now.In(loc)
	day := func(t time.Time) time.Time { return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, loc) }
	switch strings.ToLower(s) {
	case "", "now":
		return now, "", nil
	case "today":
		return day(now), "", nil
	case "yesterday":
		return day(now).AddDate(0, 0, -1), "", nil
	case "tomorrow":
		return day(now).AddDate(0, 0, 1), "", nil
	}
	if t, unit, ok := parseUnix(s); ok {
		return t.In(loc), unit, nil
	}
	for _, l := range timeLayouts {
		if t, err := time.ParseInLocation(l, s, loc); err == nil {
			return t, "", nil
		}
	}
	for _, l := range clockLayouts {
		if t, err := time.ParseInLocation(l, s, loc); err == nil {
			return time.Date(now.Year(), now.Month(), now.Day(), t.Hour(), t.Minute(), t.Second(), 0, loc), "", nil
		}
	}
	return time.Time{}, "", fmt.Errorf("can't read %q as a date or timestamp", s)
}

func parseUnix(s string) (time.Time, string, bool) {
	neg := strings.HasPrefix(s, "-")
	digits := strings.TrimPrefix(s, "-")
	intPart, frac, hasFrac := strings.Cut(digits, ".")
	if intPart == "" || !allDigits(intPart) || (hasFrac && !allDigits(frac)) {
		return time.Time{}, "", false
	}
	n := len(strings.TrimLeft(intPart, "0"))
	switch {
	case hasFrac || n <= 11:
		f, _ := strconv.ParseFloat(digits, 64)
		if neg {
			f = -f
		}
		sec, fr := math.Modf(f)
		return time.Unix(int64(sec), int64(math.Round(fr*1e9))), "unix seconds", true
	case n <= 14:
		v, _ := strconv.ParseInt(s, 10, 64)
		return time.UnixMilli(v), "unix milliseconds", true
	case n <= 17:
		v, _ := strconv.ParseInt(s, 10, 64)
		return time.UnixMicro(v), "unix microseconds", true
	default:
		v, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return time.Time{}, "", false
		}
		return time.Unix(0, v), "unix nanoseconds", true
	}
}

func allDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

// Humanize renders a duration like "2 days 3 hours".
func Humanize(d time.Duration) string {
	if d < 0 {
		d = -d
	}
	units := []struct {
		name string
		d    time.Duration
	}{{"year", 365 * 24 * time.Hour}, {"day", 24 * time.Hour}, {"hour", time.Hour}, {"minute", time.Minute}, {"second", time.Second}}
	var parts []string
	for _, u := range units {
		if d >= u.d {
			n := d / u.d
			d -= n * u.d
			p := fmt.Sprintf("%d %s", n, u.name)
			if n != 1 {
				p += "s"
			}
			parts = append(parts, p)
			if len(parts) == 2 {
				break
			}
		} else if len(parts) > 0 {
			break
		}
	}
	if len(parts) == 0 {
		return "just now"
	}
	return strings.Join(parts, " ")
}

func relative(t, now time.Time) string {
	d := t.Sub(now)
	h := Humanize(d)
	if h == "just now" {
		return h
	}
	if d > 0 {
		return "in " + h
	}
	return h + " ago"
}
