package godot

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSearchForExec(t *testing.T) {
	tests := []struct {
		name      string
		setup     func(t *testing.T) string
		wantNames []string
		wantLen   int
		wantErr   bool
	}{
		{
			name: "directory does not exist",
			setup: func(t *testing.T) string {
				return "/non/existent/path"
			},
			wantErr: true,
		},
		{
			name: "empty directory",
			setup: func(t *testing.T) string {
				return t.TempDir()
			},
			wantLen: 0,
		},
		{
			name: "ignore non-executable files",
			setup: func(t *testing.T) string {
				dir := t.TempDir()

				os.WriteFile(filepath.Join(dir, "Godot_v4.2-stable"), []byte("bin"), 0644)

				return dir
			},
			wantLen: 0,
		},
		{
			name: "ignore non-matching executables",
			setup: func(t *testing.T) string {
				dir := t.TempDir()

				os.WriteFile(filepath.Join(dir, "random_binary"), []byte("bin"), 0755)

				return dir
			},
			wantLen: 0,
		},
		{
			name: "detect valid executables",
			setup: func(t *testing.T) string {
				dir := t.TempDir()

				files := []string{
					"Godot_v4.2-stable_linux.x86_64",
					"Godot_v4.1-mono_linux.x86_64",
					"Godot_v3.5.1-beta1_linux.x86_64",
				}

				for _, f := range files {
					os.WriteFile(filepath.Join(dir, f), []byte("bin"), 0755)
				}

				return dir
			},
			wantLen: 3,
			wantNames: []string{
				"Godot_v4.2-stable_linux.x86_64",
				"Godot_v4.1-mono_linux.x86_64",
				"Godot_v3.5.1-beta1_linux.x86_64",
			},
		},
		{
			name: "mixed valid and invalid files",
			setup: func(t *testing.T) string {
				dir := t.TempDir()

				files := map[string]os.FileMode{
					"Godot_v4.2-stable": 0755,
					"Godot_v4.1-dev2":   0755,
					"not-godot":         0755,
					"Godot.txt":         0755,
					"Godot_v3.5-beta":   0644, // not an executable
				}

				for name, mode := range files {
					os.WriteFile(filepath.Join(dir, name), []byte("bin"), mode)
				}

				return dir
			},
			wantLen: 2,
			wantNames: []string{
				"Godot_v4.2-stable",
				"Godot_v4.1-dev2",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := tt.setup(t)

			execs, err := SearchForExec(dir)

			if err != nil {
				if !tt.wantErr {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}

			if tt.wantErr {
				t.Fatalf("expected error but got none")
			}

			if len(execs) != tt.wantLen {
				t.Errorf("got %d executables, want %d", len(execs), tt.wantLen)
			}

			// order-independent check
			if len(tt.wantNames) > 0 {
				got := make(map[string]bool)
				for _, e := range execs {
					got[e.Filename] = true
				}

				for _, name := range tt.wantNames {
					if !got[name] {
						t.Errorf("missing expected executable: %s", name)
					}
				}
			}
		})
	}
}

func TestParseExecutable(t *testing.T) {
	tests := []struct {
		name     string
		filename string
		wantVer  string
		wantOK   bool
	}{
		{
			name:     "stable version",
			filename: "Godot_v4.2-stable_linux.x86_64",
			wantVer:  "4.2",
			wantOK:   true,
		},
		{
			name:     "mono version",
			filename: "Godot_v4.1-mono_linux.x86_64",
			wantVer:  "4.1  (mono)",
			wantOK:   true,
		},
		{
			name:     "beta version",
			filename: "Godot_v3.5.1-beta1_linux.x86_64",
			wantVer:  "3.5.1  (beta1)",
			wantOK:   true,
		},
		{
			name:     "multiple tags",
			filename: "Godot_v4.7-dev2-mono_linux.x86_64",
			wantVer:  "4.7  (dev2, mono)",
			wantOK:   true,
		},
		{
			name:     "renamed version",
			filename: "Godot-4.3",
			wantVer:  "4.3",
			wantOK:   true,
		},
		{
			name:     "renamed version with mono",
			filename: "Godot-4.3 (mono)",
			wantVer:  "4.3  (mono)",
			wantOK:   true,
		},
		{
			name:     "no match",
			filename: "random_binary",
			wantOK:   false,
		},
		{
			name:     "invalid format",
			filename: "Godot_version4",
			wantOK:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			exec, ok := parseExecutable(tt.filename)

			if ok != tt.wantOK {
				t.Fatalf("expected match=%v, got %v", tt.wantOK, ok)
			}

			if !tt.wantOK {
				return
			}

			if exec.Version != tt.wantVer {
				t.Errorf("got version %q, want %q", exec.Version, tt.wantVer)
			}

			if exec.Filename != tt.filename {
				t.Errorf("filename mismatch: got %q, want %q", exec.Filename, tt.filename)
			}
		})
	}
}
