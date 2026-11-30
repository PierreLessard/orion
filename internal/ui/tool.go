package ui

import tea "charm.land/bubbletea/v2"

// Tool is one screen in the app. Implementations are pointers and keep their
// state between visits.
type Tool interface {
	Title() string
	Icon() string
	Desc() string
	// Focus is called every time the tool is opened.
	Focus() tea.Cmd
	Update(tea.Msg) tea.Cmd
	View() string
	SetSize(w, h int)
}
