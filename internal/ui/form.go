package ui

import (
	"regexp"
	"strings"

	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/PierreLessard/orion/internal/tools"
)

// Field is one input of a form tool.
type Field struct {
	Label       string
	Multiline   bool
	Placeholder string
	Value       string
}

// Option is a cycling choice shown as a chip row above the inputs.
type Option struct {
	Label  string
	Values []string
}

// Spec describes a form tool: inputs + options in, text out, recomputed live.
type Spec struct {
	Title, Desc string
	Icon        string
	Fields      []Field
	Options     []Option
	Run         func(in []string, opt []int) (tools.Result, error)
}

type input struct {
	area  *textarea.Model
	line  *textinput.Model
	field Field
}

func (i input) value() string {
	if i.area != nil {
		return i.area.Value()
	}
	return i.line.Value()
}

// Form is the generic Tool used by every tool except the stopwatch.
type Form struct {
	spec   Spec
	inputs []input
	opts   []int
	out    viewport.Model
	result tools.Result
	err    error
	note   string
	focus  int // screen order, top to bottom: options, then inputs, then output
	w, h   int

	// Output cursor: with the output focused, ↑↓ pick a line, ←→ a cell in it (cells are split by
	// two or more spaces, so side-by-side columns are separate), enter copies that cell.
	lines   []string // f.result.Out split into lines, styled
	selLine int
	selCell int
}

func NewForm(s Spec) *Form {
	f := &Form{spec: s, opts: make([]int, len(s.Options))}
	for _, fl := range s.Fields {
		in := input{field: fl}
		if fl.Multiline {
			ta := textarea.New()
			ta.Prompt = ""
			ta.ShowLineNumbers = false
			ta.Placeholder = fl.Placeholder
			ta.CharLimit = 0
			ta.MaxHeight = 0
			st := ta.Styles()
			for _, s := range []*textarea.StyleState{&st.Focused, &st.Blurred} {
				s.CursorLine = lipgloss.NewStyle()
				s.Text = textStyle
				s.Placeholder = faintStyle
				s.EndOfBuffer = faintStyle
			}
			st.Cursor.Color = hot
			ta.SetStyles(st)
			ta.SetValue(fl.Value)
			in.area = &ta
		} else {
			ti := textinput.New()
			ti.Prompt = ""
			st := ti.Styles()
			for _, s := range []*textinput.StyleState{&st.Focused, &st.Blurred} {
				s.Text = textStyle
				s.Placeholder = faintStyle
			}
			st.Cursor.Color = hot
			ti.SetStyles(st)
			ti.Placeholder = fl.Placeholder
			ti.SetValue(fl.Value)
			in.line = &ti
		}
		f.inputs = append(f.inputs, in)
	}
	f.out = viewport.New()
	f.out.SoftWrap = true
	if len(f.inputs) > 0 {
		f.focus = len(f.opts) // open on the first input, ready to type or paste
	}
	f.recompute()
	return f
}

func (f *Form) Title() string { return f.spec.Title }
func (f *Form) Desc() string  { return f.spec.Desc }
func (f *Form) Icon() string  { return f.spec.Icon }

func (f *Form) Focus() tea.Cmd { return f.setFocus(f.focus) }

func (f *Form) stops() int { return len(f.inputs) + len(f.opts) + 1 }

func (f *Form) setFocus(i int) tea.Cmd {
	f.focus = (i + f.stops()) % f.stops()
	f.renderOut()
	var cmd tea.Cmd
	for k, in := range f.inputs {
		if k == f.inputFocus() {
			if in.area != nil {
				cmd = in.area.Focus()
			} else {
				cmd = in.line.Focus()
			}
		} else if in.area != nil {
			in.area.Blur()
		} else {
			in.line.Blur()
		}
	}
	return cmd
}

func (f *Form) optFocus() int {
	if f.focus < len(f.opts) {
		return f.focus
	}
	return -1
}

func (f *Form) inputFocus() int {
	k := f.focus - len(f.opts)
	if k >= 0 && k < len(f.inputs) {
		return k
	}
	return -1
}

func (f *Form) outFocused() bool { return f.focus == f.stops()-1 }

func (f *Form) Update(msg tea.Msg) tea.Cmd {
	if k, ok := msg.(tea.KeyPressMsg); ok {
		f.note = ""
		switch k.String() {
		case "tab":
			return f.setFocus(f.focus + 1)
		case "shift+tab":
			return f.setFocus(f.focus - 1)
		case "ctrl+y":
			f.note = "copied"
			return tea.SetClipboard(ansi.Strip(f.copyText()))
		case "ctrl+r":
			f.recompute()
			return nil
		case "ctrl+l":
			f.clear()
			return nil
		case "pgup", "pgdown":
			var cmd tea.Cmd
			f.out, cmd = f.out.Update(msg)
			return cmd
		}
		if o := f.optFocus(); o >= 0 {
			n := len(f.spec.Options[o].Values)
			switch k.String() {
			case "left", "h":
				f.opts[o] = (f.opts[o] - 1 + n) % n
			case "right", "l", "space", " ", "enter":
				f.opts[o] = (f.opts[o] + 1) % n
			}
			f.recompute()
			return nil
		}
		if f.outFocused() && f.err == nil && len(f.lines) > 0 {
			switch k.String() {
			case "up", "k":
				f.moveLine(-1)
				return nil
			case "down", "j":
				f.moveLine(1)
				return nil
			case "left", "h":
				f.selCell = max(0, f.selCell-1)
				f.renderOut()
				return nil
			case "right", "l":
				f.selCell = min(len(cells(f.plain(f.selLine)))-1, f.selCell+1)
				f.renderOut()
				return nil
			case "enter":
				if c := f.selected(); c != "" {
					f.note = "copied " + ansi.Truncate(c, 40, "…")
					return tea.SetClipboard(c)
				}
				return nil
			}
		}
		if f.outFocused() {
			var cmd tea.Cmd
			f.out, cmd = f.out.Update(msg)
			return cmd
		}
	}
	if _, ok := msg.(tea.KeyPressMsg); !ok {
		if _, paste := msg.(tea.PasteMsg); !paste {
			// Non-input messages (cursor blink etc.) go to every input.
			var cmds []tea.Cmd
			for _, in := range f.inputs {
				cmds = append(cmds, in.update(msg))
			}
			return tea.Batch(cmds...)
		}
	}
	if k := f.inputFocus(); k >= 0 {
		before := f.inputs[k].value()
		cmd := f.inputs[k].update(msg)
		if f.inputs[k].value() != before {
			f.recompute()
		}
		return cmd
	}
	return nil
}

func (in input) update(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	if in.area != nil {
		*in.area, cmd = in.area.Update(msg)
	} else {
		*in.line, cmd = in.line.Update(msg)
	}
	return cmd
}

// clear empties the focused input, or every input when focus is on an option or the output.
func (f *Form) clear() {
	targets := f.inputs
	if k := f.inputFocus(); k >= 0 {
		targets = f.inputs[k : k+1]
	}
	for _, in := range targets {
		if in.area != nil {
			in.area.Reset()
		} else {
			in.line.SetValue("")
		}
	}
	f.note = "cleared"
	if len(targets) > 1 {
		f.note = "cleared all inputs"
	}
	f.recompute()
}

func (f *Form) copyText() string {
	if f.err != nil {
		return f.err.Error()
	}
	if f.result.Copy != "" {
		return f.result.Copy
	}
	return f.result.Out
}

var cellSep = regexp.MustCompile(`\S+(?: \S+)*`)

// cells returns the [start, end) byte ranges of the cells in a plain line.
func cells(line string) [][]int { return cellSep.FindAllStringIndex(line, -1) }

func (f *Form) plain(i int) string { return ansi.Strip(f.lines[i]) }

// moveLine moves the cursor to the next line in direction d that has something to copy.
func (f *Form) moveLine(d int) {
	for i := f.selLine + d; i >= 0 && i < len(f.lines); i += d {
		if n := len(cells(f.plain(i))); n > 0 {
			f.selLine, f.selCell = i, min(f.selCell, n-1)
			break
		}
	}
	f.renderOut()
}

func (f *Form) selected() string {
	if f.selLine >= len(f.lines) {
		return ""
	}
	line := f.plain(f.selLine)
	cs := cells(line)
	if f.selCell >= len(cs) {
		return ""
	}
	return line[cs[f.selCell][0]:cs[f.selCell][1]]
}

// renderOut shows the output, with the selected cell highlighted while the output has focus.
func (f *Form) renderOut() {
	if f.err != nil {
		f.out.SetContent(errStyle.Render(f.err.Error()))
		return
	}
	if !f.outFocused() || f.selLine >= len(f.lines) {
		f.out.SetContent(f.result.Out)
		return
	}
	lines := append([]string(nil), f.lines...)
	line := f.plain(f.selLine)
	if cs := cells(line); f.selCell < len(cs) {
		a, b := cs[f.selCell][0], cs[f.selCell][1]
		lines[f.selLine] = textStyle.Render(line[:a]) + pickStyle.Render(line[a:b]) + textStyle.Render(line[b:])
	}
	f.out.SetContentLines(lines)
	f.out.EnsureVisible(f.selLine, 0, 0)
}

func (f *Form) recompute() {
	vals := make([]string, len(f.inputs))
	for i, in := range f.inputs {
		vals[i] = in.value()
	}
	f.result, f.err = f.spec.Run(vals, f.opts)
	f.lines = strings.Split(f.result.Out, "\n")
	// Start on the first unstyled line with a cell (skips styled headings), else the first with one.
	f.selLine, f.selCell = len(f.lines), 0
	for i := len(f.lines) - 1; i >= 0; i-- {
		if len(cells(f.plain(i))) > 0 && (f.lines[i] == f.plain(i) || f.selLine == len(f.lines)) {
			f.selLine = i
		}
	}
	f.renderOut()
}

func (f *Form) SetSize(w, h int) {
	f.w, f.h = w, h
	fixed := 3 // title, desc, blank
	if len(f.opts) > 0 {
		fixed += 2
	}
	fixed += 2 // blank + footer
	multi := 1 // output
	for _, in := range f.inputs {
		fixed += 2 // borders
		if in.area == nil {
			fixed++
		} else {
			multi++
		}
	}
	fixed += 2 // output borders
	rest := max(multi*2, h-fixed)
	// Output gets a little more room than each input.
	each := rest * 2 / (2*multi + 1)
	each = max(2, each)
	outH := max(2, rest-each*(multi-1))
	inner := max(10, w-4)
	for _, in := range f.inputs {
		if in.area != nil {
			in.area.SetWidth(inner)
			in.area.SetHeight(each)
		} else {
			in.line.SetWidth(inner - 1)
		}
	}
	f.out.SetWidth(inner)
	f.out.SetHeight(outH)
}

func (f *Form) View() string {
	var b strings.Builder
	b.WriteString(gradient(f.spec.Icon+"  "+f.spec.Title, true) + "\n")
	b.WriteString(dimStyle.Render(f.spec.Desc) + "\n\n")

	if len(f.opts) > 0 {
		var chips []string
		for i, o := range f.spec.Options {
			val := o.Values[f.opts[i]]
			if i == f.optFocus() {
				chips = append(chips, chipOn.Render(o.Label+" ‹ "+val+" ›"))
			} else {
				chips = append(chips, " "+chipLabel.Render(o.Label)+" "+chipValue.Render(val)+" ")
			}
		}
		b.WriteString(strings.Join(chips, "  ") + "\n\n")
	}

	for i, in := range f.inputs {
		var body string
		if in.area != nil {
			body = in.area.View()
		} else {
			body = in.line.View()
		}
		b.WriteString(box(in.field.Label, "", body, f.w, i == f.inputFocus()) + "\n")
	}

	info := ""
	if f.err == nil {
		info = f.result.Info
	}
	b.WriteString(box("Output", info, f.out.View(), f.w, f.outFocused()) + "\n\n")

	if f.note != "" {
		b.WriteString(gradient("✓ "+f.note, true))
	} else if f.outFocused() && f.err == nil {
		b.WriteString(keys("↑↓←→", "pick", "enter", "copy it", "^y", "copy all", "^l", "clear all", "tab", "next", "esc", "back"))
	} else if len(f.opts) > 0 {
		b.WriteString(keys("tab", "next", "←→", "option", "^y", "copy", "^l", "clear", "esc", "back"))
	} else {
		b.WriteString(keys("tab", "next", "^y", "copy", "^l", "clear", "esc", "back"))
	}
	return b.String()
}
