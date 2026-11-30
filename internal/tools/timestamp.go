package tools

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Timestamp implements the timestamp converter.
func Timestamp(in string, now time.Time, loc *time.Location) (Result, error) {
	t, unit, err := ParseTime(in, now, loc)
	if err != nil {
		return Result{}, err
	}
	_, week := t.ISOWeek()
	rows := [][2]string{
		{"unix s", strconv.FormatInt(t.Unix(), 10)},
		{"unix ms", strconv.FormatInt(t.UnixMilli(), 10)},
		{"unix µs", strconv.FormatInt(t.UnixMicro(), 10)},
		{"unix ns", strconv.FormatInt(t.UnixNano(), 10)},
		{"", ""},
		{"UTC", t.UTC().Format(time.RFC3339Nano)},
		{"local", t.In(loc).Format("2006-01-02 15:04:05.999999999 MST (-07:00)")},
		{"RFC 2822", t.In(loc).Format(time.RFC1123Z)},
		{"HTTP", t.UTC().Format(time.RFC1123)},
		{"", ""},
		{"relative", relative(t, now)},
		{"weekday", t.In(loc).Weekday().String()},
		{"day of year", strconv.Itoa(t.In(loc).YearDay())},
		{"ISO week", strconv.Itoa(week)},
	}
	var b strings.Builder
	for _, r := range rows {
		if r[0] == "" {
			b.WriteString("\n")
			continue
		}
		b.WriteString(dimLabel(r[0], 11) + r[1] + "\n")
	}
	info := unit
	if strings.TrimSpace(in) == "" {
		info = "now · ctrl+r to refresh"
	}
	return Result{Out: strings.TrimRight(b.String(), "\n"), Info: info, Copy: strconv.FormatInt(t.Unix(), 10)}, nil
}

// CalendarDiff returns whole years, months, days and the remaining duration from a to b (a <= b).
func CalendarDiff(a, b time.Time) (y, m, d int, rest time.Duration) {
	b = b.In(a.Location())
	y = b.Year() - a.Year()
	if a.AddDate(y, 0, 0).After(b) {
		y--
	}
	t := a.AddDate(y, 0, 0)
	for !t.AddDate(0, m+1, 0).After(b) {
		m++
	}
	t = t.AddDate(0, m, 0)
	for !t.AddDate(0, 0, d+1).After(b) {
		d++
	}
	t = t.AddDate(0, 0, d)
	return y, m, d, b.Sub(t)
}

// Weekdays counts Monday–Friday days in [a, b).
func Weekdays(a, b time.Time) int {
	a = time.Date(a.Year(), a.Month(), a.Day(), 0, 0, 0, 0, time.UTC)
	b = time.Date(b.Year(), b.Month(), b.Day(), 0, 0, 0, 0, time.UTC)
	days := int(b.Sub(a).Hours() / 24)
	n := days / 7 * 5
	wd := a.Weekday()
	for i := 0; i < days%7; i++ {
		if w := (wd + time.Weekday(i)) % 7; w != time.Saturday && w != time.Sunday {
			n++
		}
	}
	return n
}

// DateDiff implements the date difference tool.
func DateDiff(from, to string, now time.Time, loc *time.Location) (Result, error) {
	a, _, err := ParseTime(from, now, loc)
	if err != nil {
		return Result{}, fmt.Errorf("start: %w", err)
	}
	b, _, err := ParseTime(to, now, loc)
	if err != nil {
		return Result{}, fmt.Errorf("end: %w", err)
	}
	sign := ""
	if b.Before(a) {
		a, b = b, a
		sign = "−"
	}
	y, m, d, rest := CalendarDiff(a, b)
	total := b.Sub(a)
	var parts []string
	add := func(n int, u string) {
		if n != 0 {
			s := fmt.Sprintf("%d %s", n, u)
			if n != 1 {
				s += "s"
			}
			parts = append(parts, s)
		}
	}
	add(y, "year")
	add(m, "month")
	add(d, "day")
	add(int(rest.Hours()), "hour")
	add(int(rest.Minutes())%60, "minute")
	add(int(rest.Seconds())%60, "second")
	cal := strings.Join(parts, ", ")
	if cal == "" {
		cal = "0"
	}
	f := func(x float64) string { return strconv.FormatFloat(x, 'f', -1, 64) }
	round := func(x float64) float64 { return float64(int64(x*100+0.5)) / 100 }
	rows := [][2]string{
		{"difference", sign + cal},
		{"", ""},
		{"days", sign + f(round(total.Hours()/24))},
		{"weeks", sign + f(round(total.Hours()/24/7))},
		{"hours", sign + f(round(total.Hours()))},
		{"minutes", sign + f(round(total.Minutes()))},
		{"seconds", sign + f(total.Seconds())},
		{"weekdays", sign + strconv.Itoa(Weekdays(a, b))},
		{"", ""},
		{"from", a.Format("Mon 2006-01-02 15:04:05 MST")},
		{"to", b.Format("Mon 2006-01-02 15:04:05 MST")},
	}
	var sb strings.Builder
	for _, r := range rows {
		if r[0] == "" {
			sb.WriteString("\n")
			continue
		}
		sb.WriteString(dimLabel(r[0], 10) + r[1] + "\n")
	}
	return Result{Out: strings.TrimRight(sb.String(), "\n"), Copy: sign + cal}, nil
}
