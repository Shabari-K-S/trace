package cli

import (
	"fmt"
	"path/filepath"
	"trace/internal/config"
	"trace/internal/core"
)

// Track adds files or directories to the tracking list in .trace/config.json.
func Track(files []string) error {
	if len(files) == 0 {
		return fmt.Errorf("usage: trace track <file|dir>...")
	}

	root, err := core.FindProjectRoot()
	if err != nil {
		root = "."
	}

	fmt.Println("Tracking new paths:")
	for _, file := range files {
		clean := filepath.Clean(file)
		absTarget, err := filepath.Abs(clean)
		if err == nil {
			if rel, relErr := filepath.Rel(root, absTarget); relErr == nil && rel != "" && rel != "." && !filepath.IsAbs(rel) {
				clean = filepath.ToSlash(rel)
			}
		}

		ignored, _ := core.ShouldIgnore(clean)
		if ignored {
			fmt.Printf("  ⚠️  Skipping %s (ignored by .traceignore)\n", clean)
			continue
		}

		if err := config.AddTrackedFile(clean); err != nil {
			return fmt.Errorf("track %s: %w", file, err)
		}
		fmt.Printf("  + %s\n", clean)
	}

	fmt.Println("\nUpdated .trace/config.json")
	return nil
}
