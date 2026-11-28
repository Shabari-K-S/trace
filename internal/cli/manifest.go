package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"trace/internal/config"
	"trace/internal/core"
	"trace/internal/store"
)

const DefaultManifestFile = "trace.manifest.json"

// Manifest represents a secret-free, shareable environment schema and file hash manifest.
type Manifest struct {
	Version      string            `json:"version"`
	GeneratedAt  string            `json:"generated_at"`
	Commit       string            `json:"commit,omitempty"`
	TrackedFiles []string          `json:"tracked_files"`
	EnvKeys      []string          `json:"env_keys"`
	FileHashes   map[string]string `json:"file_hashes"`
}

// ExportOptions configures manifest export behavior.
type ExportOptions struct {
	Output    string
	CommitRef string
	Working   bool
}

// ExportManifest writes a secret-free manifest containing env key names and non-secret file hashes.
func ExportManifest(opts ExportOptions) error {
	var snapshot core.Snapshot
	var commitHash string

	if opts.Working {
		var err error
		snapshot, err = collectSnapshot()
		if err != nil {
			return fmt.Errorf("collect snapshot: %w", err)
		}
	} else {
		ref := opts.CommitRef
		if ref == "" {
			ref = "HEAD"
		}
		hash, err := store.ResolveCommit(ref)
		if err != nil {
			return err
		}
		commit, err := store.LoadCommit(hash)
		if err != nil {
			return fmt.Errorf("load commit: %w", err)
		}
		snapshot = commit.Snapshot
		commitHash = commit.ShortHash()
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	manifest := BuildManifest(snapshot, cfg.TrackedFiles, commitHash)

	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal manifest: %w", err)
	}
	data = append(data, '\n')

	outPath := opts.Output
	if outPath == "" {
		root, err := core.FindProjectRoot()
		if err != nil {
			outPath = DefaultManifestFile
		} else {
			outPath = filepath.Join(root, DefaultManifestFile)
		}
	}

	if outPath == "-" {
		fmt.Print(string(data))
		return nil
	}

	if err := os.WriteFile(outPath, data, 0644); err != nil {
		return fmt.Errorf("write manifest: %w", err)
	}

	fmt.Printf("📦 Exported secret-free manifest to %s\n", outPath)
	fmt.Printf("   Env keys: %d | Non-secret files: %d\n", len(manifest.EnvKeys), len(manifest.FileHashes))
	return nil
}

// BuildManifest constructs a secret-free Manifest from a Snapshot.
// It excludes .env* files from FileHashes so no secret content or value hashes are exported.
func BuildManifest(snapshot core.Snapshot, trackedFiles []string, commitHash string) Manifest {
	tracked := append([]string(nil), trackedFiles...)
	sort.Strings(tracked)

	envKeys := make([]string, 0, len(snapshot.EnvKeys))
	for k := range snapshot.EnvKeys {
		envKeys = append(envKeys, k)
	}
	sort.Strings(envKeys)

	fileHashes := make(map[string]string)
	for path, hash := range snapshot.Files {
		if isEnvFile(path) {
			continue
		}
		fileHashes[path] = hash
	}

	return Manifest{
		Version:      "1",
		GeneratedAt:  time.Now().UTC().Format(time.RFC3339),
		Commit:       commitHash,
		TrackedFiles: tracked,
		EnvKeys:      envKeys,
		FileHashes:   fileHashes,
	}
}

// VerifyManifest checks the local working environment against a shared manifest file.
func VerifyManifest(manifestPath string) error {
	if manifestPath == "" {
		root, err := core.FindProjectRoot()
		if err != nil {
			manifestPath = DefaultManifestFile
		} else {
			manifestPath = filepath.Join(root, DefaultManifestFile)
		}
	}

	data, err := os.ReadFile(manifestPath)
	if err != nil {
		return fmt.Errorf("read manifest %s: %w", manifestPath, err)
	}

	var manifest Manifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return fmt.Errorf("parse manifest %s: %w", manifestPath, err)
	}

	current, err := collectSnapshot()
	if err != nil {
		return fmt.Errorf("collect snapshot: %w", err)
	}

	var missingEnv, extraEnv []string
	expectedEnv := make(map[string]bool, len(manifest.EnvKeys))
	for _, k := range manifest.EnvKeys {
		expectedEnv[k] = true
		if _, ok := current.EnvKeys[k]; !ok {
			missingEnv = append(missingEnv, k)
		}
	}
	for k := range current.EnvKeys {
		if !expectedEnv[k] {
			extraEnv = append(extraEnv, k)
		}
	}
	sort.Strings(extraEnv)

	var missingFiles, modifiedFiles []string
	var filePaths []string
	for p := range manifest.FileHashes {
		filePaths = append(filePaths, p)
	}
	sort.Strings(filePaths)

	for _, p := range filePaths {
		expectedHash := manifest.FileHashes[p]
		curHash, ok := current.Files[p]
		if !ok {
			missingFiles = append(missingFiles, p)
		} else if curHash != expectedHash {
			modifiedFiles = append(modifiedFiles, p)
		}
	}

	if len(missingEnv) == 0 && len(missingFiles) == 0 && len(modifiedFiles) == 0 && len(extraEnv) == 0 {
		fmt.Printf("✅ Environment matches manifest %s\n", manifestPath)
		return nil
	}

	fmt.Printf("🔍 Verifying working environment against %s\n\n", manifestPath)
	for _, p := range missingFiles {
		fmt.Printf("  \033[31m- [FILE MISSING]\033[0m  %s\n", p)
	}
	for _, p := range modifiedFiles {
		fmt.Printf("  \033[33m* [FILE MODIFIED]\033[0m %s\n", p)
	}
	for _, k := range missingEnv {
		fmt.Printf("  \033[31m- [ENV MISSING]\033[0m   %s\n", k)
	}
	for _, k := range extraEnv {
		fmt.Printf("  \033[32m+ [ENV EXTRA]\033[0m     %s\n", k)
	}

	if len(missingEnv) > 0 || len(missingFiles) > 0 || len(modifiedFiles) > 0 {
		return fmt.Errorf("environment verification failed (%d missing env, %d missing files, %d modified files)",
			len(missingEnv), len(missingFiles), len(modifiedFiles))
	}

	return nil
}

func isEnvFile(path string) bool {
	base := filepath.Base(path)
	return base == ".env" || strings.HasPrefix(base, ".env.")
}
