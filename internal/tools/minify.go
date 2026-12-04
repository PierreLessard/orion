package tools

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/tdewolff/minify/v2"
	"github.com/tdewolff/minify/v2/css"
	"github.com/tdewolff/minify/v2/html"
	"github.com/tdewolff/minify/v2/js"
	"github.com/tdewolff/minify/v2/svg"
	"github.com/tdewolff/minify/v2/xml"
)

// MinifyLangs in option order. Index 0 detects the language from the input.
var MinifyLangs = []string{"auto", "json", "js", "css", "html", "svg", "xml"}

var minifyTypes = map[string]string{
	"js": "application/javascript", "css": "text/css", "html": "text/html",
	"svg": "image/svg+xml", "xml": "text/xml",
}

func newMinifier(keepNames bool) *minify.M {
	m := minify.New()
	m.Add("application/javascript", &js.Minifier{KeepVarNames: keepNames})
	m.Add("text/css", &css.Minifier{})
	// Conservative HTML: keep html/head/body, end tags and attribute quotes so
	// pasted fragments stay valid wherever they go.
	m.Add("text/html", &html.Minifier{KeepDocumentTags: true, KeepEndTags: true, KeepQuotes: true, KeepSpecialComments: true})
	m.Add("image/svg+xml", &svg.Minifier{})
	m.Add("text/xml", &xml.Minifier{})
	return m
}

var (
	jsHint  = regexp.MustCompile(`\b(function|const|let|var|return|import|export|class|if|for|while|new|typeof|await|async|console)\b|=>|===|!==|\);`)
	cssRule = regexp.MustCompile(`(?s)^\s*(@[\w-]+[^{;]*[{;]|[^{}()=;]+\{[^{}]*:[^{}]*\})`)
)

// detectLang guesses the language of in, returning an index into MinifyLangs.
func detectLang(in string) int {
	s := strings.TrimSpace(in)
	low := strings.ToLower(s[:min(len(s), 512)])
	switch {
	case (s[0] == '{' || s[0] == '[') && json.Valid([]byte(s)):
		return 1
	case strings.HasPrefix(low, "<svg") || strings.HasPrefix(low, "<?xml") && strings.Contains(low, "<svg"):
		return 5
	case strings.HasPrefix(low, "<?xml"):
		return 6
	case s[0] == '<':
		return 4
	case cssRule.MatchString(s) && !jsHint.MatchString(s):
		return 3
	}
	return 2
}

// Minify strips whitespace and comments from code or JSON. keepNames stops
// the JS minifier from renaming local variables.
func Minify(in string, lang int, keepNames bool) (Result, error) {
	if strings.TrimSpace(in) == "" {
		return R(""), nil
	}
	detected := ""
	if lang == 0 {
		lang = detectLang(in)
		detected = " (auto)"
	}
	name := MinifyLangs[lang]
	var buf bytes.Buffer
	if name == "json" {
		// stdlib Compact keeps numbers, escapes and key order exactly as written.
		if err := json.Compact(&buf, []byte(in)); err != nil {
			if _, perr := ParseJSON(in); perr != nil {
				err = perr
			}
			return Result{}, fmt.Errorf("json: %v", err)
		}
	} else if err := newMinifier(keepNames).Minify(minifyTypes[name], &buf, strings.NewReader(in)); err != nil {
		return Result{}, fmt.Errorf("%s: %v", name, err)
	}
	info := fmt.Sprintf("%s%s · %d → %d bytes (%.0f%%)", name, detected, len(in), buf.Len(), 100*float64(buf.Len())/float64(len(in)))
	return Result{Out: buf.String(), Info: info}, nil
}
