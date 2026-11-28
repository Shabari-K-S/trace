package cli

import (
	"bufio"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"trace/internal/config"
	"trace/internal/core"
	"trace/internal/store"
)

// Snap creates a new commit with the current environment state.
func Snap(message string) error {
	if message == "" {
		return fmt.Errorf("commit message required: trace snap \"your message\"")
	}

	// Collect current state and persist blobs
	snapshot, err := collectSnapshotWithOptions(true)
	if err != nil {
		return fmt.Errorf("collect snapshot: %w", err)
	}

	// Get parent commit (current HEAD)
	parent, err := core.GetHEAD()
	if err != nil {
		return fmt.Errorf("get HEAD: %w", err)
	}

	// Create commit
	commit := core.NewCommit(parent, message, snapshot)

	// Save commit
	if err := store.SaveCommit(commit); err != nil {
		return fmt.Errorf("save commit: %w", err)
	}

	// Update HEAD
	if err := core.SetHEAD(commit.Hash); err != nil {
		return fmt.Errorf("update HEAD: %w", err)
	}

	// Print summary
	fmt.Printf("📸 Committed: %s\n", commit.ShortHash())
	fmt.Printf("   Message: %s\n", message)
	if len(snapshot.Files) > 0 {
		fmt.Printf("   Files: %d tracked\n", len(snapshot.Files))
	}
	if len(snapshot.EnvKeys) > 0 {
		fmt.Printf("   Env keys: %d captured\n", len(snapshot.EnvKeys))
	}

	return nil
}

// collectSnapshot captures the current environment state without writing blobs.
func collectSnapshot() (core.Snapshot, error) {
	return collectSnapshotWithOptions(false)
}

// collectSnapshotWithOptions captures the current environment state across tracked files and directories.
func collectSnapshotWithOptions(saveBlobs bool) (core.Snapshot, error) {
	cfg, err := config.Load()
	if err != nil {
		return core.Snapshot{}, err
	}

	root, err := core.FindProjectRoot()
	if err != nil {
		root = "."
	}

	snapshot := core.Snapshot{
		EnvKeys: make(map[string]string),
		Files:   make(map[string]string),
	}

	for _, entry := range cfg.TrackedFiles {
		relEntry := filepath.Clean(entry)
		fullPath := filepath.Join(root, relEntry)

		info, err := os.Stat(fullPath)
		if err != nil {
			if os.IsNotExist(err) {
				continue // Skip missing files/directories
			}
			return core.Snapshot{}, fmt.Errorf("stat %s: %w", relEntry, err)
		}

		if info.IsDir() {
			err := filepath.WalkDir(fullPath, func(p string, d fs.DirEntry, walkErr error) error {
				if walkErr != nil {
					return walkErr
				}
				rel, err := filepath.Rel(root, p)
				if err != nil {
					return err
				}
				relSlash := filepath.ToSlash(rel)

				// Never walk into .trace or .git metadata directories
				if d.IsDir() && (d.Name() == ".trace" || d.Name() == ".git") {
					return filepath.SkipDir
				}

				ignored, _ := core.ShouldIgnore(p)
				if ignored {
					if d.IsDir() {
						return filepath.SkipDir
					}
					return nil
				}

				if d.IsDir() {
					return nil
				}

				return captureFile(&snapshot, p, relSlash, saveBlobs)
			})
			if err != nil {
				return core.Snapshot{}, fmt.Errorf("walk %s: %w", relEntry, err)
			}
			continue
		}

		ignored, _ := core.ShouldIgnore(fullPath)
		if ignored {
			continue
		}

		if err := captureFile(&snapshot, fullPath, filepath.ToSlash(relEntry), saveBlobs); err != nil {
			return core.Snapshot{}, err
		}
	}

	return snapshot, nil
}

func captureFile(snapshot *core.Snapshot, diskPath, keyPath string, saveBlobs bool) error {
	content, err := os.ReadFile(diskPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("read %s: %w", keyPath, err)
	}

	var hash string
	if saveBlobs {
		hash, err = store.SaveBlob(content)
		if err != nil {
			return fmt.Errorf("save blob for %s: %w", keyPath, err)
		}
	} else {
		hash = core.HashContent(content)
	}

	snapshot.Files[keyPath] = hash

	if strings.HasSuffix(keyPath, ".env") || strings.Contains(keyPath, ".env.") {
		keys := parseEnvKeys(content)
		for key, value := range keys {
			snapshot.EnvKeys[key] = core.HashString(value)
		}
	}

	return nil
}

// parseEnvKeys extracts key-value pairs from .env file content.
func parseEnvKeys(content []byte) map[string]string {
	keys := make(map[string]string)
	scanner := bufio.NewScanner(strings.NewReader(string(content)))

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Parse KEY=VALUE
		if idx := strings.Index(line, "="); idx > 0 {
			key := strings.TrimSpace(line[:idx])
			value := strings.TrimSpace(line[idx+1:])
			keys[key] = value
		}
	}

	return keys
}
