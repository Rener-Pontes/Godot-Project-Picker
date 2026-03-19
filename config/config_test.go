// This is not a test package, because I need to "see"
// the configDir private var
package config

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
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
	originalUserConfigDir := userConfigDir
	defer func() { userConfigDir = originalUserConfigDir }()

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
					return "", errors.New("fail")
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
