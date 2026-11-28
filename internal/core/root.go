package core

import (
	"fmt"
	"os"
	"path/filepath"
)

// FindProjectRoot looks for the project root by walking up from the current directory.
// It prioritizes .trace directories across ancestors before falling back to .git or go.mod.
func FindProjectRoot() (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("get cwd: %w", err)
	}

	if root, ok := findAncestorWith(cwd, ".trace"); ok {
		return root, nil
	}
	if root, ok := findAncestorWith(cwd, ".git", "go.mod"); ok {
		return root, nil
	}

	return "", fmt.Errorf("project root not found (no .trace, .git, or go.mod found)")
}

// GetTraceDir returns the absolute path to the .trace directory at the project root,
// falling back to ".trace" in the current working directory if no project root is found.
func GetTraceDir() string {
	root, err := FindProjectRoot()
	if err != nil {
		return TraceDir
	}
	return filepath.Join(root, TraceDir)
}

func findAncestorWith(startDir string, markers ...string) (string, bool) {
	dir := startDir
	for {
		for _, marker := range markers {
			if _, err := os.Stat(filepath.Join(dir, marker)); err == nil {
				return dir, true
			}
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return "", false
}
