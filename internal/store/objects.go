package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"trace/internal/core"
)

const (
	TraceDir   = ".trace"
	ObjectsDir = ".trace/objects"
	CommitsDir = ".trace/objects/commits"
	BlobsDir   = ".trace/objects/blobs"
	ConfigFile = ".trace/config.json"
	LogsDir    = ".trace/logs"
)

func commitsDir() string {
	return filepath.Join(core.GetTraceDir(), "objects", "commits")
}

func blobsDir() string {
	return filepath.Join(core.GetTraceDir(), "objects", "blobs")
}

// Init creates the .trace directory structure in the current directory.
func Init() error {
	dirs := []string{
		TraceDir,
		ObjectsDir,
		CommitsDir,
		BlobsDir,
		core.HeadsDir,
		LogsDir,
	}
	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("create %s: %w", dir, err)
		}
	}
	return core.InitRefs()
}

// SaveCommit stores a commit object and returns its hash.
func SaveCommit(c *core.Commit) error {
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal commit: %w", err)
	}

	path := filepath.Join(commitsDir(), c.Hash+".json")
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("write commit: %w", err)
	}

	return nil
}

// LoadCommit reads a commit by its hash.
func LoadCommit(hash string) (*core.Commit, error) {
	path := filepath.Join(commitsDir(), hash+".json")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read commit %s: %w", core.ShortHash(hash), err)
	}

	var c core.Commit
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("parse commit %s: %w", core.ShortHash(hash), err)
	}

	return &c, nil
}

// SaveBlob stores file content and returns its hash.
func SaveBlob(content []byte) (string, error) {
	hash := core.HashContent(content)
	path := filepath.Join(blobsDir(), hash)

	// Skip if blob already exists (content-addressable)
	if _, err := os.Stat(path); err == nil {
		return hash, nil
	}

	if err := os.WriteFile(path, content, 0644); err != nil {
		return "", fmt.Errorf("write blob: %w", err)
	}

	return hash, nil
}

// LoadBlob reads blob content by its hash.
func LoadBlob(hash string) ([]byte, error) {
	path := filepath.Join(blobsDir(), hash)
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read blob %s: %w", core.ShortHash(hash), err)
	}
	return data, nil
}

// CommitExists checks if a commit with the given hash exists.
func CommitExists(hash string) bool {
	path := filepath.Join(commitsDir(), hash+".json")
	_, err := os.Stat(path)
	return err == nil
}

// ResolveCommit resolves a commit ref, branch name, partial hash, or relative ref (e.g., HEAD~1, HEAD^).
func ResolveCommit(ref string) (string, error) {
	baseRef, steps, err := parseRelativeRef(ref)
	if err != nil {
		return "", err
	}

	hash, err := resolveBaseCommit(baseRef)
	if err != nil {
		return "", err
	}

	for i := 0; i < steps; i++ {
		c, err := LoadCommit(hash)
		if err != nil {
			return "", fmt.Errorf("resolve %s: %w", ref, err)
		}
		if c.Parent == "" {
			return "", fmt.Errorf("cannot resolve %s: commit history does not go back %d step(s)", ref, steps)
		}
		hash = c.Parent
	}

	return hash, nil
}

func parseRelativeRef(ref string) (string, int, error) {
	if idx := strings.Index(ref, "~"); idx != -1 {
		base := ref[:idx]
		suffix := ref[idx+1:]
		if base == "" {
			return "", 0, fmt.Errorf("invalid commit reference: %s", ref)
		}
		if suffix == "" {
			return base, 1, nil
		}
		n, err := strconv.Atoi(suffix)
		if err != nil || n < 0 {
			return "", 0, fmt.Errorf("invalid relative offset in %s", ref)
		}
		return base, n, nil
	}

	if strings.HasSuffix(ref, "^") {
		steps := 0
		base := ref
		for strings.HasSuffix(base, "^") {
			base = strings.TrimSuffix(base, "^")
			steps++
		}
		if base == "" {
			return "", 0, fmt.Errorf("invalid commit reference: %s", ref)
		}
		return base, steps, nil
	}

	return ref, 0, nil
}

func resolveBaseCommit(ref string) (string, error) {
	// Try as exact commit hash first
	if CommitExists(ref) {
		return ref, nil
	}

	// Try as branch name
	hash, err := core.GetBranch(ref)
	if err == nil && hash != "" {
		return hash, nil
	}

	// Try as HEAD
	if ref == "HEAD" {
		head, err := core.GetHEAD()
		if err != nil {
			return "", err
		}
		if head == "" {
			return "", fmt.Errorf("HEAD has no commits yet")
		}
		return head, nil
	}

	// Try as partial hash
	entries, err := os.ReadDir(commitsDir())
	if err != nil {
		return "", fmt.Errorf("read commits: %w", err)
	}

	var matches []string
	for _, e := range entries {
		name := e.Name()
		if !strings.HasSuffix(name, ".json") {
			continue
		}
		hash := strings.TrimSuffix(name, ".json")
		if len(ref) >= 4 && len(hash) >= len(ref) && hash[:len(ref)] == ref {
			matches = append(matches, hash)
		}
	}

	if len(matches) == 0 {
		return "", fmt.Errorf("commit not found: %s", ref)
	}
	if len(matches) > 1 {
		return "", fmt.Errorf("ambiguous commit reference: %s", ref)
	}

	return matches[0], nil
}

// GetCommitHistory returns commits from the given hash back to the root.
func GetCommitHistory(startHash string) ([]*core.Commit, error) {
	var history []*core.Commit
	hash := startHash

	for hash != "" {
		c, err := LoadCommit(hash)
		if err != nil {
			return nil, err
		}
		history = append(history, c)
		hash = c.Parent
	}

	return history, nil
}
