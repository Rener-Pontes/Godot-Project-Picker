package tui

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/Rener-Pontes/Godot-Project-Picker/godot"
)

type KeyMapNew struct {
	NextOpt key.Binding
	PrevOpt key.Binding
	NextVer key.Binding
	PrevVer key.Binding

	Accept key.Binding
	Back   key.Binding
	Toggle key.Binding
}

type NewProjectModel struct {
	Inputs []textinput.Model
	Execs  []godot.Executable

	CurInput   inputOption
	CurVersion int
}

type inputOption int

const (
	optionProjName inputOption = iota
	optionProjPath
	optionVersion
	totalInputOption
)

const textInputCount = 2

var keysNew = KeyMapNew{
	NextOpt: key.NewBinding(
		key.WithKeys("tab", "down"),
		key.WithHelp("tab/↓", "next option"),
	),
	PrevOpt: key.NewBinding(
		key.WithKeys("shift+tab", "up"),
		key.WithHelp("shift+tab/↑", "previous option"),
	),
	NextVer: key.NewBinding(
		key.WithKeys("l", "right"),
		key.WithHelp("l/→", "next version"),
	),
	PrevVer: key.NewBinding(
		key.WithKeys("h", "left"),
		key.WithHelp("h/←", "previous version"),
	),

	Accept: key.NewBinding(
		key.WithKeys("enter"),
		key.WithHelp("enter", "create"),
	),
	Back: key.NewBinding(
		key.WithKeys("esc"),
		key.WithHelp("esc", "back"),
	),
	Toggle: key.NewBinding(
		key.WithKeys("?"),
		key.WithHelp("?", "help"),
	),
}

func NewNewProjectModel(execs []godot.Executable) NewProjectModel {
	inputs := make([]textinput.Model, textInputCount)

	inputs[optionProjName] = textinput.New()
	inputs[optionProjName].Placeholder = "Project Name"
	inputs[optionProjName].Prompt = ":> "
	inputs[optionProjName].Focus()

	inputs[optionProjPath] = textinput.New()
	inputs[optionProjPath].Placeholder = "Project Path"
	inputs[optionProjPath].Prompt = ":> "

	return NewProjectModel{
		Inputs: inputs,
		Execs:  execs,

		CurInput:   0,
		CurVersion: 0,
	}
}

func (n NewProjectModel) Init() tea.Cmd {
	return nil
}

func (n NewProjectModel) Update(msg tea.Msg) (NewProjectModel, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, keysNew.Back):
			return n, func() tea.Msg { return screenList }
		case key.Matches(msg, keysNew.NextOpt):
			n.CurInput = (n.CurInput + 1) % totalInputOption
			cmds = append(cmds, n.updateFocus()...)
		case key.Matches(msg, keysNew.PrevOpt):
			n.CurInput = (n.CurInput - 1 + totalInputOption) % totalInputOption
			cmds = append(cmds, n.updateFocus()...)
		case key.Matches(msg, keysNew.NextVer):
			if n.CurInput == optionVersion && len(n.Execs) > 0 {
				n.CurVersion = (n.CurVersion + 1) % len(n.Execs)
			}
		case key.Matches(msg, keysNew.PrevVer):
			if n.CurInput == optionVersion && len(n.Execs) > 0 {
				n.CurVersion = (n.CurVersion - 1 + len(n.Execs)) % len(n.Execs)
			}
		case key.Matches(msg, keysNew.Accept):
			// TODO: Implement project creation
			return n, func() tea.Msg { return screenList }
		}
	}

	for i := range n.Inputs {
		var cmd tea.Cmd
		n.Inputs[i], cmd = n.Inputs[i].Update(msg)
		cmds = append(cmds, cmd)
	}

	return n, tea.Batch(cmds...)
}

func (n *NewProjectModel) updateFocus() []tea.Cmd {
	cmds := make([]tea.Cmd, textInputCount)
	for i := 0; i < textInputCount; i++ {
		if inputOption(i) == n.CurInput {
			cmds[i] = n.Inputs[i].Focus()
		} else {
			n.Inputs[i].Blur()
		}
	}
	return cmds
}

func (n NewProjectModel) View() tea.View {
	var content strings.Builder

	for i := range textInputCount {
		label := ""
		switch inputOption(i) {
		case optionProjName:
			label = "Project Name"
		case optionProjPath:
			label = "Project Path"
		}

		if n.CurInput == inputOption(i) {
			fmt.Fprintf(&content, "> %s\n  %s\n", label, n.Inputs[i].View())
		} else {
			fmt.Fprintf(&content, "  %s\n  %s\n", label, n.Inputs[i].View())
		}
		content.WriteString("\n")
	}

	// Version selection
	label := "Godot Version"
	versionStr := "No versions found"
	if len(n.Execs) > 0 {
		versionStr = fmt.Sprintf("< %s >", n.Execs[n.CurVersion].Version)
	}

	if n.CurInput == optionVersion {
		fmt.Fprintf(&content, "> %s\n  %s\n", label, versionStr)
	} else {
		fmt.Fprintf(&content, "  %s\n  %s\n", label, versionStr)
	}

	return tea.NewView(content.String())
}
