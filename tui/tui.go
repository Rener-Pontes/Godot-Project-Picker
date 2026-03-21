// Package tui
package tui

import (
	"fmt"
	"strings"

	"github.com/Rener-Pontes/Godot-Project-Picker/config"
	"github.com/Rener-Pontes/Godot-Project-Picker/godot"
	tea "github.com/charmbracelet/bubbletea"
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
		case "down", "j":
			m.CursorPos = min(m.CursorPos+1, len(m.Config.Projects)-1)
		case "up", "k":
			m.CursorPos = max(m.CursorPos-1, 0)

		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}

	return m, nil

}

func (m Model) View() string {
	var content strings.Builder
	
	for i, proj := range m.Config.Projects {
		cursor := "  "
		if i == m.CursorPos {
			cursor = "> "
		}

		fmt.Fprintf(&content, "%s%s\t%s\n", cursor, proj.Name, proj.Version)
	}

	return content.String()
}
