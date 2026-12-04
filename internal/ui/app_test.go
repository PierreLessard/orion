package ui

import (
	"os"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func typeText(a *App, s string) {
	for _, r := range s {
		a.Update(tea.KeyPressMsg{Code: r, Text: string(r)})
	}
}

func press(a *App, code rune) { a.Update(tea.KeyPressMsg{Code: code}) }

func backTab(a *App) { a.Update(tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift}) }

func screen(a *App) string { return ansi.Strip(a.View().Content) }

func dump(t *testing.T, name, s string) {
	if os.Getenv("DUMP") != "" {
		t.Logf("── %s ──\n%s", name, s)
	}
}

func TestFlow(t *testing.T) {
	a := New()
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	s := screen(a)
	dump(t, "menu", s)
	if !strings.Contains(s, "JSON Viewer") || !strings.Contains(s, "Canadian SIN") {
		t.Fatal("menu missing tools")
	}

	typeText(a, "jdiff")
	if s := screen(a); !strings.Contains(s, "JSON Diff") || !strings.Contains(s, "▌") {
		t.Fatalf("fuzzy filter:\n%s", s)
	}
	press(a, tea.KeyEscape)
	typeText(a, "json")
	press(a, tea.KeyEnter)
	a.Update(tea.PasteMsg{Content: `{"b":1,"a":[1,2,{"c":"x"}]}`})
	s = screen(a)
	dump(t, "json", s)
	if !strings.Contains(s, `"c": "x"`) || !strings.Contains(s, "object · 2 keys") {
		t.Fatalf("json output:\n%s", s)
	}
	backTab(a) // up from the first input to the last option, Indent
	backTab(a)
	backTab(a)             // Output option
	press(a, tea.KeyRight) // → minify
	s = screen(a)
	dump(t, "json minify", s)
	if !strings.Contains(s, `{"b":1,"a":[1,2,{"c":"x"}]}`) || !strings.Contains(s, "Output ‹ minify ›") {
		t.Fatalf("minify:\n%s", s)
	}
	for _, line := range strings.Split(s, "\n") {
		if w := ansi.StringWidth(line); w > 100 {
			t.Fatalf("line wider than terminal (%d): %q", w, line)
		}
	}
	if n := strings.Count(s, "\n") + 1; n > 30 {
		t.Fatalf("view taller than terminal: %d lines", n)
	}

	press(a, tea.KeyEscape)
	press(a, tea.KeyEscape) // clear filter
	typeText(a, "stopw")
	press(a, tea.KeyEnter)
	press(a, tea.KeySpace)
	s = screen(a)
	dump(t, "stopwatch", s)
	if !strings.Contains(s, "● running") {
		t.Fatalf("stopwatch:\n%s", s)
	}

	// every tool renders without exceeding the terminal
	for _, tool := range a.tools {
		tool.SetSize(98, 29)
		v := ansi.Strip(tool.View())
		if n := strings.Count(v, "\n") + 1; n > 29 {
			t.Errorf("%s: %d lines > 29", tool.Title(), n)
		}
	}
	samples := map[string]string{"Color": "tomato", "Time Zones": "2026-12-01 09:00", "chmod": "rwsr-x---", "Date Format": "2006-01-02T15:04:05.000Z07:00", "Text Compare": "one\ntwo\nthree"}
	for _, tool := range a.tools {
		if in, ok := samples[tool.Title()]; ok {
			tool.Focus()
			tool.Update(tea.PasteMsg{Content: in})
			dump(t, tool.Title(), ansi.Strip(tool.View()))
		}
	}
}

func TestPinnedOrder(t *testing.T) {
	ts := registry()
	want := []string{"Text Compare", "Canadian SIN", "Checksum", "JSON Viewer", "Regex Tester"}
	for i, w := range want {
		if ts[i].Title() != w {
			t.Fatalf("position %d: got %s want %s", i, ts[i].Title(), w)
		}
	}
	if len(ts) != 26 {
		t.Fatalf("lost tools: %d", len(ts))
	}
}

func TestOutputPick(t *testing.T) {
	a := New()
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	typeText(a, "sin")
	press(a, tea.KeyEnter)
	press(a, tea.KeyTab) // Count → Output
	s := screen(a)
	dump(t, "sin output focused", s)
	if !strings.Contains(s, "enter copy it") {
		t.Fatalf("output keys not shown:\n%s", s)
	}
	f := a.active.(*Form)
	if f.selLine != 1 || f.selCell != 0 || f.selected()[0] == '9' {
		t.Fatalf("cursor should start on the first regular SIN, got line %d cell %d %q", f.selLine, f.selCell, f.selected())
	}
	press(a, tea.KeyDown)
	press(a, tea.KeyRight)
	want := f.selected()
	if f.selLine != 2 || want[0] != '9' || len(want) != 11 {
		t.Fatalf("after down, right: line %d %q", f.selLine, want)
	}
	press(a, tea.KeyEnter)
	if s := screen(a); !strings.Contains(s, "copied "+want) {
		t.Fatalf("enter should copy %q:\n%s", want, s)
	}
	press(a, tea.KeyUp)
	press(a, tea.KeyUp) // onto the heading: still a cell, but never past it
	press(a, tea.KeyUp)
	if f.selLine != 0 {
		t.Fatalf("up should stop at the first line, got %d", f.selLine)
	}
}

// Tab walks the screen top to bottom: the option chips, then the inputs, then the output, and wraps.
func TestTabOrder(t *testing.T) {
	a := New()
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	typeText(a, "json viewer")
	press(a, tea.KeyEnter)
	f := a.active.(*Form)
	at := func() string {
		if o := f.optFocus(); o >= 0 {
			return f.spec.Options[o].Label
		}
		if k := f.inputFocus(); k >= 0 {
			return f.spec.Fields[k].Label
		}
		return "out"
	}
	var got []string
	for range 7 {
		got = append(got, at())
		press(a, tea.KeyTab)
	}
	want := "JSON Query out Output Sort keys Indent JSON"
	if strings.Join(got, " ") != want {
		t.Fatalf("tab order: %v, want %s", got, want)
	}
	backTab(a)
	if at() != "JSON" {
		t.Fatalf("shift+tab should go back to JSON, at %s", at())
	}
	backTab(a)
	if at() != "Indent" {
		t.Fatalf("shift+tab from the first input should reach the last option, at %s", at())
	}
}

// ctrl+l clears the focused input; from the output it clears every input.
func TestClear(t *testing.T) {
	a := New()
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	typeText(a, "text compare")
	press(a, tea.KeyEnter)
	f := a.active.(*Form)
	f.Update(tea.PasteMsg{Content: strings.Repeat("big line\n", 500)})
	press(a, tea.KeyTab)
	f.Update(tea.PasteMsg{Content: "other"})
	backTab(a)
	a.Update(tea.KeyPressMsg{Code: 'l', Mod: tea.ModCtrl})
	if f.inputs[0].value() != "" || f.inputs[1].value() != "other" {
		t.Fatalf("ctrl+l should clear only the focused input: %q %q", f.inputs[0].value()[:min(20, len(f.inputs[0].value()))], f.inputs[1].value())
	}
	if s := screen(a); !strings.Contains(s, "cleared") {
		t.Fatalf("no cleared note:\n%s", s)
	}
	press(a, tea.KeyTab)
	press(a, tea.KeyTab) // output
	a.Update(tea.KeyPressMsg{Code: 'l', Mod: tea.ModCtrl})
	if f.inputs[1].value() != "" {
		t.Fatalf("ctrl+l from the output should clear every input, got %q", f.inputs[1].value())
	}
}
