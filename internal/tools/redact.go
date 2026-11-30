package tools

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

type redactRule struct {
	name  string
	re    *regexp.Regexp
	group int // submatch to replace; 0 = whole match
	check func(string) bool
}

var redactRules = []redactRule{
	{name: "PRIVATE_KEY", re: regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY-----[\s\S]*?-----END [A-Z ]*PRIVATE KEY-----`)},
	{name: "JWT", re: regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{8,}\.eyJ[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}`)},
	{name: "ANTHROPIC_KEY", re: regexp.MustCompile(`\bsk-ant-[A-Za-z0-9_-]{20,}`)},
	{name: "OPENAI_KEY", re: regexp.MustCompile(`\bsk-(?:proj-|svcacct-)?[A-Za-z0-9_-]{20,}`)},
	{name: "AWS_KEY", re: regexp.MustCompile(`\b(?:AKIA|ASIA)[0-9A-Z]{16}\b`)},
	{name: "AWS_SECRET", re: regexp.MustCompile(`(?i)aws_?secret_?access_?key\s*[:=]\s*["']?([A-Za-z0-9/+=]{40})`), group: 1},
	{name: "GITHUB_TOKEN", re: regexp.MustCompile(`\b(?:gh[pousr]_[A-Za-z0-9]{36,}|github_pat_[A-Za-z0-9_]{22,})`)},
	{name: "GITLAB_TOKEN", re: regexp.MustCompile(`\bglpat-[A-Za-z0-9_-]{20,}`)},
	{name: "SLACK_TOKEN", re: regexp.MustCompile(`\bxox[abposr]-[A-Za-z0-9-]{10,}`)},
	{name: "STRIPE_KEY", re: regexp.MustCompile(`\b(?:sk|rk|pk)_(?:live|test)_[A-Za-z0-9]{16,}`)},
	{name: "GOOGLE_KEY", re: regexp.MustCompile(`\bAIza[0-9A-Za-z_-]{35}`)},
	{name: "TOKEN", re: regexp.MustCompile(`(?i)\bbearer\s+([A-Za-z0-9._~+/=-]{16,})`), group: 1},
	{name: "PASSWORD", re: regexp.MustCompile(`[a-zA-Z][a-zA-Z0-9+.-]*://[^\s:/@]+:([^\s@/]+)@`), group: 1},
	{name: "SECRET", re: regexp.MustCompile(`(?i)\b(?:password|passwd|pwd|secret|token|api[_-]?key|access[_-]?key|client[_-]?secret|auth)\b["']?\s*[:=]\s*["']?([^\s"',;\[\]{}]{4,})`), group: 1},
	{name: "EMAIL", re: regexp.MustCompile(`\b[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}\b`)},
	{name: "CARD", re: regexp.MustCompile(`\b\d(?:[ -]?\d){12,18}\b`), check: func(s string) bool { return Luhn(digitsOnly(s)) }},
	{name: "SSN", re: regexp.MustCompile(`\b\d{3}-\d{2}-\d{4}\b`)},
	{name: "IBAN", re: regexp.MustCompile(`\b[A-Z]{2}\d{2}(?: ?[A-Z0-9]{4}){3,7}(?: ?[A-Z0-9]{1,3})?\b`)},
	{name: "PHONE", re: regexp.MustCompile(`(?:\+\d{1,3}[\s.-]?)?\(?\d{3}\)?[\s.-]?\d{3}[\s.-]?\d{4}\b`)},
	{name: "IP", re: regexp.MustCompile(`\b(?:(?:25[0-5]|2[0-4]\d|1?\d?\d)\.){3}(?:25[0-5]|2[0-4]\d|1?\d?\d)\b`)},
}

func digitsOnly(s string) string {
	var b strings.Builder
	for _, c := range s {
		if c >= '0' && c <= '9' {
			b.WriteRune(c)
		}
	}
	return b.String()
}

// Redactor keeps the placeholder ↔ value map so a reply can be restored.
type Redactor struct {
	byValue map[string]string
	byLabel map[string]string
	counts  map[string]int
}

func NewRedactor() *Redactor {
	return &Redactor{byValue: map[string]string{}, byLabel: map[string]string{}, counts: map[string]int{}}
}

func (r *Redactor) label(kind, val string) string {
	if l, ok := r.byValue[kind+"\x00"+val]; ok {
		return l
	}
	r.counts[kind]++
	l := fmt.Sprintf("[%s_%d]", kind, r.counts[kind])
	r.byValue[kind+"\x00"+val] = l
	r.byLabel[l] = val
	return l
}

// Redact replaces secrets and personal data with stable placeholders.
func (r *Redactor) Redact(s string) (string, map[string]int) {
	found := map[string]int{}
	for _, rule := range redactRules {
		locs := rule.re.FindAllStringSubmatchIndex(s, -1)
		if len(locs) == 0 {
			continue
		}
		var b strings.Builder
		last := 0
		for _, loc := range locs {
			st, en := loc[2*rule.group], loc[2*rule.group+1]
			if st < 0 || st < last {
				continue
			}
			val := s[st:en]
			if strings.HasPrefix(val, "[") && strings.HasSuffix(val, "]") {
				continue // already a placeholder
			}
			if rule.check != nil && !rule.check(val) {
				continue
			}
			b.WriteString(s[last:st])
			b.WriteString(r.label(rule.name, val))
			found[rule.name]++
			last = en
		}
		b.WriteString(s[last:])
		s = b.String()
	}
	return s, found
}

var placeholderRe = regexp.MustCompile(`\[[A-Z_]+_\d+\]`)

// Restore puts original values back in place of known placeholders.
func (r *Redactor) Restore(s string) (string, int) {
	n := 0
	out := placeholderRe.ReplaceAllStringFunc(s, func(p string) string {
		if v, ok := r.byLabel[p]; ok {
			n++
			return v
		}
		return p
	})
	return out, n
}

// Run implements the tool. mode 0 redact, 1 restore.
func (r *Redactor) Run(in string, mode int) (Result, error) {
	if in == "" {
		return R(""), nil
	}
	if mode == 1 {
		out, n := r.Restore(in)
		if len(r.byLabel) == 0 {
			return Result{Out: out, Info: "nothing redacted yet this session"}, nil
		}
		return Result{Out: out, Info: fmt.Sprintf("restored %d placeholders", n)}, nil
	}
	out, found := r.Redact(in)
	if len(found) == 0 {
		return Result{Out: out, Info: "nothing found"}, nil
	}
	kinds := make([]string, 0, len(found))
	for k, n := range found {
		kinds = append(kinds, fmt.Sprintf("%s×%d", strings.ToLower(k), n))
	}
	sort.Strings(kinds)
	return Result{Out: out, Info: strings.Join(kinds, " ")}, nil
}
