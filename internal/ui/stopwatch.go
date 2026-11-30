package ui

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
)

type swTick struct{ id int }

// Stopwatch measures from the wall clock, so it keeps counting while you use
// other tools.
type Stopwatch struct {
	running bool
	start   time.Time
	acc     time.Duration
	laps    []time.Duration
	tickID  int
	note    string
	w, h    int
}

func NewStopwatch() *Stopwatch { return &Stopwatch{} }

func (s *Stopwatch) Title() string { return "Stopwatch" }
func (s *Stopwatch) Desc() string  { return "laps and splits; keeps running in the background" }
func (s *Stopwatch) Icon() string  { return "◷" }

func (s *Stopwatch) SetSize(w, h int) { s.w, s.h = w, h }

func (s *Stopwatch) elapsed() time.Duration {
	if s.running {
		return s.acc + time.Since(s.start)
	}
	return s.acc
}

func (s *Stopwatch) tick() tea.Cmd {
	id := s.tickID
	return tea.Tick(50*time.Millisecond, func(time.Time) tea.Msg { return swTick{id} })
}

func (s *Stopwatch) Focus() tea.Cmd {
	s.tickID++ // drop any tick loop from a previous visit
	if s.running {
		return s.tick()
	}
	return nil
}

func (s *Stopwatch) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case swTick:
		if msg.id == s.tickID && s.running {
			return s.tick()
		}
	case tea.KeyPressMsg:
		s.note = ""
		switch msg.String() {
		case "space", " ", "enter":
			if s.running {
				s.acc += time.Since(s.start)
				s.running = false
				return nil
			}
			s.running, s.start = true, time.Now()
			s.tickID++
			return s.tick()
		case "l":
			if e := s.elapsed(); e > 0 {
				s.laps = append(s.laps, e)
			}
		case "r":
			s.running, s.acc, s.laps = false, 0, nil
		case "ctrl+y":
			s.note = "copied laps as CSV"
			return tea.SetClipboard(s.csv())
		}
	}
	return nil
}

func fmtDur(d time.Duration) string {
	h := int(d.Hours())
	m := int(d.Minutes()) % 60
	sec := int(d.Seconds()) % 60
	cs := int(d.Milliseconds()/10) % 100
	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d.%02d", h, m, sec, cs)
	}
	return fmt.Sprintf("%02d:%02d.%02d", m, sec, cs)
}

func (s *Stopwatch) csv() string {
	var b strings.Builder
	b.WriteString("lap,split,total\n")
	prev := time.Duration(0)
	for i, l := range s.laps {
		fmt.Fprintf(&b, "%d,%s,%s\n", i+1, fmtDur(l-prev), fmtDur(l))
		prev = l
	}
	return b.String()
}

func (s *Stopwatch) View() string {
	var b strings.Builder
	b.WriteString(gradient(s.Icon()+"  Stopwatch", true) + "\n")
	b.WriteString(dimStyle.Render(s.Desc()) + "\n\n")

	digits := big(fmtDur(s.elapsed()))
	if s.running {
		b.WriteString(gradientLines(digits))
	} else {
		b.WriteString(dimStyle.Render(strings.Join(digits, "\n")))
	}
	state := gradient("● running", true)
	if !s.running {
		state = dimStyle.Render("❚❚ paused")
		if s.elapsed() == 0 {
			state = dimStyle.Render("press space to start")
		}
	}
	b.WriteString("\n\n" + state + "\n\n")

	rows := max(1, s.h-14)
	prev := time.Duration(0)
	lines := make([]string, len(s.laps))
	for i, l := range s.laps {
		lines[i] = fmt.Sprintf("%s   %s   %s", chipValue.Render(fmt.Sprintf("lap %-3d", i+1)), textStyle.Render(fmtDur(l-prev)), dimStyle.Render(fmtDur(l)))
		prev = l
	}
	var body []string
	for i := len(lines) - 1; i >= 0 && len(body) < rows; i-- {
		body = append(body, lines[i])
	}
	for len(body) < rows {
		body = append(body, "")
	}
	if len(lines) == 0 {
		body[0] = faintStyle.Render("no laps yet — press l")
	}
	b.WriteString(box("Laps", fmt.Sprintf("%d", len(s.laps)), strings.Join(body, "\n"), s.w, false) + "\n\n")

	if s.note != "" {
		b.WriteString(gradient("✓ "+s.note, true))
	} else {
		b.WriteString(keys("space", "start/stop", "l", "lap", "r", "reset", "^y", "copy CSV", "esc", "back"))
	}
	return b.String()
}
