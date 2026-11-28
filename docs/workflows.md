# Trace Workflows & Configuration Guide

Practical workflows for day-to-day environment versioning, debugging, and team collaboration.

---

## 1. Morning-After Debugging

When a project worked yesterday and breaks today:

```bash
# Check uncommitted drift and active project processes/ports
trace status

# Inspect exact file and env key differences against HEAD
trace diff

# Compare the last two snapshots
trace diff HEAD~1 HEAD
```

If a port is stuck (for example, an orphaned dev server on port `3000`):

```bash
trace kill 3000
```

Or monitor drift and processes live while developing:

```bash
trace watch -i 2s
```

---

## 2. Environment Branching & Rollback

Keep separate local snapshots for `main`, `staging`, or `local-docker`:

```bash
# Create and switch to a new environment branch
trace branch staging
trace snap "staging env and docker overrides"

# Switch back to main and restore tracked files
trace checkout main
trace restore
```

By default, `trace restore` saves `<file>.backup.<timestamp>` before overwriting. Pass `--no-backup` to skip backups, or `--commit <ref> <file>` to restore a single file from an older snapshot.

---

## 3. Team Sharing Without Exposing Secrets

Because `.trace/` stores full file blobs in `.trace/objects/blobs/`, `.trace/` should remain in `.gitignore`. To share environment expectations with teammates safely:

1. **Maintainer exports a secret-free manifest:**
   ```bash
   trace export -o trace.manifest.json
   git add trace.manifest.json
   git commit -m "chore: update trace manifest"
   ```
   `trace.manifest.json` contains only `.env` key names (`env_keys`) and SHA-256 hashes of non-`.env` tracked files (`file_hashes`).

2. **New contributor verifies their local setup:**
   ```bash
   cp .env.example .env
   trace verify trace.manifest.json
   ```
   `trace verify` reports any missing `.env` keys or mismatched lockfiles/configs without ever needing access to `.trace/` blobs.

---

## 4. `.traceignore` Patterns

Place a `.traceignore` file in your project root to exclude files or directories from `trace track` and `trace snap`:

```gitignore
# Comments start with #
secret.txt
*.log
temp/
**/*.bak
dist/**
src/**/local.env
```

- Patterns without `/` match either the relative path or basename (`*.log`).
- Trailing `/` matches directories and everything inside them (`temp/`).
- `**` matches zero or more directory segments (`**/*.bak`, `src/**/local.env`).

---

## 5. `.trace/config.json` & Restore Hooks

`.trace/config.json` is managed by `trace init` and `trace track`, and also supports optional restore hooks:

```json
{
  "tracked_files": [
    ".env",
    "docker-compose.yml",
    "config/"
  ],
  "default_branch": "main",
  "backup_on_restore": true,
  "hooks": {
    "pre_restore": "echo 'Stopping services before restore...'",
    "post_restore": "docker compose up -d"
  }
}
```

Hooks run via `sh -c` before and after `trace restore` writes files.
