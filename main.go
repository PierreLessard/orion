package main

import (
	"fmt"
	"os"
	_ "time/tzdata"

	tea "charm.land/bubbletea/v2"

	"github.com/PierreLessard/orion/internal/ui"
)

func main() {
	if _, err := tea.NewProgram(ui.New()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
