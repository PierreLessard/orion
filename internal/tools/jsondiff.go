package tools

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
)

// PatchOp is one RFC 6902 operation.
type PatchOp struct {
	Op    string
	Path  string
	Value any
	Old   any
}

func pointer(path []string) string {
	if len(path) == 0 {
		return ""
	}
	var b strings.Builder
	for _, p := range path {
		b.WriteByte('/')
		b.WriteString(strings.NewReplacer("~", "~0", "/", "~1").Replace(p))
	}
	return b.String()
}

func equalJSON(a, b any) bool {
	return EncodeJSON(normalize(a), "") == EncodeJSON(normalize(b), "")
}

// normalize sorts keys (on a copy) and canonicalises numbers so 1.0 == 1.
func normalize(v any) any {
	switch t := v.(type) {
	case *Object:
		o := &Object{M: map[string]any{}}
		o.Keys = append(o.Keys, t.Keys...)
		sort.Strings(o.Keys)
		for _, k := range o.Keys {
			o.M[k] = normalize(t.M[k])
		}
		return o
	case []any:
		out := make([]any, len(t))
		for i, e := range t {
			out[i] = normalize(e)
		}
		return out
	case json.Number:
		if f, err := t.Float64(); err == nil {
			return json.Number(strconv.FormatFloat(f, 'g', -1, 64))
		}
	}
	return v
}

// DiffJSON returns the operations that turn a into b. If arrayKey is set,
// arrays whose items are all objects with that key are matched by it.
func DiffJSON(a, b any, arrayKey string) []PatchOp {
	var ops []PatchOp
	diffValue(a, b, nil, arrayKey, &ops)
	return ops
}

func diffValue(a, b any, path []string, key string, ops *[]PatchOp) {
	switch at := a.(type) {
	case *Object:
		bt, ok := b.(*Object)
		if !ok {
			break
		}
		for _, k := range at.Keys {
			if _, ok := bt.M[k]; !ok {
				*ops = append(*ops, PatchOp{Op: "remove", Path: pointer(append(path, k)), Old: at.M[k]})
			}
		}
		for _, k := range bt.Keys {
			av, ok := at.M[k]
			p := append(append([]string{}, path...), k)
			if !ok {
				*ops = append(*ops, PatchOp{Op: "add", Path: pointer(p), Value: bt.M[k]})
				continue
			}
			diffValue(av, bt.M[k], p, key, ops)
		}
		return
	case []any:
		bt, ok := b.([]any)
		if !ok {
			break
		}
		if key != "" && keyed(at, key) && keyed(bt, key) {
			diffKeyed(at, bt, path, key, ops)
			return
		}
		n := min(len(at), len(bt))
		for i := 0; i < n; i++ {
			diffValue(at[i], bt[i], append(append([]string{}, path...), strconv.Itoa(i)), key, ops)
		}
		for i := len(at) - 1; i >= n; i-- {
			*ops = append(*ops, PatchOp{Op: "remove", Path: pointer(append(path, strconv.Itoa(i))), Old: at[i]})
		}
		for i := n; i < len(bt); i++ {
			*ops = append(*ops, PatchOp{Op: "add", Path: pointer(append(path, "-")), Value: bt[i]})
		}
		return
	}
	if !equalJSON(a, b) {
		*ops = append(*ops, PatchOp{Op: "replace", Path: pointer(path), Value: b, Old: a})
	}
}

func keyed(arr []any, key string) bool {
	if len(arr) == 0 {
		return true
	}
	for _, e := range arr {
		o, ok := e.(*Object)
		if !ok {
			return false
		}
		if _, ok := o.M[key]; !ok {
			return false
		}
	}
	return true
}

func diffKeyed(a, b []any, path []string, key string, ops *[]PatchOp) {
	id := func(v any) string { return EncodeJSON(normalize(v.(*Object).M[key]), "") }
	bIdx := map[string]int{}
	for i, e := range b {
		bIdx[id(e)] = i
	}
	aIdx := map[string]int{}
	var removed []int
	for i, e := range a {
		aIdx[id(e)] = i
		if j, ok := bIdx[id(e)]; ok {
			diffValue(e, b[j], append(append([]string{}, path...), strconv.Itoa(i)), key, ops)
		} else {
			removed = append(removed, i)
		}
	}
	for k := len(removed) - 1; k >= 0; k-- {
		i := removed[k]
		*ops = append(*ops, PatchOp{Op: "remove", Path: pointer(append(path, strconv.Itoa(i))), Old: a[i]})
	}
	for _, e := range b {
		if _, ok := aIdx[id(e)]; !ok {
			*ops = append(*ops, PatchOp{Op: "add", Path: pointer(append(path, "-")), Value: e})
		}
	}
}

// PatchJSON renders ops as an RFC 6902 JSON Patch document.
func PatchJSON(ops []PatchOp) string {
	arr := []any{}
	for _, op := range ops {
		o := &Object{M: map[string]any{"op": op.Op, "path": op.Path}, Keys: []string{"op", "path"}}
		if op.Op != "remove" {
			o.Keys = append(o.Keys, "value")
			o.M["value"] = op.Value
		}
		arr = append(arr, o)
	}
	return EncodeJSON(arr, "  ")
}

var (
	addStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#A6E3A1"))
	delStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#F38BA8"))
	chgStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#FFB347"))
)

func short(v any) string {
	s := EncodeJSON(v, "")
	if len(s) > 120 {
		s = s[:117] + "..."
	}
	return s
}

// JSONDiff implements the JSON diff tool. mode 0 = change list, 1 = JSON Patch.
func JSONDiff(a, b, key string, mode int) (Result, error) {
	if strings.TrimSpace(a) == "" || strings.TrimSpace(b) == "" {
		return Result{Info: "paste a document on each side"}, nil
	}
	av, err := ParseJSONOrYAML(a)
	if err != nil {
		return Result{}, fmt.Errorf("left: %w", err)
	}
	bv, err := ParseJSONOrYAML(b)
	if err != nil {
		return Result{}, fmt.Errorf("right: %w", err)
	}
	ops := DiffJSON(av, bv, strings.TrimSpace(key))
	info := fmt.Sprintf("%d changes", len(ops))
	if len(ops) == 0 {
		return Result{Out: "documents are equal", Info: "equal"}, nil
	}
	if mode == 1 {
		return Result{Out: PatchJSON(ops), Info: info}, nil
	}
	var lines, plain []string
	for _, op := range ops {
		p := op.Path
		if p == "" {
			p = "/"
		}
		switch op.Op {
		case "add":
			lines = append(lines, addStyle.Render("+ "+p+"  "+short(op.Value)))
			plain = append(plain, "+ "+p+"  "+short(op.Value))
		case "remove":
			lines = append(lines, delStyle.Render("- "+p+"  "+short(op.Old)))
			plain = append(plain, "- "+p+"  "+short(op.Old))
		default:
			s := "~ " + p + "  " + short(op.Old) + " → " + short(op.Value)
			lines = append(lines, chgStyle.Render(s))
			plain = append(plain, s)
		}
	}
	return Result{Out: strings.Join(lines, "\n"), Info: info, Copy: strings.Join(plain, "\n")}, nil
}

// ParseJSONOrYAML accepts JSON, falling back to YAML.
func ParseJSONOrYAML(s string) (any, error) {
	v, jerr := ParseJSON(s)
	if jerr == nil {
		return v, nil
	}
	t := strings.TrimSpace(s)
	if strings.HasPrefix(t, "{") || strings.HasPrefix(t, "[") {
		return nil, jerr
	}
	y, err := yamlToJSON(s)
	if err != nil {
		return nil, jerr
	}
	return y, nil
}
