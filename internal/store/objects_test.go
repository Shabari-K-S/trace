package store

import (
	"os"
	"path/filepath"
	"testing"

	"trace/internal/core"
)

func TestResolveCommitRelativeAndSubdir(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "trace_store_test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	cwd, _ := os.Getwd()
	defer os.Chdir(cwd)
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatal(err)
	}

	if err := Init(); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	c1 := core.NewCommit("", "first", core.Snapshot{EnvKeys: map[string]string{"A": "1"}, Files: map[string]string{}})
	if err := SaveCommit(c1); err != nil {
		t.Fatal(err)
	}
	if err := core.SetHEAD(c1.Hash); err != nil {
		t.Fatal(err)
	}

	c2 := core.NewCommit(c1.Hash, "second", core.Snapshot{EnvKeys: map[string]string{"A": "2"}, Files: map[string]string{}})
	if err := SaveCommit(c2); err != nil {
		t.Fatal(err)
	}
	if err := core.SetHEAD(c2.Hash); err != nil {
		t.Fatal(err)
	}

	c3 := core.NewCommit(c2.Hash, "third", core.Snapshot{EnvKeys: map[string]string{"A": "3"}, Files: map[string]string{}})
	if err := SaveCommit(c3); err != nil {
		t.Fatal(err)
	}
	if err := core.SetHEAD(c3.Hash); err != nil {
		t.Fatal(err)
	}

	// Test resolution from a nested subdirectory
	subDir := filepath.Join(tmpDir, "services", "api")
	if err := os.MkdirAll(subDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(subDir); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		ref  string
		want string
	}{
		{"HEAD", c3.Hash},
		{"HEAD~1", c2.Hash},
		{"HEAD~2", c1.Hash},
		{"HEAD^", c2.Hash},
		{"HEAD^^", c1.Hash},
		{"main~1", c2.Hash},
		{c1.Hash[:6], c1.Hash},
	}

	for _, tc := range cases {
		got, err := ResolveCommit(tc.ref)
		if err != nil {
			t.Errorf("ResolveCommit(%q) error: %v", tc.ref, err)
			continue
		}
		if got != tc.want {
			t.Errorf("ResolveCommit(%q) = %s, want %s", tc.ref, got, tc.want)
		}
	}

	if _, err := ResolveCommit("HEAD~5"); err == nil {
		t.Error("expected error for HEAD~5 beyond root commit, got nil")
	}
}
