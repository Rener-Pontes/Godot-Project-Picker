// Package tui
package tui

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"github.com/Rener-Pontes/Godot-Project-Picker/config"
	"github.com/Rener-Pontes/Godot-Project-Picker/godot"
)

type KeyMap struct {
	Up    key.Binding
	Down  key.Binding

	Accept key.Binding
	Quit   key.Binding

	Toggle key.Binding
}

type TuiModel struct {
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

var Keys = KeyMap{
	Up: key.NewBinding(
		key.WithKeys("k", "up"),
		key.WithHelp("↑/k", "move up"),
	),
	Down: key.NewBinding(
		key.WithKeys("j", "down"),
		key.WithHelp("↓/j", "move down"),
	),
	Accept: key.NewBinding(
		key.WithKeys("enter"),
		key.WithHelp("enter", "accept"),
	),
	Quit: key.NewBinding(
		key.WithKeys("q", "ctrl+c"),
		key.WithHelp("q", "quit"),
	),
	Toggle: key.NewBinding(
		key.WithKeys("?"),
		key.WithHelp("?", "Toggle help"),
	),
}

func NewTuiModel(cfg config.Config, execs []godot.Executable) TuiModel {
	return TuiModel{
		Config: cfg,
		Execs:  execs,

		CurrentScreen: screenList,
		CursorPos:     0,
	}
}

func (m TuiModel) Init() tea.Cmd {
	return nil
}

func (m TuiModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, Keys.Quit):
			tea.Println("Exiting...")
			return m, tea.Quit
		case key.Matches(msg, Keys.Down):
			m.CursorPos = min(m.CursorPos+1, len(m.Config.Projects)-1)
		case key.Matches(msg, Keys.Up):
			m.CursorPos = max(m.CursorPos-1, 0)
		}
	}
	return m, nil
}

func (m TuiModel) View() tea.View {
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
