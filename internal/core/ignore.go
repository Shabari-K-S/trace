package core

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

// ShouldIgnore checks if a file should be ignored based on .traceignore.
func ShouldIgnore(path string) (bool, error) {
	root, err := FindProjectRoot()
	if err != nil {
		return false, err
	}

	ignoreFile := filepath.Join(root, ".traceignore")

	file, err := os.Open(ignoreFile)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	defer file.Close()

	// Normalize path to forward-slash relative path from project root
	absPath, _ := filepath.Abs(path)
	relPath, err := filepath.Rel(root, absPath)
	if err != nil {
		return false, nil
	}
	relPath = filepath.ToSlash(filepath.Clean(relPath))

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		if matchIgnorePattern(line, relPath) {
			return true, nil
		}
	}

	return false, nil
}

// matchIgnorePattern checks if relPath matches a .traceignore pattern, supporting
// exact paths, trailing-slash directories, single-segment globs (*), and ** recursive globs.
func matchIgnorePattern(pattern, relPath string) bool {
	pattern = filepath.ToSlash(strings.TrimSpace(pattern))
	relPath = filepath.ToSlash(relPath)

	// Directory pattern (e.g. "temp/" matches "temp" and "temp/cache.tmp")
	if strings.HasSuffix(pattern, "/") {
		dirPrefix := strings.TrimSuffix(pattern, "/")
		if relPath == dirPrefix || strings.HasPrefix(relPath, pattern) {
			return true
		}
		// Also support ** in directory prefix (e.g. "build/**/" or "**/temp/")
		pattern = dirPrefix + "/**"
	}

	// Exact match
	if pattern == relPath {
		return true
	}

	// If pattern contains no '/', match against either the full path or the basename
	if !strings.Contains(pattern, "/") {
		if matched, _ := filepath.Match(pattern, relPath); matched {
			return true
		}
		if matched, _ := filepath.Match(pattern, filepath.Base(relPath)); matched {
			return true
		}
		return false
	}

	// Segment-based glob matching supporting "**"
	patSegs := strings.Split(pattern, "/")
	pathSegs := strings.Split(relPath, "/")
	return matchSegments(patSegs, pathSegs)
}

func matchSegments(patSegs, pathSegs []string) bool {
	if len(patSegs) == 0 {
		return len(pathSegs) == 0
	}

	if patSegs[0] == "**" {
		// Collapse consecutive "**" segments
		for len(patSegs) > 1 && patSegs[1] == "**" {
			patSegs = patSegs[1:]
		}
		if len(patSegs) == 1 {
			return true
		}
		for i := 0; i <= len(pathSegs); i++ {
			if matchSegments(patSegs[1:], pathSegs[i:]) {
				return true
			}
		}
		return false
	}

	if len(pathSegs) == 0 {
		return false
	}

	matched, err := filepath.Match(patSegs[0], pathSegs[0])
	if err != nil || !matched {
		return false
	}
	return matchSegments(patSegs[1:], pathSegs[1:])
}
