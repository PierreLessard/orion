package ui

import (
	"time"

	"github.com/PierreLessard/orion/internal/tools"
)

var onOff = []string{"off", "on"}

func now() time.Time { return time.Now() }

func registry() []Tool {
	redactor := tools.NewRedactor()
	seed := uint64(time.Now().UnixNano())

	specs := []Spec{
		{
			Title: "JSON Viewer", Icon: "{}", Desc: "format, minify, sort, query; convert to YAML/XML",
			Fields:  []Field{{Label: "JSON", Multiline: true, Placeholder: `{"paste": "json here"}`}, {Label: "Query", Placeholder: "optional gjson path, e.g. users.#.name"}},
			Options: []Option{{"Output", []string{"pretty", "minify", "yaml", "xml"}}, {"Sort keys", onOff}, {"Indent", []string{"2", "4", "tab"}}},
			Run: func(in []string, o []int) (tools.Result, error) {
				return tools.JSONView(in[0], in[1], o[0], o[1] == 1, o[2])
			},
		},
		{
			Title: "Regex Tester", Icon: ".*", Desc: "live matches, capture groups and replace (Go RE2)",
			Fields:  []Field{{Label: "Pattern", Placeholder: `(\w+)@(\w+)\.com`}, {Label: "Text", Multiline: true}, {Label: "Replace with", Placeholder: "optional, $1 or ${name}"}},
			Options: []Option{{"Ignore case", onOff}, {"Multiline", onOff}, {"Dot matches \\n", onOff}},
			Run: func(in []string, o []int) (tools.Result, error) {
				return tools.Regex(in[0], in[1], in[2], o[0] == 1, o[1] == 1, o[2] == 1)
			},
		},
		{
			Title: "JSON Diff", Icon: "≠", Desc: "compare two JSON/YAML documents; output as JSON Patch",
			Fields:  []Field{{Label: "Left", Multiline: true}, {Label: "Right", Multiline: true}, {Label: "Match arrays by key", Placeholder: "optional, e.g. id"}},
			Options: []Option{{"Output", []string{"changes", "json patch"}}},
			Run: func(in []string, o []int) (tools.Result, error) {
				return tools.JSONDiff(in[0], in[1], in[2], o[0])
			},
		},
		{
			Title: "Lorem Ipsum", Icon: "¶", Desc: "placeholder text and fake names, emails, URLs",
			Fields:  []Field{{Label: "Count", Value: "3"}},
			Options: []Option{{"Kind", tools.LoremKinds}, {"Format", []string{"text", "json array"}}},
			Run: func(in []string, o []int) (tools.Result, error) {
				r, err := tools.Lorem(in[0], o[0], o[1] == 1, seed)
				r.Info = "ctrl+r for new text"
				return r, err
			},
		},
		{
			Title: "Canadian SIN", Icon: "№", Desc: "generate Luhn-valid test SINs, regular and temporary (9xx)",
			Fields:  []Field{{Label: "Count", Value: "5"}},
			Options: []Option{{"Format", []string{"123 456 789", "123-456-789", "123456789"}}},
			Run: func(in []string, o []int) (tools.Result, error) {
				return tools.SINs(in[0], o[0], seed)
			},
		},
		{
			Title: "Base64", Icon: "64", Desc: "encode/decode Base64, Base64URL, Base32",
			Fields:  []Field{{Label: "Input", Multiline: true}},
			Options: []Option{{"Mode", []string{"encode", "decode"}}, {"Encoding", tools.BaseEncodings}},
			Run: func(in []string, o []int) (tools.Result, error) {
				return tools.BaseCodec(in[0], o[1], o[0] == 1)
			},
		},
		{
			Title: "Case Converter", Icon: "Aa", Desc: "camelCase, snake_case, kebab-case, slugs and more",
			Fields:  []Field{{Label: "Text", Multiline: true, Placeholder: "one item per line"}},
			Options: []Option{{"Show", append([]string{"all"}, tools.CaseNames...)}},
			Run: func(in []string, o []int) (tools.Result, error) {
				return tools.Cases(in[0], o[0]), nil
			},
		},
		{
			Title: "URL", Icon: "//", Desc: "parse URLs and query strings; encode/decode components",
			Fields:  []Field{{Label: "Input", Multiline: true}},
			Options: []Option{{"Mode", []string{"parse", "encode", "decode"}}},
			Run: func(in []string, o []int) (tools.Result, error) {
				return tools.URLTool(in[0], o[0])
			},
		},
		{
			Title: "HTML to JSX", Icon: "<>", Desc: "convert HTML into React JSX",
			Fields: []Field{{Label: "HTML", Multiline: true, Placeholder: `<div class="box" style="margin-top: 4px">hi</div>`}},
			Run: func(in []string, _ []int) (tools.Result, error) {
				return tools.HTMLToJSX(in[0])
			},
		},
		{
			Title: "Minify", Icon: "><", Desc: "minify JSON, JS, CSS, HTML, SVG, XML",
			Fields:  []Field{{Label: "Code", Multiline: true, Placeholder: "paste code or JSON; language is detected"}},
			Options: []Option{{"Language", tools.MinifyLangs}, {"JS names", []string{"shorten", "keep"}}},
			Run: func(in []string, o []int) (tools.Result, error) {
				return tools.Minify(in[0], o[0], o[1] == 1)
			},
		},
		{
			Title: "Compression", Icon: "gz", Desc: "gzip, zlib, deflate from/to Base64 or hex",
			Fields:  []Field{{Label: "Input", Multiline: true, Placeholder: "base64 or hex to decompress, or text to compress"}},
			Options: []Option{{"Mode", []string{"decompress", "compress"}}, {"Format", tools.CompressFormats}, {"Output", []string{"base64", "hex"}}},
			Run: func(in []string, o []int) (tools.Result, error) {
				return tools.Compress(in[0], o[0], o[1], o[2] == 1)
			},
		},
		{
			Title: "Timestamp", Icon: "ts", Desc: "unix time ↔ dates; supports \"now - 1d\"",
			Fields: []Field{{Label: "Time", Placeholder: "now, 1764460800, 2026-11-30 14:00, now - 3h"}},
			Run: func(in []string, _ []int) (tools.Result, error) {
				return tools.Timestamp(in[0], now(), time.Local)
			},
		},
		{
			Title: "Date Difference", Icon: "Δ", Desc: "time between two dates, incl. weekdays",
			Fields: []Field{{Label: "From", Placeholder: "2026-01-01 (empty = now)"}, {Label: "To", Placeholder: "empty = now"}},
			Run: func(in []string, _ []int) (tools.Result, error) {
				return tools.DateDiff(in[0], in[1], now(), time.Local)
			},
		},
		{
			Title: "Date Format", Icon: "%Y", Desc: "translate Go, strftime, Java, Moment, PHP formats",
			Fields:  []Field{{Label: "Format", Placeholder: "2006-01-02 15:04:05"}},
			Options: []Option{{"From", tools.DateDialects}},
			Run: func(in []string, o []int) (tools.Result, error) {
				return tools.DateFormat(in[0], o[0], now())
			},
		},
		{
			Title: "Time Zones", Icon: "◍", Desc: "convert a time across zones (DST aware)",
			Fields: []Field{
				{Label: "Time", Placeholder: "now, 14:00, 2026-12-01 09:30"},
				{Label: "From zone", Placeholder: "local, UTC, PST, Europe/Paris, tokyo, UTC+5:30"},
				{Label: "To zones", Placeholder: tools.DefaultZones},
			},
			Run: func(in []string, _ []int) (tools.Result, error) {
				return tools.TimeZones(in[0], in[1], in[2], now(), time.Local)
			},
		},
	}
	specs2 := []Spec{
		{
			Title: "Text Compare", Icon: "±", Desc: "diff two texts by line, word or character",
			Fields:  []Field{{Label: "Original", Multiline: true}, {Label: "Changed", Multiline: true}},
			Options: []Option{{"By", []string{"line", "word", "char"}}, {"Ignore whitespace", onOff}, {"Ignore case", onOff}},
			Run: func(in []string, o []int) (tools.Result, error) {
				return tools.TextCompare(in[0], in[1], o[0], o[1] == 1, o[2] == 1)
			},
		},
		{
			Title: "JWT Decoder", Icon: "jw", Desc: "decode, check expiry, verify signature",
			Fields: []Field{{Label: "Token", Multiline: true}, {Label: "Secret or public key", Multiline: true, Placeholder: "optional: HMAC secret or PEM public key"}},
			Run: func(in []string, _ []int) (tools.Result, error) {
				return tools.JWTDecode(in[0], in[1], now())
			},
		},
		{
			Title: "JWT Sign", Icon: "✎", Desc: "sign a test token (HS/RS/PS/ES/EdDSA)",
			Fields:  []Field{{Label: "Payload", Multiline: true, Value: `{"sub": "1234", "name": "test"}`}, {Label: "Secret or private key", Multiline: true}},
			Options: []Option{{"Algorithm", tools.JWTAlgs}},
			Run: func(in []string, o []int) (tools.Result, error) {
				return tools.JWTSign(in[0], in[1], o[0])
			},
		},
		{
			Title: "Secret Redactor", Icon: "▒▒", Desc: "mask keys, tokens and PII before pasting into AI; restore after",
			Fields:  []Field{{Label: "Text", Multiline: true}},
			Options: []Option{{"Mode", []string{"redact", "restore"}}},
			Run: func(in []string, o []int) (tools.Result, error) {
				return redactor.Run(in[0], o[0])
			},
		},
		{
			Title: "Token Counter", Icon: "∑", Desc: "GPT token counts; Claude/Gemini estimates",
			Fields:  []Field{{Label: "Text", Multiline: true}},
			Options: []Option{{"Context", []string{"128K", "200K", "1M"}}},
			Run: func(in []string, o []int) (tools.Result, error) {
				return tools.TokenCount(in[0], o[0])
			},
		},
		{
			Title: "AI Text Cleaner", Icon: "✧", Desc: "strip hidden chars, citations, markdown, smart quotes",
			Fields:  []Field{{Label: "Text", Multiline: true}},
			Options: []Option{{"Straight quotes", []string{"on", "off"}}, {"Strip markdown", onOff}, {"Citations", []string{"remove", "keep"}}, {"Dashes", []string{"keep", "hyphen", "comma"}}},
			Run: func(in []string, o []int) (tools.Result, error) {
				return tools.AIClean(in[0], o[0] == 0, o[1] == 1, o[2] == 0, o[3])
			},
		},
		{
			Title: "Unit Converter", Icon: "⇄", Desc: "length, mass, temperature, data, time, speed, area, volume",
			Fields: []Field{{Label: "Value", Placeholder: "10 km, 72 f, 1.5 GiB to MB"}},
			Run: func(in []string, _ []int) (tools.Result, error) {
				return tools.Units(in[0])
			},
		},
		{
			Title: "chmod", Icon: "rw", Desc: "permissions: octal ↔ rwx, symbolic expressions",
			Fields:  []Field{{Label: "Mode", Placeholder: "755, rwxr-x---, u+x,go-w"}},
			Options: []Option{{"Symbolic base", []string{"644", "755", "000"}}},
			Run: func(in []string, o []int) (tools.Result, error) {
				return tools.Chmod(in[0], o[0])
			},
		},
		{
			Title: "Checksum", Icon: "✓", Desc: "CRC-8/16/32/64, Adler-32, Luhn",
			Fields:  []Field{{Label: "Input", Multiline: true}},
			Options: []Option{{"Input as", []string{"text", "hex"}}},
			Run: func(in []string, o []int) (tools.Result, error) {
				return tools.Checksum(in[0], o[0] == 1)
			},
		},
		{
			Title: "Color", Icon: "◐", Desc: "hex, rgb, hsl, hwb, oklch; contrast, shades, harmony",
			Fields: []Field{{Label: "Color", Placeholder: "#7d9cff, rgb(255 0 0), tomato"}},
			Run: func(in []string, _ []int) (tools.Result, error) {
				return tools.ColorTool(in[0])
			},
		},
	}

	var out []Tool
	for _, s := range specs {
		out = append(out, NewForm(s))
	}
	out = append(out, NewStopwatch())
	for _, s := range specs2 {
		out = append(out, NewForm(s))
	}
	return pinFirst(out, pinned)
}

// pinned tools lead the menu, in this order; the rest keep registry order.
var pinned = []string{"Text Compare", "Canadian SIN", "Checksum"}

func pinFirst(ts []Tool, names []string) []Tool {
	out := make([]Tool, 0, len(ts))
	used := map[Tool]bool{}
	for _, n := range names {
		for _, t := range ts {
			if t.Title() == n && !used[t] {
				out = append(out, t)
				used[t] = true
			}
		}
	}
	for _, t := range ts {
		if !used[t] {
			out = append(out, t)
		}
	}
	return out
}
