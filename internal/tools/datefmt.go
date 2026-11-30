package tools

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Canonical date tokens.
const (
	tLit = iota
	tYear4
	tYear2
	tMonth
	tMonth2
	tMonthShort
	tMonthLong
	tDay
	tDay2
	tDaySpace
	tYearDay3
	tWeekdayShort
	tWeekdayLong
	tHour24
	tHour24_2
	tHour12
	tHour12_2
	tMinute
	tMinute2
	tSecond
	tSecond2
	tMilli
	tMicro
	tNano
	tAMPM
	tAMPMLower
	tOffset      // -0700
	tOffsetColon // -07:00
	tZoneAbbr
	tUnknown
)

type dtok struct {
	kind int
	lit  string
}

// DateDialects in option order.
var DateDialects = []string{"Go", "strftime", "Java / date-fns (LDML)", "Moment.js / Day.js", "PHP"}

var goTokens = map[string]int{
	"2006": tYear4, "06": tYear2, "January": tMonthLong, "Jan": tMonthShort, "01": tMonth2, "1": tMonth,
	"Monday": tWeekdayLong, "Mon": tWeekdayShort, "02": tDay2, "_2": tDaySpace, "2": tDay, "002": tYearDay3,
	"15": tHour24_2, "03": tHour12_2, "3": tHour12, "04": tMinute2, "4": tMinute, "05": tSecond2, "5": tSecond,
	"000": tMilli, "000000": tMicro, "000000000": tNano, "PM": tAMPM, "pm": tAMPMLower,
	"-0700": tOffset, "-07:00": tOffsetColon, "Z0700": tOffset, "Z07:00": tOffsetColon, "MST": tZoneAbbr,
}

var strftimeTokens = map[string]int{
	"%Y": tYear4, "%y": tYear2, "%m": tMonth2, "%-m": tMonth, "%b": tMonthShort, "%h": tMonthShort, "%B": tMonthLong,
	"%d": tDay2, "%-d": tDay, "%e": tDaySpace, "%j": tYearDay3, "%a": tWeekdayShort, "%A": tWeekdayLong,
	"%H": tHour24_2, "%-H": tHour24, "%k": tHour24, "%I": tHour12_2, "%-I": tHour12, "%l": tHour12,
	"%M": tMinute2, "%-M": tMinute, "%S": tSecond2, "%-S": tSecond, "%L": tMilli, "%f": tMicro, "%N": tNano,
	"%p": tAMPM, "%P": tAMPMLower, "%z": tOffset, "%:z": tOffsetColon, "%Z": tZoneAbbr,
}

var strftimeCompound = map[string]string{"%F": "%Y-%m-%d", "%T": "%H:%M:%S", "%D": "%m/%d/%y", "%R": "%H:%M", "%r": "%I:%M:%S %p"}

var ldmlTokens = map[string]int{
	"yyyy": tYear4, "y": tYear4, "yy": tYear2, "uuuu": tYear4, "M": tMonth, "MM": tMonth2, "MMM": tMonthShort, "MMMM": tMonthLong,
	"L": tMonth, "LL": tMonth2, "LLL": tMonthShort, "LLLL": tMonthLong,
	"d": tDay, "dd": tDay2, "D": tYearDay3, "DDD": tYearDay3, "E": tWeekdayShort, "EE": tWeekdayShort, "EEE": tWeekdayShort,
	"EEEE": tWeekdayLong, "H": tHour24, "HH": tHour24_2, "h": tHour12, "hh": tHour12_2, "m": tMinute, "mm": tMinute2,
	"s": tSecond, "ss": tSecond2, "S": tMilli, "SS": tMilli, "SSS": tMilli, "SSSSSS": tMicro, "SSSSSSSSS": tNano,
	"a": tAMPM, "aa": tAMPM, "Z": tOffset, "ZZ": tOffset, "xx": tOffset, "XX": tOffset, "xxx": tOffsetColon, "XXX": tOffsetColon,
	"ZZZZZ": tOffsetColon, "z": tZoneAbbr, "zzz": tZoneAbbr,
}

var momentTokens = map[string]int{
	"YYYY": tYear4, "YY": tYear2, "M": tMonth, "MM": tMonth2, "MMM": tMonthShort, "MMMM": tMonthLong,
	"D": tDay, "DD": tDay2, "DDDD": tYearDay3, "ddd": tWeekdayShort, "dddd": tWeekdayLong,
	"H": tHour24, "HH": tHour24_2, "h": tHour12, "hh": tHour12_2, "m": tMinute, "mm": tMinute2,
	"s": tSecond, "ss": tSecond2, "SSS": tMilli, "SSSSSS": tMicro, "SSSSSSSSS": tNano, "A": tAMPM, "a": tAMPMLower,
	"ZZ": tOffset, "Z": tOffsetColon, "z": tZoneAbbr,
}

var phpTokens = map[string]int{
	"Y": tYear4, "y": tYear2, "n": tMonth, "m": tMonth2, "M": tMonthShort, "F": tMonthLong, "j": tDay, "d": tDay2,
	"D": tWeekdayShort, "l": tWeekdayLong, "G": tHour24, "H": tHour24_2, "g": tHour12, "h": tHour12_2,
	"i": tMinute2, "s": tSecond2, "v": tMilli, "u": tMicro, "A": tAMPM, "a": tAMPMLower, "O": tOffset, "P": tOffsetColon, "T": tZoneAbbr,
}

// Preferred spelling when writing each canonical token.
var emitGo = invert(goTokens, map[int]string{tOffset: "-0700", tOffsetColon: "-07:00"})
var emitStrftime = invert(strftimeTokens, map[int]string{tMonthShort: "%b", tHour24: "%-H", tHour12: "%-I"})
var emitLDML = invert(ldmlTokens, map[int]string{tYear4: "yyyy", tMonth: "M", tMonth2: "MM", tMonthShort: "MMM", tMonthLong: "MMMM", tYearDay3: "DDD", tWeekdayShort: "EEE", tMilli: "SSS", tAMPM: "a", tOffset: "Z", tOffsetColon: "XXX", tZoneAbbr: "z"})
var emitMoment = invert(momentTokens, nil)
var emitPHP = invert(phpTokens, nil)

func invert(m map[string]int, prefer map[int]string) map[int]string {
	out := map[int]string{}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if _, ok := out[m[k]]; !ok {
			out[m[k]] = k
		}
	}
	for k, v := range prefer {
		out[k] = v
	}
	return out
}

func longestFirst(m map[string]int) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if len(keys[i]) != len(keys[j]) {
			return len(keys[i]) > len(keys[j])
		}
		return keys[i] < keys[j]
	})
	return keys
}

func appendLit(toks []dtok, s string) []dtok {
	if n := len(toks); n > 0 && toks[n-1].kind == tLit {
		toks[n-1].lit += s
		return toks
	}
	return append(toks, dtok{kind: tLit, lit: s})
}

func parseDateFormat(s string, dialect int) []dtok {
	var toks []dtok
	switch dialect {
	case 0: // Go: anything that isn't a reference token is literal
		keys := longestFirst(goTokens)
		for i := 0; i < len(s); {
			// Fractional seconds only count after a '.' or ',' in Go.
			if (s[i] == '.' || s[i] == ',') && i+4 <= len(s) && s[i+1:i+4] == "000" {
				n := 3
				for i+1+n < len(s) && s[i+1+n] == '0' && n < 9 {
					n++
				}
				kind := map[int]int{3: tMilli, 6: tMicro, 9: tNano}[n]
				if kind != 0 {
					toks = appendLit(toks, s[i:i+1])
					toks = append(toks, dtok{kind: kind})
					i += 1 + n
					continue
				}
			}
			matched := false
			for _, k := range keys {
				if strings.HasPrefix(s[i:], k) {
					toks = append(toks, dtok{kind: goTokens[k]})
					i += len(k)
					matched = true
					break
				}
			}
			if !matched {
				toks = appendLit(toks, s[i:i+1])
				i++
			}
		}
	case 1: // strftime
		for k, v := range strftimeCompound {
			s = strings.ReplaceAll(s, k, v)
		}
		for i := 0; i < len(s); {
			if s[i] != '%' || i+1 >= len(s) {
				toks = appendLit(toks, s[i:i+1])
				i++
				continue
			}
			if s[i+1] == '%' {
				toks = appendLit(toks, "%")
				i += 2
				continue
			}
			l := 2
			if (s[i+1] == '-' || s[i+1] == ':') && i+2 < len(s) {
				l = 3
			}
			if k, ok := strftimeTokens[s[i:i+l]]; ok {
				toks = append(toks, dtok{kind: k})
			} else {
				toks = append(toks, dtok{kind: tUnknown, lit: s[i : i+l]})
			}
			i += l
		}
	case 2: // LDML: letter runs are fields, '...' quotes
		for i := 0; i < len(s); {
			c := s[i]
			switch {
			case c == '\'':
				j := i + 1
				var lit strings.Builder
				for j < len(s) {
					if s[j] == '\'' {
						if j+1 < len(s) && s[j+1] == '\'' {
							lit.WriteByte('\'')
							j += 2
							continue
						}
						break
					}
					lit.WriteByte(s[j])
					j++
				}
				if j == i+1 { // '' is a literal quote
					toks = appendLit(toks, "'")
				} else {
					toks = appendLit(toks, lit.String())
				}
				i = j + 1
			case (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z'):
				j := i
				for j < len(s) && s[j] == c {
					j++
				}
				run := s[i:j]
				if k, ok := ldmlTokens[run]; ok {
					toks = append(toks, dtok{kind: k})
				} else {
					toks = append(toks, dtok{kind: tUnknown, lit: run})
				}
				i = j
			default:
				toks = appendLit(toks, s[i:i+1])
				i++
			}
		}
	case 3: // Moment: [..] is literal, longest token match
		keys := longestFirst(momentTokens)
		for i := 0; i < len(s); {
			if s[i] == '[' {
				if j := strings.IndexByte(s[i:], ']'); j > 0 {
					toks = appendLit(toks, s[i+1:i+j])
					i += j + 1
					continue
				}
			}
			matched := false
			for _, k := range keys {
				if strings.HasPrefix(s[i:], k) {
					toks = append(toks, dtok{kind: momentTokens[k]})
					i += len(k)
					matched = true
					break
				}
			}
			if !matched {
				c := s[i]
				if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') {
					toks = append(toks, dtok{kind: tUnknown, lit: s[i : i+1]})
				} else {
					toks = appendLit(toks, s[i:i+1])
				}
				i++
			}
		}
	case 4: // PHP: single letters, backslash escapes
		for i := 0; i < len(s); i++ {
			c := s[i]
			if c == '\\' && i+1 < len(s) {
				toks = appendLit(toks, s[i+1:i+2])
				i++
				continue
			}
			if k, ok := phpTokens[string(c)]; ok {
				toks = append(toks, dtok{kind: k})
			} else if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') {
				toks = append(toks, dtok{kind: tUnknown, lit: string(c)})
			} else {
				toks = appendLit(toks, string(c))
			}
		}
	}
	return toks
}

func isLetter(c rune) bool { return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') }

func emitDateFormat(toks []dtok, dialect int) (string, []string) {
	var b strings.Builder
	var missing []string
	table := []map[int]string{emitGo, emitStrftime, emitLDML, emitMoment, emitPHP}[dialect]
	for _, t := range toks {
		if t.kind == tLit {
			b.WriteString(escapeLit(t.lit, dialect))
			continue
		}
		if t.kind == tUnknown {
			missing = append(missing, t.lit)
			b.WriteString("?")
			continue
		}
		v, ok := table[t.kind]
		if dialect == 0 && (t.kind == tMilli || t.kind == tMicro || t.kind == tNano) {
			if cur := b.String(); !strings.HasSuffix(cur, ".") && !strings.HasSuffix(cur, ",") {
				b.WriteString(".") // Go needs a separator before fractional seconds
			}
		}
		if !ok {
			missing = append(missing, tokenName(t.kind))
			b.WriteString("?")
			continue
		}
		b.WriteString(v)
	}
	return b.String(), missing
}

func escapeLit(s string, dialect int) string {
	switch dialect {
	case 1:
		return strings.ReplaceAll(s, "%", "%%")
	case 2:
		var b strings.Builder
		inQuote := false
		for _, c := range s {
			if c == '\'' {
				b.WriteString("''")
				continue
			}
			if isLetter(c) != inQuote {
				b.WriteByte('\'')
				inQuote = !inQuote
			}
			b.WriteRune(c)
		}
		if inQuote {
			b.WriteByte('\'')
		}
		return b.String()
	case 3:
		var b strings.Builder
		inBr := false
		for _, c := range s {
			if isLetter(c) != inBr {
				if inBr {
					b.WriteByte(']')
				} else {
					b.WriteByte('[')
				}
				inBr = !inBr
			}
			b.WriteRune(c)
		}
		if inBr {
			b.WriteByte(']')
		}
		return b.String()
	case 4:
		var b strings.Builder
		for _, c := range s {
			if isLetter(c) || c == '\\' {
				b.WriteByte('\\')
			}
			b.WriteRune(c)
		}
		return b.String()
	}
	return s
}

func tokenName(k int) string {
	return map[int]string{tDaySpace: "space-padded day", tYearDay3: "day of year", tNano: "nanoseconds", tMicro: "microseconds",
		tAMPMLower: "lowercase am/pm", tHour24: "unpadded 24h hour", tMinute: "unpadded minute", tSecond: "unpadded second",
		tZoneAbbr: "zone abbreviation", tMilli: "milliseconds", tOffsetColon: "offset with colon"}[k]
}

func renderDate(toks []dtok, t time.Time) string {
	var b strings.Builder
	h12 := t.Hour() % 12
	if h12 == 0 {
		h12 = 12
	}
	for _, k := range toks {
		switch k.kind {
		case tLit:
			b.WriteString(k.lit)
		case tYear4:
			fmt.Fprintf(&b, "%04d", t.Year())
		case tYear2:
			fmt.Fprintf(&b, "%02d", t.Year()%100)
		case tMonth:
			b.WriteString(strconv.Itoa(int(t.Month())))
		case tMonth2:
			fmt.Fprintf(&b, "%02d", int(t.Month()))
		case tMonthShort:
			b.WriteString(t.Month().String()[:3])
		case tMonthLong:
			b.WriteString(t.Month().String())
		case tDay:
			b.WriteString(strconv.Itoa(t.Day()))
		case tDay2:
			fmt.Fprintf(&b, "%02d", t.Day())
		case tDaySpace:
			fmt.Fprintf(&b, "%2d", t.Day())
		case tYearDay3:
			fmt.Fprintf(&b, "%03d", t.YearDay())
		case tWeekdayShort:
			b.WriteString(t.Weekday().String()[:3])
		case tWeekdayLong:
			b.WriteString(t.Weekday().String())
		case tHour24:
			b.WriteString(strconv.Itoa(t.Hour()))
		case tHour24_2:
			fmt.Fprintf(&b, "%02d", t.Hour())
		case tHour12:
			b.WriteString(strconv.Itoa(h12))
		case tHour12_2:
			fmt.Fprintf(&b, "%02d", h12)
		case tMinute:
			b.WriteString(strconv.Itoa(t.Minute()))
		case tMinute2:
			fmt.Fprintf(&b, "%02d", t.Minute())
		case tSecond:
			b.WriteString(strconv.Itoa(t.Second()))
		case tSecond2:
			fmt.Fprintf(&b, "%02d", t.Second())
		case tMilli:
			fmt.Fprintf(&b, "%03d", t.Nanosecond()/1e6)
		case tMicro:
			fmt.Fprintf(&b, "%06d", t.Nanosecond()/1e3)
		case tNano:
			fmt.Fprintf(&b, "%09d", t.Nanosecond())
		case tAMPM:
			b.WriteString(t.Format("PM"))
		case tAMPMLower:
			b.WriteString(t.Format("pm"))
		case tOffset:
			b.WriteString(t.Format("-0700"))
		case tOffsetColon:
			b.WriteString(t.Format("-07:00"))
		case tZoneAbbr:
			b.WriteString(t.Format("MST"))
		default:
			b.WriteString("?")
		}
	}
	return b.String()
}

// DateFormat translates a format string from one dialect into all the others.
func DateFormat(in string, from int, now time.Time) (Result, error) {
	if in == "" {
		return Result{Info: "e.g. 2006-01-02 15:04:05 or %Y-%m-%d"}, nil
	}
	toks := parseDateFormat(in, from)
	var b strings.Builder
	w := 0
	for _, d := range DateDialects {
		w = max(w, len(d))
	}
	b.WriteString(dimLabel("preview", w) + renderDate(toks, now) + "\n\n")
	for i, d := range DateDialects {
		out, missing := emitDateFormat(toks, i)
		line := dimLabel(d, w) + out
		if len(missing) > 0 {
			line += dimStyle.Render("   no equivalent for: " + strings.Join(missing, ", "))
		}
		b.WriteString(line + "\n")
	}
	return R(strings.TrimRight(b.String(), "\n")), nil
}
