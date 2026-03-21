package main

import (
	"log"
	"os"
	"path/filepath"

	"github.com/Rener-Pontes/Godot-Project-Picker/config"
	"github.com/Rener-Pontes/Godot-Project-Picker/godot"
	"github.com/Rener-Pontes/Godot-Project-Picker/tui"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	cfg, firstTime, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	if firstTime {
		// TODO: Implement the logic from first time loading.
		// For now, I'll use some temp values
		cfg.Setting = config.Setting{
			GodotExecutableDir: os.ExpandEnv("$HOME/Extra/Godot"),
		}
		projDirs := os.ExpandEnv("$HOME/Projects/Godot")
		cfg.Projects = []config.Project{
			{Name: "Legends of Godette", Version: "4.6", Path: filepath.Join(projDirs, "4.6/legends-of-godette")},
			{Name: "Skycrawl", Version: "4.3", Path: filepath.Join(projDirs, "4.3/Skycrawl")},
			{Name: "Procedural Dungeon", Version: "4.6", Path: filepath.Join(projDirs, "4.6/procedural-dungeon")},
			{Name: "Topdown Shooter", Version: "4.1", Path: filepath.Join(projDirs, "4.1/Topdown-Shooter")},
			{Name: "Action RPG", Version: "4.4", Path: filepath.Join(projDirs, "4.4/Action-RPG")},
		}

		config.Save(cfg)
	}

	execs, err := godot.SearchForExec(cfg.Setting.GodotExecutableDir)
	if err != nil {
		log.Fatal(err)
	}

	model := tui.NewModel(cfg, execs)
	program := tea.NewProgram(model)
	if _, err := program.Run(); err != nil {
		log.Fatal(err)
	}
}
