// Package config
package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

type (
	Config struct {
		Setting  Setting   `toml:"setting"`
		Projects []Project `toml:"projects"`
	}

	Setting struct {
		GodotExecutableDir string `toml:"godot_executable_dir"`
		DefaultProjectDir  string `toml:"default_project_dir,omitempty"`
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
		return "", fmt.Errorf("couldn't find user's config directory: %w", err)
	}

	configFile := addFilePath(configDir)
	return configFile, nil
}

func addFilePath(configDir string) string {
	return filepath.Join(configDir, "godot-project-picker", "config.toml")
}

func Save(cfg Config) error {
	cfgPath, err := ConfigFile()
	if err != nil {
		return err
	}
	// for some reason, I can't use the value returned by
	// userConfigDir here.
	cfgDir := filepath.Dir(cfgPath)
	if _, err = os.ReadDir(cfgDir); os.IsNotExist(err) {
		os.MkdirAll(cfgDir, 0755)
	}

	data, err := toml.Marshal(cfg)
	if err != nil {
		return err
	}

	return os.WriteFile(cfgPath, data, 0644)
}

func Load() (cfg Config, firstTime bool, err error) {
	cfgPath, err := ConfigFile()
	if err != nil {
		return cfg, false, err
	}

	data, err := os.ReadFile(cfgPath)
	if os.IsNotExist(err) {
	// If config doesn't exist most likely is beacause wasn't generated
		return cfg, true, nil
	}
	if err != nil {
		return cfg, false, err
	}

	if err = toml.Unmarshal(data, &cfg); err != nil {
		return cfg, false, err
	}

	return cfg, false, err
}
