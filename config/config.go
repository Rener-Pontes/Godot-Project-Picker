// Package config
package config

import (
	"os"
	"path/filepath"
)

type (
	Config struct {
		Setting  Setting   `toml:"setting"`
		Projects []Project `toml:"projects"`
	}

	Setting struct {
		GodotExecutableDir string `toml:"godot_executable_dir"`
		DefaultProjectDir  string `toml:"default_project_dir"`
	}

	Project struct {
		Name    string `toml:"name"`
		Path    string `toml:"path"`
		Version string `toml:"version"`
	}
)

// userConfigDir is a variable that only exists to facilitate testing.
// By default, it returns the user configuration dir, but when
// testing is important to change for a temporary dir
var userConfigDir func() (string, error) = os.UserConfigDir

func ConfigFile() (string, error) {
	configDir, err := userConfigDir()
	if err != nil {
		return "", err
	}

	configFile := addFilePath(configDir)
	return configFile, nil
}

func addFilePath(configDir string) string {
	return filepath.Join(configDir, "godot-project-picker", "config.toml")
}
