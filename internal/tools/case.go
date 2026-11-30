package tools

import (
	"strings"
	"unicode"
)

// SplitWords splits identifiers and prose into words: "parseHTTPRequest v2"
// → parse, HTTP, Request, v2.
func SplitWords(s string) []string {
	var words []string
	var cur []rune
	flush := func() {
		if len(cur) > 0 {
			words = append(words, string(cur))
			cur = nil
		}
	}
	rs := []rune(s)
	for i, r := range rs {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			flush()
			continue
		}
		if len(cur) > 0 && unicode.IsUpper(r) {
			prev := cur[len(cur)-1]
			nextLower := i+1 < len(rs) && unicode.IsLower(rs[i+1])
			if unicode.IsLower(prev) || unicode.IsDigit(prev) || (unicode.IsUpper(prev) && nextLower) {
				flush()
			}
		}
		cur = append(cur, r)
	}
	flush()
	return words
}

func capitalize(w string) string {
	r := []rune(strings.ToLower(w))
	if len(r) == 0 {
		return ""
	}
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}

func mapJoin(ws []string, f func(int, string) string, sep string) string {
	out := make([]string, len(ws))
	for i, w := range ws {
		out[i] = f(i, w)
	}
	return strings.Join(out, sep)
}

var lower = func(_ int, w string) string { return strings.ToLower(w) }
var upper = func(_ int, w string) string { return strings.ToUpper(w) }
var title = func(_ int, w string) string { return capitalize(w) }

// CaseNames lists the conversions in output order.
var CaseNames = []string{"camelCase", "PascalCase", "snake_case", "SCREAMING_SNAKE", "kebab-case", "Train-Case", "dot.case", "path/case", "Title Case", "Sentence case", "lower case", "UPPER CASE", "slug"}

// ConvertCase converts s to the named case.
func ConvertCase(s, name string) string {
	ws := SplitWords(s)
	switch name {
	case "camelCase":
		return mapJoin(ws, func(i int, w string) string {
			if i == 0 {
				return strings.ToLower(w)
			}
			return capitalize(w)
		}, "")
	case "PascalCase":
		return mapJoin(ws, title, "")
	case "snake_case":
		return mapJoin(ws, lower, "_")
	case "SCREAMING_SNAKE":
		return mapJoin(ws, upper, "_")
	case "kebab-case":
		return mapJoin(ws, lower, "-")
	case "Train-Case":
		return mapJoin(ws, title, "-")
	case "dot.case":
		return mapJoin(ws, lower, ".")
	case "path/case":
		return mapJoin(ws, lower, "/")
	case "Title Case":
		return mapJoin(ws, title, " ")
	case "Sentence case":
		return mapJoin(ws, func(i int, w string) string {
			if i == 0 {
				return capitalize(w)
			}
			return strings.ToLower(w)
		}, " ")
	case "lower case":
		return mapJoin(ws, lower, " ")
	case "UPPER CASE":
		return mapJoin(ws, upper, " ")
	case "slug":
		return Slug(s)
	}
	return s
}

// Slug makes a URL slug, folding common accents to ASCII.
func Slug(s string) string {
	fold := strings.NewReplacer("à", "a", "á", "a", "â", "a", "ä", "a", "ã", "a", "å", "a", "æ", "ae", "ç", "c",
		"è", "e", "é", "e", "ê", "e", "ë", "e", "ì", "i", "í", "i", "î", "i", "ï", "i", "ñ", "n",
		"ò", "o", "ó", "o", "ô", "o", "ö", "o", "õ", "o", "ø", "o", "œ", "oe", "ß", "ss",
		"ù", "u", "ú", "u", "û", "u", "ü", "u", "ý", "y", "ÿ", "y")
	s = fold.Replace(strings.ToLower(s))
	var ws []string
	for _, w := range strings.FieldsFunc(s, func(r rune) bool { return !(r < 128 && (unicode.IsLetter(r) || unicode.IsDigit(r))) }) {
		ws = append(ws, w)
	}
	return strings.Join(ws, "-")
}

// Cases converts every line of s into every case. If only is >= 0, output
// just that case (for copying).
func Cases(s string, only int) Result {
	if strings.TrimSpace(s) == "" {
		return R("")
	}
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	conv := func(name string) string {
		out := make([]string, len(lines))
		for i, l := range lines {
			out[i] = ConvertCase(l, name)
		}
		return strings.Join(out, "\n")
	}
	if only > 0 {
		out := conv(CaseNames[only-1])
		return Result{Out: out}
	}
	var b strings.Builder
	w := 0
	for _, n := range CaseNames {
		w = max(w, len(n))
	}
	for _, n := range CaseNames {
		v := conv(n)
		if len(lines) == 1 {
			b.WriteString(dimLabel(n, w) + v + "\n")
		} else {
			b.WriteString(dimLine(n) + "\n" + v + "\n\n")
		}
	}
	return R(strings.TrimRight(b.String(), "\n"))
}

func dimLabel(s string, w int) string {
	return dimStyle.Render(s + strings.Repeat(" ", w-len([]rune(s))+2))
}
