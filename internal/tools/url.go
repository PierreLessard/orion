package tools

import (
	"fmt"
	"net/url"
	"strings"
)

// EncodeURIComponent matches JavaScript's encodeURIComponent.
func EncodeURIComponent(s string) string {
	var b strings.Builder
	for _, c := range []byte(s) {
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || strings.IndexByte("-_.!~*'()", c) >= 0 {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}

// URLTool: mode 0 parse, 1 encode, 2 decode.
func URLTool(in string, mode int) (Result, error) {
	if in == "" {
		return R(""), nil
	}
	switch mode {
	case 1:
		return R(EncodeURIComponent(in)), nil
	case 2:
		out, err := url.QueryUnescape(in)
		if err != nil {
			out, err = url.PathUnescape(in)
		}
		if err != nil {
			return Result{}, err
		}
		return R(out), nil
	}
	u, err := url.Parse(strings.TrimSpace(in))
	if err != nil {
		return Result{}, err
	}
	var b strings.Builder
	row := func(k, v string) {
		if v != "" {
			b.WriteString(dimLabel(k, 9) + v + "\n")
		}
	}
	row("scheme", u.Scheme)
	if u.User != nil {
		row("user", u.User.Username())
		if p, ok := u.User.Password(); ok {
			row("password", p)
		}
	}
	row("host", u.Hostname())
	row("port", u.Port())
	row("path", u.Path)
	row("fragment", u.Fragment)
	if u.Opaque != "" {
		row("opaque", u.Opaque)
	}
	q := u.Query()
	if len(q) > 0 {
		b.WriteString("\n" + dimLine("query") + "\n")
		// keep original order
		seen := map[string]bool{}
		w := 0
		for _, kv := range strings.Split(u.RawQuery, "&") {
			k, _, _ := strings.Cut(kv, "=")
			k, _ = url.QueryUnescape(k)
			w = max(w, len([]rune(k)))
		}
		for _, kv := range strings.Split(u.RawQuery, "&") {
			k, _, _ := strings.Cut(kv, "=")
			k, _ = url.QueryUnescape(k)
			if seen[k] || k == "" {
				continue
			}
			seen[k] = true
			for _, v := range q[k] {
				b.WriteString(dimLabel(k, w) + v + "\n")
			}
		}
	}
	return R(strings.TrimRight(b.String(), "\n")), nil
}
