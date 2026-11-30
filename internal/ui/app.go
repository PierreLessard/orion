package ui

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

type App struct {
	tools   []Tool
	filter  textinput.Model
	matches []int
	cursor  int
	active  Tool
	w, h    int
}

func New() *App {
	ti := textinput.New()
	ti.Prompt = "› "
	st := ti.Styles()
	st.Focused.Prompt = lipgloss.NewStyle().Foreground(hot).Bold(true)
	st.Focused.Text = textStyle
	st.Focused.Placeholder = faintStyle
	st.Cursor.Color = hot
	ti.SetStyles(st)
	ti.Placeholder = "type to filter…"
	ti.Focus()
	a := &App{tools: registry(), filter: ti}
	a.refilter()
	return a
}

func (a *App) Init() tea.Cmd { return textinput.Blink }

func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.w, a.h = msg.Width, msg.Height
		a.filter.SetWidth(min(msg.Width-4, 64) - 8)
		for _, t := range a.tools {
			t.SetSize(msg.Width-4, msg.Height-1)
		}
		return a, nil
	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			return a, tea.Quit
		}
		if a.active != nil {
			if msg.String() == "esc" {
				a.active = nil
				return a, a.filter.Focus()
			}
			return a, a.active.Update(msg)
		}
		return a, a.menuKey(msg)
	}
	if a.active != nil {
		return a, a.active.Update(msg)
	}
	var cmd tea.Cmd
	a.filter, cmd = a.filter.Update(msg)
	a.refilter()
	return a, cmd
}

func (a *App) menuKey(msg tea.KeyPressMsg) tea.Cmd {
	switch msg.String() {
	case "esc":
		if a.filter.Value() == "" {
			return tea.Quit
		}
		a.filter.SetValue("")
		a.refilter()
		return nil
	case "up", "ctrl+p", "ctrl+k":
		if a.cursor > 0 {
			a.cursor--
		}
		return nil
	case "down", "ctrl+n", "ctrl+j", "tab":
		if a.cursor < len(a.matches)-1 {
			a.cursor++
		}
		return nil
	case "enter":
		if len(a.matches) == 0 {
			return nil
		}
		a.active = a.tools[a.matches[a.cursor]]
		a.filter.Blur()
		return a.active.Focus()
	}
	var cmd tea.Cmd
	a.filter, cmd = a.filter.Update(msg)
	a.refilter()
	return cmd
}

func (a *App) refilter() {
	a.matches = fuzzyFilter(a.filter.Value(), a.tools)
	if a.cursor >= len(a.matches) {
		a.cursor = max(0, len(a.matches)-1)
	}
}

func (a *App) View() tea.View {
	var content string
	if a.active != nil {
		content = lipgloss.NewStyle().Padding(1, 2, 0, 2).Render(a.active.View())
	} else {
		content = a.menuView()
	}
	v := tea.NewView(content)
	v.AltScreen = true
	v.WindowTitle = "orion"
	return v
}

func (a *App) menuView() string {
	w := max(20, a.w-4)
	var b strings.Builder
	sparkles := lipgloss.NewStyle().Foreground(warm[0]).Render("  ✦") + "\n" +
		lipgloss.NewStyle().Foreground(hot).Render("    ✧")
	b.WriteString(lipgloss.JoinHorizontal(lipgloss.Top, gradientLines(logo), sparkles) + "\n")
	b.WriteString(dimStyle.Render(fmt.Sprintf("%d tools · offline · no clutter", len(a.tools))) + "\n\n")

	b.WriteString(box("search", "", a.filter.View(), min(w, 64), true) + "\n\n")

	nameW := 0
	for _, t := range a.tools {
		nameW = max(nameW, lipgloss.Width(t.Title()))
	}
	colors := palette(len(a.tools))
	avail := max(1, a.h-12)
	start := 0
	if a.cursor >= avail {
		start = a.cursor - avail + 1
	}
	rows := 0
	for i := start; i < len(a.matches) && i < start+avail; i++ {
		idx := a.matches[i]
		t := a.tools[idx]
		c := lipgloss.NewStyle().Foreground(colors[idx])
		icon := c.Render(fmt.Sprintf("%-2s", t.Icon()))
		name := fmt.Sprintf("%-*s", nameW, t.Title())
		var line string
		if i == a.cursor {
			line = c.Render("▌ ") + icon + "  " + c.Bold(true).Render(name) + "   " + textStyle.Render(t.Desc())
		} else {
			line = "  " + icon + "  " + textStyle.Render(name) + "   " + dimStyle.Render(t.Desc())
		}
		b.WriteString(ansi.Truncate(line, w, "…") + "\n")
		rows++
	}
	if len(a.matches) == 0 {
		b.WriteString(dimStyle.Render("  nothing matches — esc to clear") + "\n")
		rows++
	}
	more := ""
	if hidden := len(a.matches) - (start + rows); hidden > 0 {
		more = dimStyle.Render(fmt.Sprintf("  ↓ %d more", hidden))
	}
	b.WriteString(strings.Repeat("\n", max(0, avail-rows)))
	b.WriteString(more + "\n")
	b.WriteString(keys("↑↓", "move", "enter", "open", "esc", "clear/quit"))
	return lipgloss.NewStyle().Padding(1, 2, 0, 2).Render(b.String())
}

// fuzzyFilter ranks tools: name prefix > name substring > desc substring > subsequence.
func fuzzyFilter(q string, tools []Tool) []int {
	q = strings.ToLower(strings.TrimSpace(q))
	type hit struct{ i, score int }
	var hits []hit
	for i, t := range tools {
		name, desc := strings.ToLower(t.Title()), strings.ToLower(t.Desc())
		s := 0
		switch {
		case q == "":
			s = 1
		case strings.HasPrefix(name, q):
			s = 4
		case strings.Contains(name, q):
			s = 3
		case strings.Contains(desc, q):
			s = 2
		case subsequence(q, name):
			s = 1
		}
		if s > 0 {
			hits = append(hits, hit{i, s})
		}
	}
	// Stable insertion sort by score, keeps registry order within a score.
	for i := 1; i < len(hits); i++ {
		for j := i; j > 0 && hits[j].score > hits[j-1].score; j-- {
			hits[j], hits[j-1] = hits[j-1], hits[j]
		}
	}
	out := make([]int, len(hits))
	for i, h := range hits {
		out[i] = h.i
	}
	return out
}

func subsequence(q, s string) bool {
	r := []rune(s)
	j := 0
	for _, c := range q {
		for j < len(r) && r[j] != c {
			j++
		}
		if j == len(r) {
			return false
		}
		j++
	}
	return true
}
