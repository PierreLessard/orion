package ui

import (
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Warm palette: sunshine → tangerine → coral → ember.
var warm = []color.Color{
	lipgloss.Color("#FFE45C"),
	lipgloss.Color("#FFB347"),
	lipgloss.Color("#FF7A59"),
	lipgloss.Color("#F2385A"),
}

var (
	accent = lipgloss.Color("#FFB347")
	hot    = lipgloss.Color("#FF7A59")
	ember  = lipgloss.Color("#F2385A")
	dim    = lipgloss.Color("#6E6A86")
	faint  = lipgloss.Color("#45415A")
	text   = lipgloss.Color("#E8E3F0")
	ink    = lipgloss.Color("#1A1423")
	red    = lipgloss.Color("#F2385A")

	dimStyle   = lipgloss.NewStyle().Foreground(dim)
	faintStyle = lipgloss.NewStyle().Foreground(faint)
	textStyle  = lipgloss.NewStyle().Foreground(text)
	errStyle   = lipgloss.NewStyle().Foreground(red)
	keyStyle   = lipgloss.NewStyle().Foreground(accent).Bold(true)
	chipOn     = lipgloss.NewStyle().Foreground(ink).Background(hot).Bold(true).Padding(0, 1)
	pickStyle  = lipgloss.NewStyle().Foreground(ink).Background(hot).Bold(true)
	chipLabel  = lipgloss.NewStyle().Foreground(dim)
	chipValue  = lipgloss.NewStyle().Foreground(accent)
)

// palette returns n colors spread along the warm gradient.
func palette(n int) []color.Color {
	if n <= 1 {
		return warm[:1]
	}
	return lipgloss.Blend1D(n, warm...)
}

// gradient colors each rune of s along the warm gradient.
func gradient(s string, bold bool) string {
	rs := []rune(s)
	cs := palette(len(rs))
	var b strings.Builder
	for i, r := range rs {
		st := lipgloss.NewStyle().Foreground(cs[i]).Bold(bold)
		b.WriteString(st.Render(string(r)))
	}
	return b.String()
}

// gradientLines colors several lines by column, so letters line up in color.
func gradientLines(lines []string) string {
	w := 0
	for _, l := range lines {
		w = max(w, len([]rune(l)))
	}
	cs := palette(w)
	out := make([]string, len(lines))
	for i, l := range lines {
		var b strings.Builder
		for j, r := range []rune(l) {
			if r == ' ' {
				b.WriteRune(r)
				continue
			}
			b.WriteString(lipgloss.NewStyle().Foreground(cs[j]).Render(string(r)))
		}
		out[i] = b.String()
	}
	return strings.Join(out, "\n")
}

var logo = []string{
	"█▀█ █▀█ █ █▀█ █▄ █",
	"█▄█ █▀▄ █ █▄█ █ ▀█",
}

// box draws a rounded panel with a title in the top border. Focused panels
// get a warm gradient border; others a faint one.
func box(title, info, body string, w int, focused bool) string {
	inner := max(1, w-4)
	cs := palette(max(2, w))
	edge := func(i int, s string) string {
		if !focused {
			return faintStyle.Render(s)
		}
		return lipgloss.NewStyle().Foreground(cs[min(i, len(cs)-1)]).Render(s)
	}
	border := func(from int, s string) string {
		var b strings.Builder
		for i, r := range []rune(s) {
			b.WriteString(edge(from+i, string(r)))
		}
		return b.String()
	}

	label := title
	if focused {
		label = gradient(title, true)
	} else {
		label = dimStyle.Bold(true).Render(title)
	}
	head := border(0, "╭─ ") + label
	used := 3 + ansi.StringWidth(title)
	if info != "" && used+len([]rune(info))+5 < w {
		head += faintStyle.Render(" · ") + dimStyle.Render(info)
		used += 3 + ansi.StringWidth(info)
	}
	head += " " + border(used+1, strings.Repeat("─", max(0, w-used-2))+"╮")

	var b strings.Builder
	b.WriteString(head + "\n")
	left, right := edge(0, "│"), edge(w-1, "│")
	for _, line := range strings.Split(body, "\n") {
		line = ansi.Truncate(line, inner, "…")
		pad := inner - ansi.StringWidth(line)
		b.WriteString(left + " " + line + strings.Repeat(" ", max(0, pad)) + " " + right + "\n")
	}
	b.WriteString(border(0, "╰"+strings.Repeat("─", max(0, w-2))+"╯"))
	return b.String()
}

// keys renders a footer like "tab next · ^y copy".
func keys(pairs ...string) string {
	var parts []string
	for i := 0; i+1 < len(pairs); i += 2 {
		parts = append(parts, keyStyle.Render(pairs[i])+" "+dimStyle.Render(pairs[i+1]))
	}
	return strings.Join(parts, faintStyle.Render("  •  "))
}
