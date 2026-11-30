package tools

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	invisibleRe = regexp.MustCompile(`[\x{200B}\x{200C}\x{200D}\x{2060}\x{FEFF}\x{00AD}\x{180E}\x{200E}\x{200F}\x{202A}-\x{202E}\x{2066}-\x{2069}]`)
	spaceRe     = regexp.MustCompile(`[\x{00A0}\x{202F}\x{2007}\x{2009}\x{200A}\x{2002}-\x{2006}\x{2008}\x{205F}\x{3000}]`)
	citationRe  = regexp.MustCompile(`[ \t]*(?:【[^】]*】|\[\^?\d+(?:,\s*\d+)*\]|\(\s*(?:cite|source)[^)]*\)|\[oaicite:\d+\]\{index=\d+\}|::contentReference\[[^\]]*\]\{index=\d+\})`)
	mdHeadingRe = regexp.MustCompile(`(?m)^#{1,6}\s+`)
	mdBoldRe    = regexp.MustCompile(`\*\*([^*\n]+)\*\*|__([^_\n]+)__`)
	mdItalicRe  = regexp.MustCompile(`(^|[^*\w])\*([^*\n]+)\*|(^|[^_\w])_([^_\n]+)_`)
	mdCodeRe    = regexp.MustCompile("`([^`\n]+)`")
	mdLinkRe    = regexp.MustCompile(`!?\[([^\]]*)\]\(([^)]*)\)`)
	mdListRe    = regexp.MustCompile(`(?m)^(\s*)(?:[-*+]|\d+[.)])\s+`)
	mdQuoteRe   = regexp.MustCompile(`(?m)^>\s?`)
	mdRuleRe    = regexp.MustCompile(`(?m)^\s*(?:-{3,}|\*{3,}|_{3,})\s*$\n?`)
	trailingRe  = regexp.MustCompile(`(?m)[ \t]+$`)
	blankRe     = regexp.MustCompile(`\n{3,}`)
)

// AIClean removes invisible characters and AI chat artefacts.
// dashes: 0 keep, 1 em/en dash → hyphen, 2 em dash → comma.
func AIClean(s string, quotes, markdown, citations bool, dashes int) (Result, error) {
	if s == "" {
		return R(""), nil
	}
	var notes []string
	count := func(re *regexp.Regexp, label string) {
		if n := len(re.FindAllStringIndex(s, -1)); n > 0 {
			notes = append(notes, fmt.Sprintf("%d %s", n, label))
		}
	}
	count(invisibleRe, "invisible")
	s = invisibleRe.ReplaceAllString(s, "")
	count(spaceRe, "odd spaces")
	s = spaceRe.ReplaceAllString(s, " ")
	if citations {
		count(citationRe, "citations")
		s = citationRe.ReplaceAllString(s, "")
	}
	if quotes {
		r := strings.NewReplacer("“", `"`, "”", `"`, "„", `"`, "‟", `"`, "«", `"`, "»", `"`,
			"‘", "'", "’", "'", "‚", "'", "‛", "'", "…", "...", "′", "'", "″", `"`)
		before := s
		s = r.Replace(s)
		if s != before {
			notes = append(notes, "quotes")
		}
	}
	switch dashes {
	case 1:
		s = strings.NewReplacer(" — ", " - ", "—", " - ", "–", "-", "‒", "-", "―", "-").Replace(s)
	case 2:
		s = strings.NewReplacer(" — ", ", ", "—", ", ", " – ", ", ", "–", "-").Replace(s)
	}
	if markdown {
		s = mdRuleRe.ReplaceAllString(s, "")
		s = mdHeadingRe.ReplaceAllString(s, "")
		s = mdBoldRe.ReplaceAllString(s, "$1$2")
		s = mdItalicRe.ReplaceAllString(s, "$1$2$3$4")
		s = mdCodeRe.ReplaceAllString(s, "$1")
		s = mdLinkRe.ReplaceAllString(s, "$1")
		s = mdListRe.ReplaceAllString(s, "$1")
		s = mdQuoteRe.ReplaceAllString(s, "")
	}
	s = trailingRe.ReplaceAllString(s, "")
	s = blankRe.ReplaceAllString(s, "\n\n")
	info := "clean"
	if len(notes) > 0 {
		info = "removed " + strings.Join(notes, ", ")
	}
	return Result{Out: strings.TrimSpace(s), Info: info}, nil
}
