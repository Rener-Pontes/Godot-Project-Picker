// This is not a test package, because I need to "see"
// the configDir private var
package config

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/BurntSushi/toml"
)

func TestConfigFile(t *testing.T) {
	uConfigDir, err := os.UserConfigDir()
	tempDir := t.TempDir()
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name          string // description of this test case
		configDirFunc func() (string, error)
		want          string
		wantErr       bool
	}{
		{
			name:          "Default behavior",
			configDirFunc: os.UserConfigDir,
			want:          filepath.Join(uConfigDir, "godot-project-picker", "config.toml"),
			wantErr:       false,
		},
		{
			name:          "Temp dir",
			configDirFunc: func() (string, error) { return tempDir, nil },
			want:          addFilePath(tempDir),
			wantErr:       false,
		},
		{
			name:          "Empty path",
			configDirFunc: func() (string, error) { return "", nil },
			want:          addFilePath(""),
			wantErr:       false,
		},
		{
			name:          "Returns an error",
			configDirFunc: func() (string, error) { return "", errors.New("Proposital error") },
			wantErr:       true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userConfigDir = tt.configDirFunc
			got, gotErr := ConfigFile()

			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("ConfigFile() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("ConfigFile() succeeded unexpectedly")
			}
			if got != tt.want {
				t.Errorf("ConfigFile() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSave(t *testing.T) {
	tests := []struct {
		name      string
		cfg       Config
		targetDir string
		wantErr   bool
	}{
		{
			name: "successful save creates file",
			cfg: Config{
				Setting: Setting{
					GodotExecutableDir: "/usr/bin/godot",
					DefaultProjectDir:  "/projects",
				},
				Projects: []Project{
					{Name: "Test", Path: "/projects/test", Version: "4.0"},
				},
			},
			targetDir: t.TempDir(),
			wantErr: false,
		},
		{
			name: "userConfigDir returns error",
			cfg:  Config{},
			targetDir: "",
			wantErr: true,
		},
		{
			name: "creates missing directory",
			cfg:  Config{},
			targetDir: filepath.Join(t.TempDir(), "dir", "subdir"),
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.name == "userConfigDir returns error" {
				userConfigDir = func() (string, error) {
					return "", errors.New("Proposital error")
				}
			} else {
				userConfigDir = func() (string, error) {
					return tt.targetDir, nil
				}
			}

			err := Save(tt.cfg)

			if err != nil {
				if !tt.wantErr {
					t.Fatalf("Save() unexpected error: %v", err)
				}
				return
			}

			if tt.wantErr {
				t.Fatalf("Save() expected error but got none")
			}

			// Verify file exists
			cfgPath, err := ConfigFile()
			if err != nil {
				t.Fatalf("ConfigFile() failed: %v", err)
			}

			data, err := os.ReadFile(cfgPath)
			if err != nil {
				t.Fatalf("expected file to exist, got error: %v", err)
			}

			// Verify content is not empty
			if len(data) == 0 {
				t.Errorf("expected file to contain data, got empty file")
			}
		})
	}
}

func TestLoad(t *testing.T) {
	tests := []struct {
		name        string
		setup       func(t *testing.T) (configDir string)
		wantCfg     Config
		wantFirst   bool
		wantErr     bool
		expectFile  bool
		invalidTOML bool
	}{
		{
			name: "first time (file does not exist)",
			setup: func(t *testing.T) string {
				return t.TempDir()
			},
			wantCfg:   Config{},
			wantFirst: true,
			wantErr:   false,
		},
		{
			name: "valid config file",
			setup: func(t *testing.T) string {
				dir := t.TempDir()

				userConfigDir = func() (string, error) {
					return dir, nil
				}

				cfgPath, err := ConfigFile()
				if err != nil {
					t.Fatal(err)
				}

				cfg := Config{
					Setting: Setting{
						GodotExecutableDir: "/usr/bin/godot",
						DefaultProjectDir:  "/projects",
					},
				}

				data, _ := toml.Marshal(cfg)
				if err := os.MkdirAll(filepath.Dir(cfgPath), 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(cfgPath, data, 0644); err != nil {
					t.Fatal(err)
				}

				return dir
			},
			wantCfg: Config{
				Setting: Setting{
					GodotExecutableDir: "/usr/bin/godot",
					DefaultProjectDir:  "/projects",
				},
			},
			wantFirst: false,
			wantErr:   false,
		},
		{
			name: "invalid TOML",
			setup: func(t *testing.T) string {
				dir := t.TempDir()

				userConfigDir = func() (string, error) {
					return dir, nil
				}

				cfgPath, err := ConfigFile()
				if err != nil {
					t.Fatal(err)
				}

				if err := os.MkdirAll(filepath.Dir(cfgPath), 0755); err != nil {
					t.Fatal(err)
				}

				// Write invalid TOML
				if err := os.WriteFile(cfgPath, []byte("invalid = ["), 0644); err != nil {
					t.Fatal(err)
				}

				return dir
			},
			wantFirst: false,
			wantErr:   true,
		},
		{
			name: "ConfigFile fails",
			setup: func(t *testing.T) string {
				userConfigDir = func() (string, error) {
					return "", errors.New("Proposital error")
				}
				return ""
			},
			wantFirst: false,
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := tt.setup(t)

			// Only override if not already overridden inside setup
			if tt.name != "ConfigFile fails" {
				userConfigDir = func() (string, error) {
					return dir, nil
				}
			}

			gotCfg, gotFirst, err := Load()

			if err != nil {
				if !tt.wantErr {
					t.Fatalf("Load() unexpected error: %v", err)
				}
				return
			}

			if tt.wantErr {
				t.Fatalf("Load() expected error but got none")
			}

			if gotFirst != tt.wantFirst {
				t.Errorf("Load() firstTime = %v, want %v", gotFirst, tt.wantFirst)
			}

			// Compare configs (basic comparison)
			if !tt.wantFirst && gotCfg.Setting != tt.wantCfg.Setting {
				t.Errorf("Load() cfg = %+v, want %+v", gotCfg, tt.wantCfg)
			}
		})
	}
}
