package tools

import (
	"bytes"
	"compress/flate"
	"compress/gzip"
	"compress/zlib"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io"
	"strings"
	"unicode/utf8"
)

// CompressFormats in option order. Index 0 (auto) only applies to decompress.
var CompressFormats = []string{"auto", "gzip", "zlib", "deflate"}

func decodeBinary(s string) ([]byte, string, error) {
	s = strings.Join(strings.Fields(s), "")
	if len(s)%2 == 0 && isHex(s) {
		b, err := hex.DecodeString(s)
		return b, "hex", err
	}
	t := strings.TrimRight(s, "=")
	enc := base64.RawStdEncoding
	if strings.ContainsAny(t, "-_") {
		enc = base64.RawURLEncoding
	}
	b, err := enc.DecodeString(t)
	if err != nil {
		return nil, "", fmt.Errorf("input is neither hex nor base64")
	}
	return b, "base64", nil
}

func isHex(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		if !strings.ContainsRune("0123456789abcdefABCDEF", c) {
			return false
		}
	}
	return true
}

func detectFormat(b []byte) int {
	if len(b) >= 2 && b[0] == 0x1f && b[1] == 0x8b {
		return 1
	}
	if len(b) >= 2 && b[0]&0x0f == 8 && (uint16(b[0])<<8|uint16(b[1]))%31 == 0 {
		return 2
	}
	return 3
}

// Compress: mode 0 decompress, 1 compress. outHex selects hex output for compress.
func Compress(in string, mode, format int, outHex bool) (Result, error) {
	if strings.TrimSpace(in) == "" {
		return R(""), nil
	}
	if mode == 1 {
		if format == 0 {
			format = 1
		}
		var buf bytes.Buffer
		var w io.WriteCloser
		switch format {
		case 1:
			w = gzip.NewWriter(&buf)
		case 2:
			w = zlib.NewWriter(&buf)
		default:
			w, _ = flate.NewWriter(&buf, flate.DefaultCompression)
		}
		_, _ = w.Write([]byte(in))
		_ = w.Close()
		out := base64.StdEncoding.EncodeToString(buf.Bytes())
		if outHex {
			out = hex.EncodeToString(buf.Bytes())
		}
		info := fmt.Sprintf("%s · %d → %d bytes (%.0f%%)", CompressFormats[format], len(in), buf.Len(), 100*float64(buf.Len())/float64(len(in)))
		return Result{Out: out, Info: info}, nil
	}
	raw, enc, err := decodeBinary(in)
	if err != nil {
		return Result{}, err
	}
	f := format
	if f == 0 {
		f = detectFormat(raw)
	}
	var r io.Reader
	switch f {
	case 1:
		r, err = gzip.NewReader(bytes.NewReader(raw))
	case 2:
		r, err = zlib.NewReader(bytes.NewReader(raw))
	default:
		r = flate.NewReader(bytes.NewReader(raw))
	}
	if err != nil {
		return Result{}, fmt.Errorf("%s: %v", CompressFormats[f], err)
	}
	out, err := io.ReadAll(io.LimitReader(r, 64<<20))
	if err != nil && len(out) == 0 {
		return Result{}, fmt.Errorf("%s: %v", CompressFormats[f], err)
	}
	info := fmt.Sprintf("%s from %s · %d → %d bytes", CompressFormats[f], enc, len(raw), len(out))
	if utf8.Valid(out) {
		return Result{Out: string(out), Info: info}, nil
	}
	return Result{Out: HexDump(out), Info: info + " · binary", Copy: hex.EncodeToString(out)}, nil
}
