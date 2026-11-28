package cli

import (
	"testing"

	"trace/internal/core"
)

func TestBuildManifestExcludesEnvFileHashes(t *testing.T) {
	snap := core.Snapshot{
		EnvKeys: map[string]string{
			"REDIS_URL":    "hash-secret-1",
			"DATABASE_URL": "hash-secret-2",
		},
		Files: map[string]string{
			".env":               "env-blob-hash",
			"config/.env.local":  "env-local-blob-hash",
			"docker-compose.yml": "compose-hash",
			"package-lock.json":  "lock-hash",
		},
	}

	m := BuildManifest(snap, []string{"package-lock.json", ".env", "docker-compose.yml"}, "abc1234")

	if len(m.EnvKeys) != 2 || m.EnvKeys[0] != "DATABASE_URL" || m.EnvKeys[1] != "REDIS_URL" {
		t.Fatalf("unexpected EnvKeys: %#v", m.EnvKeys)
	}

	if _, exists := m.FileHashes[".env"]; exists {
		t.Fatal(".env should not be included in FileHashes")
	}
	if _, exists := m.FileHashes["config/.env.local"]; exists {
		t.Fatal("config/.env.local should not be included in FileHashes")
	}
	if m.FileHashes["docker-compose.yml"] != "compose-hash" {
		t.Fatalf("expected docker-compose.yml hash, got %q", m.FileHashes["docker-compose.yml"])
	}
	if m.FileHashes["package-lock.json"] != "lock-hash" {
		t.Fatalf("expected package-lock.json hash, got %q", m.FileHashes["package-lock.json"])
	}
}
