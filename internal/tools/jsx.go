package tools

import (
	"fmt"
	"io"
	"regexp"
	"strings"

	"golang.org/x/net/html"
)

var jsxAttrs = map[string]string{
	"class": "className", "for": "htmlFor", "tabindex": "tabIndex", "readonly": "readOnly",
	"maxlength": "maxLength", "minlength": "minLength", "colspan": "colSpan", "rowspan": "rowSpan",
	"cellpadding": "cellPadding", "cellspacing": "cellSpacing", "contenteditable": "contentEditable",
	"crossorigin": "crossOrigin", "autocomplete": "autoComplete", "autofocus": "autoFocus",
	"autoplay": "autoPlay", "enctype": "encType", "srcset": "srcSet", "novalidate": "noValidate",
	"frameborder": "frameBorder", "allowfullscreen": "allowFullScreen", "datetime": "dateTime",
	"usemap": "useMap", "accesskey": "accessKey", "spellcheck": "spellCheck", "accept-charset": "acceptCharset",
	"http-equiv": "httpEquiv", "formaction": "formAction", "inputmode": "inputMode", "itemprop": "itemProp",
	"marginheight": "marginHeight", "marginwidth": "marginWidth", "referrerpolicy": "referrerPolicy",
	"playsinline": "playsInline", "srcdoc": "srcDoc", "srclang": "srcLang", "charset": "charSet",
	"viewbox": "viewBox", "preserveaspectratio": "preserveAspectRatio", "xlink:href": "xlinkHref",
	"xml:space": "xmlSpace", "xmlns:xlink": "xmlnsXlink", "gradientunits": "gradientUnits",
	"gradienttransform": "gradientTransform", "patternunits": "patternUnits", "stddeviation": "stdDeviation",
	"spreadmethod": "spreadMethod", "markerwidth": "markerWidth", "markerheight": "markerHeight",
	"refx": "refX", "refy": "refY", "pathlength": "pathLength", "clippathunits": "clipPathUnits",
	"maskunits": "maskUnits", "textlength": "textLength", "lengthadjust": "lengthAdjust",
	"defaultvalue": "defaultValue", "defaultchecked": "defaultChecked",
}

var svgTags = map[string]string{
	"lineargradient": "linearGradient", "radialgradient": "radialGradient", "clippath": "clipPath",
	"foreignobject": "foreignObject", "textpath": "textPath", "fegaussianblur": "feGaussianBlur",
	"feoffset": "feOffset", "feblend": "feBlend", "fecolormatrix": "feColorMatrix", "femerge": "feMerge",
	"femergenode": "feMergeNode", "feflood": "feFlood", "fecomposite": "feComposite", "animatetransform": "animateTransform",
}

var events = strings.Fields("Click DoubleClick DblClick MouseDown MouseUp MouseOver MouseOut MouseMove MouseEnter MouseLeave KeyDown KeyUp KeyPress Change Input Submit Focus Blur Load Error Scroll Wheel Drag DragStart DragEnd DragOver DragEnter DragLeave Drop TouchStart TouchEnd TouchMove ContextMenu Copy Cut Paste Reset Select Play Pause Ended AnimationEnd TransitionEnd PointerDown PointerUp PointerMove")

var voidTags = map[string]bool{"area": true, "base": true, "br": true, "col": true, "embed": true, "hr": true, "img": true, "input": true, "link": true, "meta": true, "source": true, "track": true, "wbr": true}

var boolAttrs = map[string]bool{"disabled": true, "checked": true, "selected": true, "hidden": true, "required": true, "multiple": true, "readOnly": true, "autoFocus": true, "autoPlay": true, "controls": true, "loop": true, "muted": true, "noValidate": true, "open": true, "defer": true, "async": true, "allowFullScreen": true, "playsInline": true, "reversed": true}

func jsxAttrName(n string) string {
	if v, ok := jsxAttrs[n]; ok {
		return v
	}
	if strings.HasPrefix(n, "data-") || strings.HasPrefix(n, "aria-") {
		return n
	}
	if strings.HasPrefix(n, "on") && len(n) > 2 {
		for _, e := range events {
			if strings.EqualFold(n[2:], e) {
				if e == "DblClick" {
					e = "DoubleClick"
				}
				return "on" + e
			}
		}
	}
	if strings.Contains(n, "-") || strings.Contains(n, ":") {
		parts := strings.FieldsFunc(n, func(r rune) bool { return r == '-' || r == ':' })
		for i := 1; i < len(parts); i++ {
			parts[i] = capitalize(parts[i])
		}
		return strings.Join(parts, "")
	}
	return n
}

var cssVarRe = regexp.MustCompile(`^--`)

func styleObject(css string) string {
	var parts []string
	for _, decl := range strings.Split(css, ";") {
		k, v, ok := strings.Cut(decl, ":")
		if !ok {
			continue
		}
		k, v = strings.TrimSpace(k), strings.TrimSpace(v)
		if k == "" {
			continue
		}
		if cssVarRe.MatchString(k) {
			k = "'" + k + "'"
		} else {
			if strings.HasPrefix(k, "-ms-") {
				k = k[1:]
			}
			ps := strings.Split(strings.ToLower(k), "-")
			for i := 1; i < len(ps); i++ {
				ps[i] = capitalize(ps[i])
			}
			k = strings.Join(ps, "")
		}
		val := "'" + strings.ReplaceAll(v, "'", `\'`) + "'"
		if isPlainNumber(v) {
			val = v
		}
		parts = append(parts, k+": "+val)
	}
	return "{{ " + strings.Join(parts, ", ") + " }}"
}

func isPlainNumber(s string) bool {
	if s == "" || s == "0" {
		return s == "0"
	}
	for i, r := range s {
		if !(r >= '0' && r <= '9' || r == '.' || (i == 0 && r == '-')) {
			return false
		}
	}
	return true
}

func jsxText(s string) string {
	return strings.NewReplacer("{", "{'{'}", "}", "{'}'}").Replace(s)
}

// HTMLToJSX converts an HTML fragment to JSX.
func HTMLToJSX(src string) (Result, error) {
	if strings.TrimSpace(src) == "" {
		return R(""), nil
	}
	z := html.NewTokenizer(strings.NewReader(src))
	var b strings.Builder
	depth, roots := 0, 0
	for {
		tt := z.Next()
		switch tt {
		case html.ErrorToken:
			if z.Err() != io.EOF {
				return Result{}, z.Err()
			}
			out := strings.TrimSpace(b.String())
			if roots > 1 {
				out = "<>\n" + indentLines(out, "  ") + "\n</>"
			}
			return Result{Out: out}, nil
		case html.TextToken:
			t := string(z.Raw())
			if depth == 0 && strings.TrimSpace(t) != "" {
				roots++
			}
			b.WriteString(jsxText(html.UnescapeString(t)))
		case html.CommentToken:
			fmt.Fprintf(&b, "{/*%s*/}", string(z.Text()))
		case html.DoctypeToken:
		case html.StartTagToken, html.SelfClosingTagToken:
			tok := z.Token()
			name := tok.Data
			if v, ok := svgTags[name]; ok {
				name = v
			}
			if depth == 0 {
				roots++
			}
			b.WriteString("<" + name)
			for _, a := range tok.Attr {
				key := a.Key
				if a.Namespace != "" {
					key = a.Namespace + ":" + key
				}
				n := jsxAttrName(key)
				switch {
				case n == "style":
					b.WriteString(" style=" + styleObject(a.Val))
				case a.Val == "" && boolAttrs[n]:
					b.WriteString(" " + n)
				default:
					b.WriteString(" " + n + "=" + jsxAttrValue(a.Val))
				}
			}
			if tt == html.SelfClosingTagToken || voidTags[name] {
				b.WriteString(" />")
			} else {
				b.WriteString(">")
				depth++
			}
		case html.EndTagToken:
			tok := z.Token()
			if voidTags[tok.Data] {
				continue
			}
			name := tok.Data
			if v, ok := svgTags[name]; ok {
				name = v
			}
			depth = max(0, depth-1)
			b.WriteString("</" + name + ">")
		}
	}
}

func jsxAttrValue(v string) string {
	if !strings.Contains(v, `"`) {
		return `"` + v + `"`
	}
	return "{" + quote(v) + "}"
}

func indentLines(s, pad string) string {
	ls := strings.Split(s, "\n")
	for i := range ls {
		if ls[i] != "" {
			ls[i] = pad + ls[i]
		}
	}
	return strings.Join(ls, "\n")
}
