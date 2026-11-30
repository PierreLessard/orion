package tools

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

type unit struct {
	name    string
	aliases []string
	factor  float64 // to the category base unit
}

type unitCat struct {
	name  string
	units []unit
}

var unitCats = []unitCat{
	{"length", []unit{
		{"nm", []string{"nanometer", "nanometers"}, 1e-9}, {"µm", []string{"um", "micron", "microns", "micrometer"}, 1e-6},
		{"mm", []string{"millimeter", "millimeters", "millimetre"}, 1e-3}, {"cm", []string{"centimeter", "centimeters", "centimetre"}, 1e-2},
		{"m", []string{"meter", "meters", "metre", "metres"}, 1}, {"km", []string{"kilometer", "kilometers", "kilometre"}, 1e3},
		{"in", []string{"inch", "inches", "\""}, 0.0254}, {"ft", []string{"foot", "feet", "'"}, 0.3048},
		{"yd", []string{"yard", "yards"}, 0.9144}, {"mi", []string{"mile", "miles"}, 1609.344}, {"nmi", []string{"nautical mile", "nm_naut"}, 1852},
	}},
	{"mass", []unit{
		{"mg", []string{"milligram", "milligrams"}, 1e-6}, {"g", []string{"gram", "grams"}, 1e-3}, {"kg", []string{"kilogram", "kilograms", "kilo", "kilos"}, 1},
		{"t", []string{"tonne", "tonnes", "metric ton"}, 1000}, {"oz", []string{"ounce", "ounces"}, 0.028349523125},
		{"lb", []string{"lbs", "pound", "pounds"}, 0.45359237}, {"st", []string{"stone", "stones"}, 6.35029318},
	}},
	{"temperature", []unit{{"°C", []string{"c", "celsius", "degc"}, 0}, {"°F", []string{"f", "fahrenheit", "degf"}, 0}, {"K", []string{"kelvin"}, 0}}},
	{"data", []unit{
		{"bit", []string{"bits"}, 0.125}, {"B", []string{"byte", "bytes"}, 1},
		{"kB", []string{"kb_dec", "kilobyte", "kilobytes"}, 1e3}, {"MB", []string{"megabyte", "megabytes"}, 1e6},
		{"GB", []string{"gigabyte", "gigabytes"}, 1e9}, {"TB", []string{"terabyte", "terabytes"}, 1e12}, {"PB", []string{"petabyte"}, 1e15},
		{"KiB", []string{"kibibyte"}, 1 << 10}, {"MiB", []string{"mebibyte"}, 1 << 20}, {"GiB", []string{"gibibyte"}, 1 << 30},
		{"TiB", []string{"tebibyte"}, 1 << 40}, {"Mbit", []string{"mb_bit", "megabit", "megabits"}, 1e6 / 8}, {"Gbit", []string{"gigabit", "gigabits"}, 1e9 / 8},
	}},
	{"time", []unit{
		{"ns", []string{"nanosecond", "nanoseconds"}, 1e-9}, {"µs", []string{"us", "microsecond", "microseconds"}, 1e-6},
		{"ms", []string{"millisecond", "milliseconds"}, 1e-3}, {"s", []string{"sec", "secs", "second", "seconds"}, 1},
		{"min", []string{"mins", "minute", "minutes"}, 60}, {"h", []string{"hr", "hrs", "hour", "hours"}, 3600},
		{"d", []string{"day", "days"}, 86400}, {"wk", []string{"week", "weeks", "w"}, 604800}, {"yr", []string{"year", "years", "y"}, 31557600},
	}},
	{"speed", []unit{
		{"m/s", []string{"mps"}, 1}, {"km/h", []string{"kph", "kmh"}, 1 / 3.6}, {"mph", []string{"mi/h"}, 0.44704},
		{"kn", []string{"knot", "knots", "kt"}, 1852.0 / 3600}, {"ft/s", []string{"fps"}, 0.3048},
	}},
	{"area", []unit{
		{"mm²", []string{"mm2", "sqmm"}, 1e-6}, {"cm²", []string{"cm2", "sqcm"}, 1e-4}, {"m²", []string{"m2", "sqm"}, 1},
		{"ha", []string{"hectare", "hectares"}, 1e4}, {"km²", []string{"km2", "sqkm"}, 1e6}, {"in²", []string{"in2", "sqin"}, 0.00064516},
		{"ft²", []string{"ft2", "sqft"}, 0.09290304}, {"yd²", []string{"yd2", "sqyd"}, 0.83612736}, {"ac", []string{"acre", "acres"}, 4046.8564224},
		{"mi²", []string{"mi2", "sqmi"}, 2589988.110336},
	}},
	{"volume", []unit{
		{"ml", []string{"mL", "milliliter", "milliliters", "millilitre"}, 1e-3}, {"l", []string{"L", "liter", "liters", "litre", "litres"}, 1},
		{"m³", []string{"m3"}, 1000}, {"tsp", []string{"teaspoon", "teaspoons"}, 0.00492892159375}, {"tbsp", []string{"tablespoon", "tablespoons"}, 0.01478676478125},
		{"fl oz", []string{"floz", "fluid ounce", "fluid ounces"}, 0.0295735295625}, {"cup", []string{"cups"}, 0.2365882365},
		{"pt", []string{"pint", "pints"}, 0.473176473}, {"qt", []string{"quart", "quarts"}, 0.946352946}, {"gal", []string{"gallon", "gallons"}, 3.785411784},
	}},
}

var unitInputRe = regexp.MustCompile(`^\s*(-?[\d.,_]+(?:e-?\d+)?)\s*(.+?)\s*(?:\s(?:to|in|as|->|=>)\s+(.+?))?\s*$`)

func findUnit(s string) (int, int, bool) {
	s = strings.TrimSpace(s)
	for ci, c := range unitCats {
		for ui, u := range c.units {
			if u.name == s {
				return ci, ui, true
			}
		}
	}
	ls := strings.ToLower(s)
	for ci, c := range unitCats {
		for ui, u := range c.units {
			if strings.ToLower(u.name) == ls {
				return ci, ui, true
			}
			for _, a := range u.aliases {
				if a == s || strings.ToLower(a) == ls {
					return ci, ui, true
				}
			}
		}
	}
	return 0, 0, false
}

func toBase(cat string, u unit, v float64) float64 {
	if cat == "temperature" {
		switch u.name {
		case "°C":
			return v
		case "°F":
			return (v - 32) * 5 / 9
		default:
			return v - 273.15
		}
	}
	return v * u.factor
}

func fromBase(cat string, u unit, v float64) float64 {
	if cat == "temperature" {
		switch u.name {
		case "°C":
			return v
		case "°F":
			return v*9/5 + 32
		default:
			return v + 273.15
		}
	}
	return v / u.factor
}

// FormatNum prints a float compactly without exponent for everyday magnitudes.
func FormatNum(v float64) string {
	if v == 0 {
		return "0"
	}
	a := math.Abs(v)
	if a >= 1e15 || a < 1e-6 {
		return strconv.FormatFloat(v, 'g', 6, 64)
	}
	s := strconv.FormatFloat(v, 'f', min(12, max(0, 9-int(math.Floor(math.Log10(a))))), 64)
	if strings.Contains(s, ".") {
		s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	}
	return s
}

// Units converts "10 km" (all units in the category) or "10 km to mi".
func Units(in string) (Result, error) {
	if strings.TrimSpace(in) == "" {
		return Result{Info: "e.g. 10 km, 72 f, 1.5 GiB to MB"}, nil
	}
	m := unitInputRe.FindStringSubmatch(in)
	if m == nil {
		return Result{}, fmt.Errorf("write a number and a unit, e.g. 10 km")
	}
	v, err := strconv.ParseFloat(strings.NewReplacer(",", "", "_", "").Replace(m[1]), 64)
	if err != nil {
		return Result{}, fmt.Errorf("bad number %q", m[1])
	}
	ci, ui, ok := findUnit(m[2])
	if !ok {
		return Result{}, fmt.Errorf("unknown unit %q", m[2])
	}
	cat := unitCats[ci]
	base := toBase(cat.name, cat.units[ui], v)
	if m[3] != "" {
		tci, tui, ok := findUnit(m[3])
		if !ok {
			return Result{}, fmt.Errorf("unknown unit %q", m[3])
		}
		if tci != ci {
			return Result{}, fmt.Errorf("can't convert %s to %s", cat.name, unitCats[tci].name)
		}
		out := FormatNum(fromBase(cat.name, cat.units[tui], base))
		return Result{Out: out + " " + cat.units[tui].name, Info: cat.name, Copy: out}, nil
	}
	var b strings.Builder
	for i, u := range cat.units {
		val := FormatNum(fromBase(cat.name, u, base))
		line := dimLabel(u.name, 6) + val
		if i == ui {
			line = dimLabel(u.name, 6) + insStyle.Render(val)
		}
		b.WriteString(line + "\n")
	}
	return Result{Out: strings.TrimRight(b.String(), "\n"), Info: cat.name}, nil
}
