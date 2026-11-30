package tools

import (
	"fmt"
	"regexp"
	"strings"

	"charm.land/lipgloss/v2"
)

var matchStyles = []lipgloss.Style{
	lipgloss.NewStyle().Background(lipgloss.Color("#FFB347")).Foreground(lipgloss.Color("#1A1423")),
	lipgloss.NewStyle().Background(lipgloss.Color("#FF7A59")).Foreground(lipgloss.Color("#1A1423")),
}

// Regex implements the regex tester (Go RE2 syntax).
func Regex(pattern, text, repl string, ci, multi, dotall bool) (Result, error) {
	if pattern == "" {
		return Result{Info: "Go RE2 syntax"}, nil
	}
	flags := ""
	if ci {
		flags += "i"
	}
	if multi {
		flags += "m"
	}
	if dotall {
		flags += "s"
	}
	p := pattern
	if flags != "" {
		p = "(?" + flags + ")" + pattern
	}
	re, err := regexp.Compile(p)
	if err != nil {
		return Result{}, err
	}
	locs := re.FindAllStringSubmatchIndex(text, -1)

	var hl strings.Builder
	last := 0
	for i, loc := range locs {
		hl.WriteString(text[last:loc[0]])
		m := text[loc[0]:loc[1]]
		if m == "" {
			m = "∅"
		}
		hl.WriteString(matchStyles[i%2].Render(m))
		last = loc[1]
	}
	hl.WriteString(text[last:])

	var b strings.Builder
	b.WriteString(hl.String())
	if repl != "" {
		b.WriteString("\n\n" + dimLine("replaced") + "\n")
		b.WriteString(re.ReplaceAllString(text, repl))
	}
	if len(locs) > 0 {
		b.WriteString("\n\n" + dimLine("matches") + "\n")
		names := re.SubexpNames()
		for i, loc := range locs {
			fmt.Fprintf(&b, "%d  [%d:%d]  %q\n", i+1, loc[0], loc[1], text[loc[0]:loc[1]])
			for g := 1; g*2 < len(loc); g++ {
				label := fmt.Sprintf("$%d", g)
				if names[g] != "" {
					label += " " + names[g]
				}
				val := "<unmatched>"
				if loc[2*g] >= 0 {
					val = fmt.Sprintf("%q", text[loc[2*g]:loc[2*g+1]])
				}
				fmt.Fprintf(&b, "     %s  %s\n", label, val)
			}
		}
	}
	info := fmt.Sprintf("%d matches", len(locs))
	if len(locs) == 1 {
		info = "1 match"
	}
	copyText := text
	if repl != "" {
		copyText = re.ReplaceAllString(text, repl)
	}
	return Result{Out: strings.TrimRight(b.String(), "\n"), Info: info, Copy: copyText}, nil
}

func dimLine(s string) string {
	return sectionStyle.Render("✦ " + s)
}
