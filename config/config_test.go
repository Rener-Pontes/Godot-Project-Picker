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
