// Package godot
package godot

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

type Executable struct {
	Filename string
	Version  string
}

func SearchForExec(dirPath string) ([]Executable, error) {
	dir, err := os.ReadDir(dirPath)
	if err != nil {
		return nil, err
	}

	var execs []Executable
	for _, entry := range dir {
		info, err := entry.Info()
		if err != nil {
			continue
		}

		if info.IsDir() {
			continue
		}

		if (info.Mode().Perm() & 0111) != 0 {
			if exec, ok := parseExecutable(info.Name()); ok {
				execs = append(execs, exec)
			}
		}
	}

	return execs, nil
}

func parseExecutable(filename string) (Executable, bool) {
	pattern := regexp.MustCompile(`(?i)^Godot(?:_v|-)(\d+\.\d+(?:\.\d+)?)((?:-(?:stable|mono|dev\d+|beta\d+|rc\d+))*)`)
	matches := pattern.FindStringSubmatch(filename)
	if matches == nil {
		return Executable{}, false
	}

	version := matches[1]

	var tags []string
	for part := range strings.SplitSeq(matches[2], "-") {
		switch part {
		case "", "stable":
		default:
			tags = append(tags, part)
		}
	}

	if strings.Contains(filename, "(mono)") {
		tags = append(tags, "mono")
	}

	if len(tags) > 0 {
		version = fmt.Sprintf("%s  (%s)", version, strings.Join(tags, ", "))
	}

	return Executable{Filename: filename, Version: version}, true
}

func FindByVersion(execs []Executable, version string) (Executable, bool) {
	for _, exec := range execs {
		if exec.Version == version {
			return exec, true
		}
	}

	return Executable{}, false
}
