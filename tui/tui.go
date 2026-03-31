// Package tui
package tui

import (
	"fmt"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/Rener-Pontes/Godot-Project-Picker/config"
	"github.com/Rener-Pontes/Godot-Project-Picker/godot"
)

type KeyMap struct {
	Up   key.Binding
	Down key.Binding

	Accept key.Binding
	Quit   key.Binding

	Toggle key.Binding

	New key.Binding
	Add key.Binding
}

type TuiModel struct {
	Config config.Config
	Execs  []godot.Executable
	Table  table.Model

	CurrentScreen screen
	CursorPos     int

	NewScreen NewProjectModel
}

type screen int

const (
	screenList screen = iota
	screenNew

	// Not an actual screen, but more like a "counter"
	// of how many screens exists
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
		key.WithKeys("enter", "space"),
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
	New: key.NewBinding(
		key.WithKeys("n"),
		key.WithHelp("N", "Create a new project"),
	),
}

var tableStyle = lipgloss.NewStyle().
	BorderStyle(lipgloss.RoundedBorder())

func NewTuiModel(cfg config.Config, execs []godot.Executable) TuiModel {
	columns := []table.Column{
		{Title: "", Width: 3},
		{Title: "Project", Width: 25},
		{Title: "Version", Width: 20},
	}
	var rows []table.Row
	for i, proj := range cfg.Projects {
		rows = append(rows, []string{fmt.Sprint(i + 1), proj.Name, proj.Version})
	}

	tbl := table.New(
		table.WithColumns(columns),
		table.WithRows(rows),
		table.WithFocused(true),
		table.WithHeight(10),
		table.WithWidth(50),
	)

	style := table.DefaultStyles()
	style.Header = style.Header.
		Align(lipgloss.Center).
		Bold(true).
		BorderStyle(lipgloss.RoundedBorder()).
		BorderBottom(true)

	tbl.SetStyles(style)

	return TuiModel{
		Config: cfg,
		Execs:  execs,

		Table:         tbl,
		CurrentScreen: screenList,
		CursorPos:     0,
	}
}

func (m TuiModel) Init() tea.Cmd {
	return nil
}

func (m TuiModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case screen:
		m.CurrentScreen = msg
		return m, nil
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, Keys.Quit):
			if m.CurrentScreen == screenList || msg.String() == "ctrl+c" {
				tea.Println("Exiting...")
				return m, tea.Quit
			}
		case key.Matches(msg, Keys.New):
			if m.CurrentScreen == screenList {
				m.CurrentScreen = screenNew
				m.NewScreen = NewNewProjectModel(m.Execs)
				return m, nil
			}
		}
	}

	var cmd tea.Cmd
	if m.CurrentScreen == screenNew {
		m.NewScreen, cmd = m.NewScreen.Update(msg)
		return m, cmd
	}

	m.Table, cmd = m.Table.Update(msg)
	return m, cmd
}

func (m TuiModel) View() tea.View {
	if m.CurrentScreen == screenNew {
		return m.NewScreen.View()
	}
	view := tea.NewView(tableStyle.Render(
		m.Table.View(),
	))
	return view
}
