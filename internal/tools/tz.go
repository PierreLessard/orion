package tools

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var commonZones = strings.Fields(`UTC America/New_York America/Chicago America/Denver America/Phoenix America/Los_Angeles
America/Anchorage Pacific/Honolulu America/Toronto America/Montreal America/Vancouver America/Halifax America/St_Johns
America/Mexico_City America/Bogota America/Lima America/Santiago America/Sao_Paulo America/Argentina/Buenos_Aires
Europe/London Europe/Dublin Europe/Lisbon Europe/Paris Europe/Berlin Europe/Madrid Europe/Rome Europe/Amsterdam
Europe/Brussels Europe/Zurich Europe/Vienna Europe/Stockholm Europe/Oslo Europe/Copenhagen Europe/Helsinki Europe/Warsaw
Europe/Prague Europe/Athens Europe/Istanbul Europe/Kyiv Europe/Moscow Africa/Cairo Africa/Lagos Africa/Nairobi
Africa/Johannesburg Africa/Casablanca Asia/Dubai Asia/Tehran Asia/Karachi Asia/Kolkata Asia/Kathmandu Asia/Dhaka
Asia/Bangkok Asia/Jakarta Asia/Ho_Chi_Minh Asia/Singapore Asia/Kuala_Lumpur Asia/Manila Asia/Hong_Kong Asia/Shanghai
Asia/Taipei Asia/Seoul Asia/Tokyo Australia/Perth Australia/Adelaide Australia/Brisbane Australia/Sydney Australia/Melbourne
Pacific/Auckland`)

var zoneAliases = map[string]string{
	"utc": "UTC", "gmt": "UTC", "z": "UTC", "zulu": "UTC",
	"et": "America/New_York", "est": "America/New_York", "edt": "America/New_York", "eastern": "America/New_York",
	"ct": "America/Chicago", "cst": "America/Chicago", "cdt": "America/Chicago", "central": "America/Chicago",
	"mt": "America/Denver", "mst": "America/Denver", "mdt": "America/Denver", "mountain": "America/Denver",
	"pt": "America/Los_Angeles", "pst": "America/Los_Angeles", "pdt": "America/Los_Angeles", "pacific": "America/Los_Angeles",
	"akst": "America/Anchorage", "hst": "Pacific/Honolulu", "ast": "America/Halifax", "nst": "America/St_Johns",
	"bst": "Europe/London", "wet": "Europe/Lisbon", "cet": "Europe/Paris", "cest": "Europe/Paris", "eet": "Europe/Athens",
	"msk": "Europe/Moscow", "ist": "Asia/Kolkata", "pkt": "Asia/Karachi", "sgt": "Asia/Singapore", "hkt": "Asia/Hong_Kong",
	"jst": "Asia/Tokyo", "kst": "Asia/Seoul", "awst": "Australia/Perth", "acst": "Australia/Adelaide",
	"aest": "Australia/Sydney", "aedt": "Australia/Sydney", "nzst": "Pacific/Auckland", "nzdt": "Pacific/Auckland",
	"sf": "America/Los_Angeles", "san francisco": "America/Los_Angeles", "nyc": "America/New_York", "la": "America/Los_Angeles",
	"seattle": "America/Los_Angeles", "boston": "America/New_York", "austin": "America/Chicago", "ottawa": "America/Toronto",
	"quebec": "America/Toronto", "beijing": "Asia/Shanghai", "mumbai": "Asia/Kolkata", "delhi": "Asia/Kolkata", "bangalore": "Asia/Kolkata",
}

var fixedRe = regexp.MustCompile(`(?i)^(?:utc|gmt)?\s*([+-])(\d{1,2})(?::?(\d{2}))?$`)

// ResolveZone accepts IANA names (any case), abbreviations, cities, "local" and offsets like UTC+5:30.
func ResolveZone(s string, local *time.Location) (*time.Location, string, error) {
	s = strings.TrimSpace(s)
	key := strings.ToLower(s)
	if key == "" || key == "local" {
		return local, "Local", nil
	}
	if m := fixedRe.FindStringSubmatch(s); m != nil {
		h, _ := strconv.Atoi(m[2])
		mins, _ := strconv.Atoi(m[3])
		off := h*3600 + mins*60
		if m[1] == "-" {
			off = -off
		}
		name := fmt.Sprintf("UTC%s%02d:%02d", m[1], h, mins)
		return time.FixedZone(name, off), name, nil
	}
	if a, ok := zoneAliases[key]; ok {
		loc, err := time.LoadLocation(a)
		return loc, a, err
	}
	if loc, err := time.LoadLocation(s); err == nil {
		return loc, s, nil
	}
	city := strings.ReplaceAll(key, " ", "_")
	for _, z := range commonZones {
		zl := strings.ToLower(z)
		if zl == key || strings.HasSuffix(zl, "/"+city) {
			loc, err := time.LoadLocation(z)
			return loc, z, err
		}
	}
	// Title-case each path part: "europe/paris" → "Europe/Paris".
	parts := strings.Split(city, "/")
	for i, p := range parts {
		sub := strings.Split(p, "_")
		for j := range sub {
			sub[j] = capitalize(sub[j])
		}
		parts[i] = strings.Join(sub, "_")
	}
	if loc, err := time.LoadLocation(strings.Join(parts, "/")); err == nil {
		return loc, strings.Join(parts, "/"), nil
	}
	return nil, "", fmt.Errorf("unknown time zone %q", s)
}

const DefaultZones = "UTC, New York, Los Angeles, London, Paris, Tokyo, Sydney"

// TimeZones converts a time in one zone to a list of others.
func TimeZones(when, from, targets string, now time.Time, local *time.Location) (Result, error) {
	src, srcName, err := ResolveZone(from, local)
	if err != nil {
		return Result{}, err
	}
	t, _, err := ParseTime(when, now, src)
	if err != nil {
		return Result{}, err
	}
	if strings.TrimSpace(targets) == "" {
		targets = DefaultZones
	}
	type row struct{ name, time, off, abbr, day string }
	rows := []row{}
	var errs []string
	srcDay := time.Date(t.In(src).Year(), t.In(src).Month(), t.In(src).Day(), 0, 0, 0, 0, time.UTC)
	add := func(loc *time.Location, name string) {
		lt := t.In(loc)
		abbr, off := lt.Zone()
		ld := time.Date(lt.Year(), lt.Month(), lt.Day(), 0, 0, 0, 0, time.UTC)
		day := ""
		switch dd := int(ld.Sub(srcDay).Hours() / 24); {
		case dd > 0:
			day = fmt.Sprintf("+%dd", dd)
		case dd < 0:
			day = fmt.Sprintf("%dd", dd)
		}
		sign := "+"
		if off < 0 {
			sign, off = "-", -off
		}
		offs := fmt.Sprintf("UTC%s%02d:%02d", sign, off/3600, off%3600/60)
		if strings.HasPrefix(abbr, "+") || strings.HasPrefix(abbr, "-") {
			abbr = ""
		}
		rows = append(rows, row{name, lt.Format("Mon Jan 2  15:04"), offs, abbr, day})
	}
	add(src, srcName+" ●")
	for _, z := range strings.Split(targets, ",") {
		if strings.TrimSpace(z) == "" {
			continue
		}
		loc, name, err := ResolveZone(z, local)
		if err != nil {
			errs = append(errs, err.Error())
			continue
		}
		add(loc, name)
	}
	w := 0
	for _, r := range rows {
		w = max(w, len([]rune(r.name)))
	}
	var b strings.Builder
	var plain []string
	for _, r := range rows {
		line := fmt.Sprintf("%-16s  %-9s  %-5s %s", r.time, r.off, r.abbr, r.day)
		b.WriteString(dimLabel(r.name, w) + line + "\n")
		plain = append(plain, fmt.Sprintf("%s: %s %s", r.name, r.time, r.off))
	}
	for _, e := range errs {
		b.WriteString("\n" + e)
	}
	return Result{Out: strings.TrimRight(b.String(), "\n"), Info: "● source zone", Copy: strings.Join(plain, "\n")}, nil
}
