// Package tui
package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/Rener-Pontes/Godot-Project-Picker/config"
	"github.com/Rener-Pontes/Godot-Project-Picker/godot"
)

type Model struct {
	Config config.Config
	Execs  []godot.Executable

	CurrentScreen screen
	CursorPos     int
}

type screen int

const (
	screenList screen = iota

	// Not an actual screen, but more like a "counter"
	// of how many exists
	screenCount
)

func NewModel(cfg config.Config, execs []godot.Executable) Model {
	return Model{
		Config: cfg,
		Execs:  execs,

		CurrentScreen: screenList,
		CursorPos:     0,
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			tea.Println("Exiting...")
			return m, tea.Quit

		case "j", "down":
			m.CursorPos = min(m.CursorPos+1, len(m.Config.Projects)-1)
		case "k", "up":
			m.CursorPos = max(m.CursorPos-1, 0)
		}
	}
	return m, nil
}

func (m Model) View() tea.View {
	var content strings.Builder

	for i, proj := range m.Config.Projects {
		cursor := "  "
		if i == m.CursorPos {
			cursor = "> "
		}

		padding := 30 - len(proj.Name)
		fmt.Fprintf(&content, "%s%s%*s\n", cursor, proj.Name, padding, proj.Version)
	}

	view := tea.NewView(content.String())
	return view
}
