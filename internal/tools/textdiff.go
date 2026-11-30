package tools

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/sergi/go-diff/diffmatchpatch"
)

var (
	insStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#A6E3A1"))
	remStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#F38BA8"))
	insWord  = lipgloss.NewStyle().Background(lipgloss.Color("#2F4A35")).Foreground(lipgloss.Color("#A6E3A1"))
	remWord  = lipgloss.NewStyle().Background(lipgloss.Color("#4A2F35")).Foreground(lipgloss.Color("#F38BA8")).Strikethrough(true)
)

func normLine(s string, ignoreWS, ignoreCase bool) string {
	if ignoreWS {
		s = strings.Join(strings.Fields(s), " ")
	}
	if ignoreCase {
		s = strings.ToLower(s)
	}
	return s
}

// TextCompare diffs a and b. gran: 0 lines, 1 words, 2 characters.
func TextCompare(a, b string, gran int, ignoreWS, ignoreCase bool) (Result, error) {
	if a == "" || b == "" {
		return Result{Info: "paste text on both sides"}, nil
	}
	dmp := diffmatchpatch.New()
	if gran == 0 {
		return lineDiff(dmp, a, b, ignoreWS, ignoreCase), nil
	}
	ta, tb := a, b
	if ignoreCase {
		ta, tb = strings.ToLower(a), strings.ToLower(b)
	}
	var diffs []diffmatchpatch.Diff
	if gran == 1 {
		diffs = wordDiff(dmp, ta, tb)
	} else {
		diffs = dmp.DiffCleanupSemantic(dmp.DiffMain(ta, tb, false))
	}
	var out strings.Builder
	ins, del := 0, 0
	for _, d := range diffs {
		switch d.Type {
		case diffmatchpatch.DiffEqual:
			out.WriteString(d.Text)
		case diffmatchpatch.DiffInsert:
			if ignoreWS && strings.TrimSpace(d.Text) == "" {
				out.WriteString(d.Text)
				continue
			}
			ins++
			out.WriteString(insWord.Render(d.Text))
		case diffmatchpatch.DiffDelete:
			if ignoreWS && strings.TrimSpace(d.Text) == "" {
				continue
			}
			del++
			out.WriteString(remWord.Render(d.Text))
		}
	}
	info := fmt.Sprintf("+%d −%d", ins, del)
	if ins+del == 0 {
		info = "identical"
	}
	return Result{Out: out.String(), Info: info}, nil
}

// wordDiff tokenises into words and whitespace so changes snap to word boundaries.
func wordDiff(dmp *diffmatchpatch.DiffMatchPatch, a, b string) []diffmatchpatch.Diff {
	vocab := map[string]rune{}
	var words []string
	enc := func(s string) string {
		var sb strings.Builder
		for _, tok := range tokenizeWords(s) {
			r, ok := vocab[tok]
			if !ok {
				r = rune(0xE000 + len(words)) // private use area keeps runes valid
				if len(words) >= 0x1800 {
					r = rune(0xF0000 + len(words))
				}
				vocab[tok] = r
				words = append(words, tok)
			}
			sb.WriteRune(r)
		}
		return sb.String()
	}
	ea, eb := enc(a), enc(b)
	diffs := dmp.DiffMain(ea, eb, false)
	dec := map[rune]string{}
	for tok, r := range vocab {
		dec[r] = tok
	}
	for i := range diffs {
		var sb strings.Builder
		for _, r := range diffs[i].Text {
			sb.WriteString(dec[r])
		}
		diffs[i].Text = sb.String()
	}
	return diffs
}

func tokenizeWords(s string) []string {
	var toks []string
	start := 0
	kind := func(r rune) int {
		switch {
		case r == ' ' || r == '\t' || r == '\n' || r == '\r':
			return 0
		case r >= '0' && r <= '9', r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r == '_', r > 127:
			return 1
		}
		return 2
	}
	rs := []rune(s)
	for i := 1; i <= len(rs); i++ {
		if i == len(rs) || kind(rs[i]) != kind(rs[i-1]) || kind(rs[i]) == 2 {
			toks = append(toks, string(rs[start:i]))
			start = i
		}
	}
	return toks
}

func lineDiff(dmp *diffmatchpatch.DiffMatchPatch, a, b string, ignoreWS, ignoreCase bool) Result {
	la, lb := strings.Split(a, "\n"), strings.Split(b, "\n")
	na, nb := make([]string, len(la)), make([]string, len(lb))
	for i, l := range la {
		na[i] = normLine(l, ignoreWS, ignoreCase)
	}
	for i, l := range lb {
		nb[i] = normLine(l, ignoreWS, ignoreCase)
	}
	ca, cb, lines := dmp.DiffLinesToRunes(strings.Join(na, "\n")+"\n", strings.Join(nb, "\n")+"\n")
	_ = lines
	diffs := dmp.DiffMainRunes(ca, cb, false)
	var out, plain strings.Builder
	ia, ib, ins, del := 0, 0, 0, 0
	for _, d := range diffs {
		n := len([]rune(d.Text))
		for k := 0; k < n; k++ {
			switch d.Type {
			case diffmatchpatch.DiffEqual:
				fmt.Fprintf(&out, "%s  %s\n", dimStyle.Render(fmt.Sprintf("%4d", ib+1)), lb[ib])
				fmt.Fprintf(&plain, "  %s\n", lb[ib])
				ia++
				ib++
			case diffmatchpatch.DiffDelete:
				out.WriteString(remStyle.Render(fmt.Sprintf("%4s- %s", "", la[ia])) + "\n")
				fmt.Fprintf(&plain, "- %s\n", la[ia])
				ia++
				del++
			case diffmatchpatch.DiffInsert:
				out.WriteString(insStyle.Render(fmt.Sprintf("%4d+ %s", ib+1, lb[ib])) + "\n")
				fmt.Fprintf(&plain, "+ %s\n", lb[ib])
				ib++
				ins++
			}
		}
	}
	info := fmt.Sprintf("+%d −%d lines", ins, del)
	if ins+del == 0 {
		info = "identical"
	}
	return Result{Out: strings.TrimRight(out.String(), "\n"), Info: info, Copy: strings.TrimRight(plain.String(), "\n")}
}
