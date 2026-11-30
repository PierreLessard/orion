package tools

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"

	"github.com/tidwall/gjson"
	"go.yaml.in/yaml/v3"
)

// Object is a JSON object that remembers key order.
type Object struct {
	Keys []string
	M    map[string]any
}

// ParseJSON parses JSON keeping object key order. Numbers stay json.Number.
func ParseJSON(s string) (any, error) {
	var probe any
	if err := json.Unmarshal([]byte(s), &probe); err != nil {
		var se *json.SyntaxError
		if errors.As(err, &se) {
			return nil, position(s, se.Offset-1, err)
		}
		if strings.TrimSpace(s) == "" || errors.Is(err, io.ErrUnexpectedEOF) {
			return nil, position(s, int64(len(s)), errors.New("unexpected end of input"))
		}
	}
	dec := json.NewDecoder(strings.NewReader(s))
	dec.UseNumber()
	v, err := parseValue(dec)
	if err != nil {
		return nil, locate(s, dec, err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, locate(s, dec, errors.New("unexpected data after the top-level value"))
	}
	return v, nil
}

func locate(s string, dec *json.Decoder, err error) error {
	off := dec.InputOffset()
	var se *json.SyntaxError
	if errors.As(err, &se) {
		off = se.Offset
	}
	if err == io.EOF || errors.Is(err, io.ErrUnexpectedEOF) {
		err = errors.New("unexpected end of input")
		off = int64(len(s))
	}
	return position(s, off, err)
}

func position(s string, off int64, err error) error {
	line, col := 1, 1
	for i, r := range s {
		if int64(i) >= off {
			break
		}
		if r == '\n' {
			line, col = line+1, 1
		} else {
			col++
		}
	}
	return fmt.Errorf("line %d, col %d: %v", line, col, err)
}

func parseValue(dec *json.Decoder) (any, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch t := tok.(type) {
	case json.Delim:
		switch t {
		case '{':
			o := &Object{M: map[string]any{}}
			for dec.More() {
				kt, err := dec.Token()
				if err != nil {
					return nil, err
				}
				k := kt.(string)
				v, err := parseValue(dec)
				if err != nil {
					return nil, err
				}
				if _, dup := o.M[k]; !dup {
					o.Keys = append(o.Keys, k)
				}
				o.M[k] = v
			}
			_, err := dec.Token()
			return o, err
		case '[':
			arr := []any{}
			for dec.More() {
				v, err := parseValue(dec)
				if err != nil {
					return nil, err
				}
				arr = append(arr, v)
			}
			_, err := dec.Token()
			return arr, err
		}
		return nil, fmt.Errorf("unexpected %v", t)
	default:
		return t, nil
	}
}

// SortKeys recursively sorts object keys.
func SortKeys(v any) {
	switch t := v.(type) {
	case *Object:
		sort.Strings(t.Keys)
		for _, k := range t.Keys {
			SortKeys(t.M[k])
		}
	case []any:
		for _, e := range t {
			SortKeys(e)
		}
	}
}

// EncodeJSON writes v; indent "" means minified.
func EncodeJSON(v any, indent string) string {
	var b strings.Builder
	encode(&b, v, indent, 0)
	return b.String()
}

func encode(b *strings.Builder, v any, indent string, depth int) {
	nl := func(d int) {
		if indent != "" {
			b.WriteByte('\n')
			b.WriteString(strings.Repeat(indent, d))
		}
	}
	switch t := v.(type) {
	case *Object:
		if len(t.Keys) == 0 {
			b.WriteString("{}")
			return
		}
		b.WriteByte('{')
		for i, k := range t.Keys {
			if i > 0 {
				b.WriteByte(',')
			}
			nl(depth + 1)
			b.WriteString(quote(k))
			b.WriteByte(':')
			if indent != "" {
				b.WriteByte(' ')
			}
			encode(b, t.M[k], indent, depth+1)
		}
		nl(depth)
		b.WriteByte('}')
	case []any:
		if len(t) == 0 {
			b.WriteString("[]")
			return
		}
		b.WriteByte('[')
		for i, e := range t {
			if i > 0 {
				b.WriteByte(',')
			}
			nl(depth + 1)
			encode(b, e, indent, depth+1)
		}
		nl(depth)
		b.WriteByte(']')
	case string:
		b.WriteString(quote(t))
	case json.Number:
		b.WriteString(t.String())
	case bool:
		b.WriteString(strconv.FormatBool(t))
	case nil:
		b.WriteString("null")
	default:
		fmt.Fprint(b, t)
	}
}

func quote(s string) string {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(s)
	return strings.TrimSuffix(buf.String(), "\n")
}

// ToYAML converts parsed JSON to YAML keeping key order.
func ToYAML(v any) (string, error) {
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(yamlNode(v)); err != nil {
		return "", err
	}
	return buf.String(), nil
}

func yamlNode(v any) *yaml.Node {
	switch t := v.(type) {
	case *Object:
		n := &yaml.Node{Kind: yaml.MappingNode}
		for _, k := range t.Keys {
			n.Content = append(n.Content, &yaml.Node{Kind: yaml.ScalarNode, Value: k}, yamlNode(t.M[k]))
		}
		return n
	case []any:
		n := &yaml.Node{Kind: yaml.SequenceNode}
		for _, e := range t {
			n.Content = append(n.Content, yamlNode(e))
		}
		return n
	case string:
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: t}
	case json.Number:
		tag := "!!int"
		if strings.ContainsAny(t.String(), ".eE") {
			tag = "!!float"
		}
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: tag, Value: t.String()}
	case bool:
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!bool", Value: strconv.FormatBool(t)}
	default:
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!null", Value: "null"}
	}
}

// ToXML converts parsed JSON to XML. Arrays repeat the parent element name.
func ToXML(v any, indent string) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	if o, ok := v.(*Object); ok && len(o.Keys) == 1 {
		xmlElem(&b, o.Keys[0], o.M[o.Keys[0]], indent, 0)
	} else {
		xmlElem(&b, "root", v, indent, 0)
	}
	return strings.TrimRight(b.String(), "\n")
}

func xmlName(k string) string {
	var b strings.Builder
	for i, r := range k {
		ok := r == '_' || r == '-' || r == '.' || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r > 127
		if !ok || (i == 0 && (r == '-' || r == '.' || (r >= '0' && r <= '9'))) {
			if i == 0 && ok {
				b.WriteByte('_')
				b.WriteRune(r)
				continue
			}
			b.WriteByte('_')
			continue
		}
		b.WriteRune(r)
	}
	if b.Len() == 0 {
		return "_"
	}
	return b.String()
}

func xmlEscape(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return r.Replace(s)
}

func xmlElem(b *strings.Builder, name string, v any, indent string, d int) {
	pad := strings.Repeat(indent, d)
	name = xmlName(name)
	nl := "\n"
	if indent == "" {
		pad, nl = "", ""
	}
	switch t := v.(type) {
	case []any:
		for _, e := range t {
			xmlElem(b, name, e, indent, d)
		}
		if len(t) == 0 {
			fmt.Fprintf(b, "%s<%s/>%s", pad, name, nl)
		}
	case *Object:
		if len(t.Keys) == 0 {
			fmt.Fprintf(b, "%s<%s/>%s", pad, name, nl)
			return
		}
		fmt.Fprintf(b, "%s<%s>%s", pad, name, nl)
		for _, k := range t.Keys {
			xmlElem(b, k, t.M[k], indent, d+1)
		}
		fmt.Fprintf(b, "%s</%s>%s", pad, name, nl)
	case nil:
		fmt.Fprintf(b, "%s<%s/>%s", pad, name, nl)
	default:
		var s string
		switch x := t.(type) {
		case string:
			s = x
		default:
			s = fmt.Sprint(x)
		}
		fmt.Fprintf(b, "%s<%s>%s</%s>%s", pad, name, xmlEscape(s), name, nl)
	}
}

// JSONView implements the JSON viewer tool.
// format: 0 pretty, 1 minify, 2 yaml, 3 xml. indent: 0 two spaces, 1 four, 2 tab.
func JSONView(src, query string, format int, sortKeys bool, indentOpt int) (Result, error) {
	if strings.TrimSpace(src) == "" {
		return R(""), nil
	}
	if !gjson.Valid(src) {
		if _, err := ParseJSON(src); err != nil {
			return Result{}, err
		}
	}
	if q := strings.TrimSpace(query); q != "" {
		res := gjson.Get(src, q)
		if !res.Exists() {
			return Result{Info: "query matched nothing"}, nil
		}
		src = res.Raw
	}
	v, err := ParseJSON(src)
	if err != nil {
		return Result{}, err
	}
	if sortKeys {
		SortKeys(v)
	}
	indent := []string{"  ", "    ", "\t"}[indentOpt]
	info := describe(v)
	switch format {
	case 1:
		out := EncodeJSON(v, "")
		return Result{Out: out, Info: fmt.Sprintf("%s · %d bytes", info, len(out))}, nil
	case 2:
		out, err := ToYAML(v)
		return Result{Out: out, Info: info}, err
	case 3:
		return Result{Out: ToXML(v, indent), Info: info}, nil
	}
	return Result{Out: EncodeJSON(v, indent), Info: info}, nil
}

func describe(v any) string {
	switch t := v.(type) {
	case *Object:
		return fmt.Sprintf("object · %d keys", len(t.Keys))
	case []any:
		return fmt.Sprintf("array · %d items", len(t))
	case string:
		return "string"
	case json.Number:
		return "number"
	case bool:
		return "boolean"
	}
	return "null"
}
