package tools

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
	"golang.org/x/image/colornames"
)

// RGBA is a color with channels in 0..1.
type RGBA struct{ R, G, B, A float64 }

var fnRe = regexp.MustCompile(`(?i)^(rgba?|hsla?|hwb|hsv|oklch)\(\s*(.*?)\s*\)$`)

func parseComp(s string, scale float64) (float64, error) {
	if strings.HasSuffix(s, "%") {
		v, err := strconv.ParseFloat(strings.TrimSuffix(s, "%"), 64)
		return v / 100 * scale, err
	}
	return strconv.ParseFloat(s, 64)
}

func parseHue(s string) (float64, error) {
	s = strings.ToLower(s)
	switch {
	case strings.HasSuffix(s, "deg"):
		return strconv.ParseFloat(strings.TrimSuffix(s, "deg"), 64)
	case strings.HasSuffix(s, "turn"):
		v, err := strconv.ParseFloat(strings.TrimSuffix(s, "turn"), 64)
		return v * 360, err
	case strings.HasSuffix(s, "rad"):
		v, err := strconv.ParseFloat(strings.TrimSuffix(s, "rad"), 64)
		return v * 180 / math.Pi, err
	}
	return strconv.ParseFloat(s, 64)
}

// ParseColor reads hex, rgb(), hsl(), hwb(), hsv(), oklch(), "r, g, b" and CSS names.
func ParseColor(s string) (RGBA, error) {
	s = strings.TrimSpace(s)
	ls := strings.ToLower(s)
	if c, ok := colornames.Map[ls]; ok {
		return RGBA{float64(c.R) / 255, float64(c.G) / 255, float64(c.B) / 255, 1}, nil
	}
	if ls == "transparent" {
		return RGBA{0, 0, 0, 0}, nil
	}
	h := strings.TrimPrefix(ls, "#")
	if isHex(h) && (len(h) == 3 || len(h) == 4 || len(h) == 6 || len(h) == 8) {
		if len(h) <= 4 {
			var e strings.Builder
			for _, c := range h {
				e.WriteRune(c)
				e.WriteRune(c)
			}
			h = e.String()
		}
		if len(h) == 6 {
			h += "ff"
		}
		v, _ := strconv.ParseUint(h, 16, 32)
		return RGBA{float64(v>>24&0xff) / 255, float64(v>>16&0xff) / 255, float64(v>>8&0xff) / 255, float64(v&0xff) / 255}, nil
	}
	fn, args := "rgb", ls
	if m := fnRe.FindStringSubmatch(ls); m != nil {
		fn, args = strings.TrimSuffix(m[1], "a"), m[2]
	}
	parts := strings.FieldsFunc(args, func(r rune) bool { return r == ',' || r == ' ' || r == '/' })
	if len(parts) < 3 || len(parts) > 4 {
		return RGBA{}, fmt.Errorf("can't read %q as a color", s)
	}
	alpha := 1.0
	if len(parts) == 4 {
		a, err := parseComp(parts[3], 1)
		if err != nil {
			return RGBA{}, err
		}
		alpha = a
	}
	var err error
	val := func(i int, scale float64) float64 {
		v, e := parseComp(parts[i], scale)
		if e != nil {
			err = e
		}
		return v
	}
	var c RGBA
	switch fn {
	case "rgb":
		c = RGBA{val(0, 255) / 255, val(1, 255) / 255, val(2, 255) / 255, alpha}
	case "hsl", "hsv", "hwb":
		hue, e := parseHue(parts[0])
		if e != nil {
			return RGBA{}, e
		}
		x, y := val(1, 100)/100, val(2, 100)/100
		switch fn {
		case "hsl":
			c = hslToRGB(hue, x, y)
		case "hsv":
			c = hsvToRGB(hue, x, y)
		default:
			if x+y >= 1 {
				g := x / (x + y)
				c = RGBA{g, g, g, 1}
			} else {
				c = hsvToRGB(hue, 1-x/(1-y), 1-y)
			}
		}
		c.A = alpha
	case "oklch":
		l := val(0, 1)
		ch := val(1, 0.4)
		hue, e := parseHue(parts[2])
		if e != nil {
			return RGBA{}, e
		}
		c = oklchToRGB(l, ch, hue)
		c.A = alpha
	}
	if err != nil {
		return RGBA{}, fmt.Errorf("can't read %q as a color", s)
	}
	c.R, c.G, c.B, c.A = clamp01(c.R), clamp01(c.G), clamp01(c.B), clamp01(c.A)
	return c, nil
}

func clamp01(v float64) float64 { return math.Min(1, math.Max(0, v)) }

func hslToRGB(h, s, l float64) RGBA {
	h = math.Mod(math.Mod(h, 360)+360, 360)
	c := (1 - math.Abs(2*l-1)) * s
	return hcmToRGB(h, c, l-c/2)
}

func hsvToRGB(h, s, v float64) RGBA {
	h = math.Mod(math.Mod(h, 360)+360, 360)
	c := v * s
	return hcmToRGB(h, c, v-c)
}

func hcmToRGB(h, c, m float64) RGBA {
	x := c * (1 - math.Abs(math.Mod(h/60, 2)-1))
	var r, g, b float64
	switch {
	case h < 60:
		r, g, b = c, x, 0
	case h < 120:
		r, g, b = x, c, 0
	case h < 180:
		r, g, b = 0, c, x
	case h < 240:
		r, g, b = 0, x, c
	case h < 300:
		r, g, b = x, 0, c
	default:
		r, g, b = c, 0, x
	}
	return RGBA{r + m, g + m, b + m, 1}
}

// HSL returns hue (deg), saturation and lightness (0..1).
func (c RGBA) HSL() (float64, float64, float64) {
	mx, mn := math.Max(c.R, math.Max(c.G, c.B)), math.Min(c.R, math.Min(c.G, c.B))
	l := (mx + mn) / 2
	d := mx - mn
	if d == 0 {
		return 0, 0, l
	}
	s := d / (1 - math.Abs(2*l-1))
	return c.hue(mx, d), s, l
}

func (c RGBA) hue(mx, d float64) float64 {
	var h float64
	switch mx {
	case c.R:
		h = math.Mod((c.G-c.B)/d, 6)
	case c.G:
		h = (c.B-c.R)/d + 2
	default:
		h = (c.R-c.G)/d + 4
	}
	h *= 60
	if h < 0 {
		h += 360
	}
	return h
}

// HSV returns hue (deg), saturation and value (0..1).
func (c RGBA) HSV() (float64, float64, float64) {
	mx, mn := math.Max(c.R, math.Max(c.G, c.B)), math.Min(c.R, math.Min(c.G, c.B))
	d := mx - mn
	if mx == 0 {
		return 0, 0, 0
	}
	h := 0.0
	if d != 0 {
		h = c.hue(mx, d)
	}
	return h, d / mx, mx
}

func srgbToLinear(v float64) float64 {
	if v <= 0.04045 {
		return v / 12.92
	}
	return math.Pow((v+0.055)/1.055, 2.4)
}

func linearToSRGB(v float64) float64 {
	if v <= 0.0031308 {
		return v * 12.92
	}
	return 1.055*math.Pow(v, 1/2.4) - 0.055
}

// OKLCH returns lightness (0..1), chroma and hue (deg).
func (c RGBA) OKLCH() (float64, float64, float64) {
	r, g, b := srgbToLinear(c.R), srgbToLinear(c.G), srgbToLinear(c.B)
	l := math.Cbrt(0.4122214708*r + 0.5363325363*g + 0.0514459929*b)
	m := math.Cbrt(0.2119034982*r + 0.6806995451*g + 0.1073969566*b)
	s := math.Cbrt(0.0883024619*r + 0.2817188376*g + 0.6299787005*b)
	L := 0.2104542553*l + 0.7936177850*m - 0.0040720468*s
	A := 1.9779984951*l - 2.4285922050*m + 0.4505937099*s
	B := 0.0259040371*l + 0.7827717662*m - 0.8086757660*s
	C := math.Hypot(A, B)
	H := math.Atan2(B, A) * 180 / math.Pi
	if H < 0 {
		H += 360
	}
	return L, C, H
}

func oklchToRGB(L, C, H float64) RGBA {
	a, b := C*math.Cos(H*math.Pi/180), C*math.Sin(H*math.Pi/180)
	l := math.Pow(L+0.3963377774*a+0.2158037573*b, 3)
	m := math.Pow(L-0.1055613458*a-0.0638541728*b, 3)
	s := math.Pow(L-0.0894841775*a-1.2914855480*b, 3)
	return RGBA{
		clamp01(linearToSRGB(4.0767416621*l - 3.3077115913*m + 0.2309699292*s)),
		clamp01(linearToSRGB(-1.2684380046*l + 2.6097574011*m - 0.3413193965*s)),
		clamp01(linearToSRGB(-0.0041960863*l - 0.7034186147*m + 1.7076147010*s)),
		1,
	}
}

func b8(v float64) int { return int(math.Round(v * 255)) }

// Hex renders #rrggbb (or #rrggbbaa when translucent).
func (c RGBA) Hex() string {
	s := fmt.Sprintf("#%02x%02x%02x", b8(c.R), b8(c.G), b8(c.B))
	if c.A < 1 {
		s += fmt.Sprintf("%02x", b8(c.A))
	}
	return s
}

// Luminance is WCAG relative luminance.
func (c RGBA) Luminance() float64 {
	return 0.2126*srgbToLinear(c.R) + 0.7152*srgbToLinear(c.G) + 0.0722*srgbToLinear(c.B)
}

// Contrast is the WCAG contrast ratio between two colors.
func Contrast(a, b RGBA) float64 {
	la, lb := a.Luminance()+0.05, b.Luminance()+0.05
	return math.Max(la, lb) / math.Min(la, lb)
}

func rnd(v float64, p int) string {
	return strconv.FormatFloat(math.Round(v*math.Pow10(p))/math.Pow10(p), 'f', -1, 64)
}

func swatch(c RGBA, w int) string {
	return lipgloss.NewStyle().Background(lipgloss.Color(fmt.Sprintf("#%02x%02x%02x", b8(c.R), b8(c.G), b8(c.B)))).Render(strings.Repeat(" ", w))
}

func wcag(r float64) string {
	switch {
	case r >= 7:
		return "AAA"
	case r >= 4.5:
		return "AA"
	case r >= 3:
		return "AA large"
	}
	return "fail"
}

// ColorTool renders conversions, contrast, shades and harmonies.
func ColorTool(in string) (Result, error) {
	if strings.TrimSpace(in) == "" {
		return Result{Info: "e.g. #7d9cff, rgb(255 0 0), hsl(200 80% 50%), tomato"}, nil
	}
	c, err := ParseColor(in)
	if err != nil {
		return Result{}, err
	}
	h, s, l := c.HSL()
	hv, sv, vv := c.HSV()
	L, C, H := c.OKLCH()
	alpha := ""
	if c.A < 1 {
		alpha = " / " + rnd(c.A, 2)
	}
	_, _, v := hv, sv, vv
	whiteness := (1 - sv) * v
	blackness := 1 - v

	var b strings.Builder
	sw := swatch(c, 14)
	b.WriteString(sw + "\n" + sw + "\n\n")
	rows := [][2]string{
		{"hex", c.Hex()},
		{"rgb", fmt.Sprintf("rgb(%d %d %d%s)", b8(c.R), b8(c.G), b8(c.B), alpha)},
		{"hsl", fmt.Sprintf("hsl(%s %s%% %s%%%s)", rnd(h, 1), rnd(s*100, 1), rnd(l*100, 1), alpha)},
		{"hsv", fmt.Sprintf("hsv(%s %s%% %s%%)", rnd(hv, 1), rnd(sv*100, 1), rnd(vv*100, 1))},
		{"hwb", fmt.Sprintf("hwb(%s %s%% %s%%%s)", rnd(hv, 1), rnd(whiteness*100, 1), rnd(blackness*100, 1), alpha)},
		{"oklch", fmt.Sprintf("oklch(%s%% %s %s%s)", rnd(L*100, 2), rnd(C, 4), rnd(H, 2), alpha)},
	}
	for _, r := range rows {
		b.WriteString(dimLabel(r[0], 6) + r[1] + "\n")
	}
	white, black := RGBA{1, 1, 1, 1}, RGBA{0, 0, 0, 1}
	cw, cb := Contrast(c, white), Contrast(c, black)
	b.WriteString("\n" + dimLine("contrast") + "\n")
	b.WriteString(fmt.Sprintf("%s on white  %s:1  %s\n", swatch(c, 2), rnd(cw, 2), wcag(cw)))
	b.WriteString(fmt.Sprintf("%s on black  %s:1  %s\n", swatch(c, 2), rnd(cb, 2), wcag(cb)))

	b.WriteString("\n" + dimLine("shades") + "\n")
	var shades, labels []string
	for i := 1; i <= 9; i++ {
		sh := hslToRGB(h, s, float64(10-i)/10)
		shades = append(shades, swatch(sh, 8))
		labels = append(labels, fmt.Sprintf("%-8s", sh.Hex()))
	}
	b.WriteString(strings.Join(shades, "") + "\n" + dimStyle.Render(strings.Join(labels, "")) + "\n")

	b.WriteString("\n" + dimLine("harmony") + "\n")
	harm := []struct {
		name string
		deg  []float64
	}{{"complement", []float64{180}}, {"analogous", []float64{-30, 30}}, {"triadic", []float64{120, 240}}, {"split", []float64{150, 210}}}
	for _, hm := range harm {
		line := dimLabel(hm.name, 11) + swatch(c, 4)
		names := []string{c.Hex()}
		for _, d := range hm.deg {
			o := hslToRGB(h+d, s, l)
			line += swatch(o, 4)
			names = append(names, o.Hex())
		}
		b.WriteString(line + "  " + dimStyle.Render(strings.Join(names, " ")) + "\n")
	}
	return Result{Out: strings.TrimRight(b.String(), "\n"), Copy: c.Hex()}, nil
}
