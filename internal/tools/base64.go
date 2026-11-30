package tools

import (
	"encoding/base32"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"
	"unicode/utf8"
)

// Base64 encodings, in option order.
var BaseEncodings = []string{"base64", "base64url", "base32", "base32hex"}

// BaseCodec encodes or decodes text. Decoding ignores whitespace, missing
// padding and a data: URI prefix.
func BaseCodec(in string, enc int, decode bool) (Result, error) {
	if in == "" {
		return R(""), nil
	}
	if !decode {
		b := []byte(in)
		var out string
		switch enc {
		case 0:
			out = base64.StdEncoding.EncodeToString(b)
		case 1:
			out = base64.RawURLEncoding.EncodeToString(b)
		case 2:
			out = base32.StdEncoding.EncodeToString(b)
		case 3:
			out = base32.HexEncoding.EncodeToString(b)
		}
		return Result{Out: out, Info: fmt.Sprintf("%d → %d bytes", len(b), len(out))}, nil
	}
	s := strings.Join(strings.Fields(in), "")
	if strings.HasPrefix(s, "data:") {
		if i := strings.Index(s, ","); i >= 0 {
			s = s[i+1:]
		}
	}
	var (
		b   []byte
		err error
	)
	switch enc {
	case 0, 1:
		s = strings.TrimRight(s, "=")
		if strings.ContainsAny(s, "-_") {
			b, err = base64.RawURLEncoding.DecodeString(s)
		} else {
			b, err = base64.RawStdEncoding.DecodeString(s)
		}
	case 2, 3:
		s = strings.ToUpper(strings.TrimRight(s, "="))
		e := base32.StdEncoding
		if enc == 3 {
			e = base32.HexEncoding
		}
		b, err = e.WithPadding(base32.NoPadding).DecodeString(s)
	}
	if err != nil {
		return Result{}, fmt.Errorf("not valid %s: %v", BaseEncodings[enc], err)
	}
	if utf8.Valid(b) {
		return Result{Out: string(b), Info: fmt.Sprintf("%d bytes · utf-8", len(b))}, nil
	}
	return Result{Out: HexDump(b), Info: fmt.Sprintf("%d bytes · binary", len(b)), Copy: hex.EncodeToString(b)}, nil
}

// HexDump renders up to 4 KiB of bytes as a classic hex dump.
func HexDump(b []byte) string {
	const limit = 4096
	trunc := len(b) > limit
	if trunc {
		b = b[:limit]
	}
	out := strings.TrimRight(hex.Dump(b), "\n")
	if trunc {
		out += "\n…"
	}
	return out
}
