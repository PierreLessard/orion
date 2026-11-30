package tools

import (
	"fmt"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/tiktoken-go/tokenizer"
)

var (
	codecOnce sync.Once
	o200k     tokenizer.Codec
	cl100k    tokenizer.Codec
)

func codecs() (tokenizer.Codec, tokenizer.Codec) {
	codecOnce.Do(func() {
		o200k, _ = tokenizer.Get(tokenizer.O200kBase)
		cl100k, _ = tokenizer.Get(tokenizer.Cl100kBase)
	})
	return o200k, cl100k
}

// ContextSizes in option order.
var ContextSizes = []int{128_000, 200_000, 1_000_000}

// TokenCount counts tokens. OpenAI counts are exact (tiktoken); others are
// rough character-based estimates and are labelled as such.
func TokenCount(s string, ctx int) (Result, error) {
	if s == "" {
		return Result{Info: "paste text to count"}, nil
	}
	a, b := codecs()
	n200, _ := a.Count(s)
	n100, _ := b.Count(s)
	chars := utf8.RuneCountInString(s)
	words := len(strings.Fields(s))
	lines := strings.Count(s, "\n") + 1
	size := ContextSizes[ctx]

	rows := [][2]string{
		{"o200k_base", fmt.Sprintf("%s tokens  %s", commas(n200), dimStyle.Render("exact · GPT-4o, GPT-4.1, o-series, GPT-5"))},
		{"cl100k_base", fmt.Sprintf("%s tokens  %s", commas(n100), dimStyle.Render("exact · GPT-4, GPT-3.5"))},
		{"Claude", fmt.Sprintf("~%s tokens  %s", commas(chars*10/35), dimStyle.Render("estimate · chars ÷ 3.5"))},
		{"Gemini", fmt.Sprintf("~%s tokens  %s", commas(chars/4), dimStyle.Render("estimate · chars ÷ 4"))},
		{"", ""},
		{"characters", commas(chars)},
		{"bytes", commas(len(s))},
		{"words", commas(words)},
		{"lines", commas(lines)},
		{"", ""},
		{"context", fmt.Sprintf("%s %.1f%% of %s (o200k)", bar(float64(n200)/float64(size), 24), 100*float64(n200)/float64(size), shortNum(size))},
	}
	var sb strings.Builder
	for _, r := range rows {
		if r[0] == "" {
			sb.WriteString("\n")
			continue
		}
		sb.WriteString(dimLabel(r[0], 11) + r[1] + "\n")
	}
	return Result{Out: strings.TrimRight(sb.String(), "\n"), Copy: fmt.Sprint(n200)}, nil
}

func bar(frac float64, w int) string {
	frac = min(max(frac, 0), 1)
	n := int(frac*float64(w) + 0.5)
	return insStyle.Render(strings.Repeat("█", n)) + dimStyle.Render(strings.Repeat("░", w-n))
}

func commas(n int) string {
	s := fmt.Sprint(n)
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	if neg {
		return "-" + s
	}
	return s
}

func shortNum(n int) string {
	if n >= 1_000_000 {
		return fmt.Sprintf("%dM", n/1_000_000)
	}
	return fmt.Sprintf("%dK", n/1000)
}
