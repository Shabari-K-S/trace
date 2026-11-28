# Trace Command Reference

Complete usage guide for every command implemented in **Trace (`v2.0.0`)**.

---

## Quick Index

- [`trace init`](#trace-init)
- [`trace track`](#trace-track)
- [`trace snap`](#trace-snap)
- [`trace status`](#trace-status)
- [`trace diff`](#trace-diff)
- [`trace log`](#trace-log)
- [`trace watch`](#trace-watch)
- [`trace kill`](#trace-kill)
- [`trace restore`](#trace-restore)
- [`trace branch`](#trace-branch)
- [`trace checkout`](#trace-checkout)
- [`trace export`](#trace-export)
- [`trace verify`](#trace-verify)
- [`trace help` & `trace version`](#trace-help--trace-version)

---

## `trace init`

Initialize a new Trace repository in the current working directory.

**Usage:**
```bash
trace init
```

**What it does:**
- Creates `.trace/` (`HEAD`, `objects/blobs/`, `objects/commits/`, `refs/heads/`, `logs/`).
- Sets `HEAD` to `ref: refs/heads/main`.
- Creates `.trace/config.json` (if not already present) with default settings:
  - `tracked_files`: `[".env"]`
  - `default_branch`: `"main"`
  - `backup_on_restore`: `true`

---

## `trace track`

Add one or more files or directories to `tracked_files` in `.trace/config.json`.

**Usage:**
```bash
trace track <path>...
```

**Examples:**
```bash
trace track .env docker-compose.yml
trace track config/
trace track package-lock.json go.sum
```

**Notes:**
- Paths are normalized relative to the project root, so `trace track` works from subdirectories.
- Paths matching `.traceignore` (supporting `*`, trailing `/`, and `**` recursive globs) are skipped automatically.
- Duplicate entries are ignored.

---

## `trace snap`

Capture a content-addressed snapshot of all tracked files and `.env` keys.

**Usage:**
```bash
trace snap "<message>"
```

**Examples:**
```bash
trace snap "initial environment setup"
trace snap "switch redis to local docker port 6379"
```

**What it does:**
- Requires a non-empty commit message.
- Walks tracked files and directories recursively (skipping `.trace/`, `.git/`, and `.traceignore` matches).
- Stores raw file contents in `.trace/objects/blobs/<sha256>` for `trace restore`.
- Records file SHA-256 hashes and `.env` (`*.env` / `*.env.*`) key-to-value-SHA-256 hashes in `.trace/objects/commits/<sha256>.json`.
- Advances the current branch (or detached `HEAD`).

---

## `trace status`

Show the current branch (or detached `HEAD`), uncommitted environment/file drift from `HEAD`, and active project processes with listening TCP ports.

**Usage:**
```bash
trace status
```

**Notes:**
- Works from any subdirectory within the project.
- Process detection inspects processes whose working directory is within the project root and reports their PIDs and listening TCP ports.

---

## `trace diff`

Compare the working environment against a commit, or compare two commits directly.

**Usage:**
```bash
trace diff
trace diff <ref>
trace diff <from> <to>
trace diff <from>..<to>
```

**Supported refs:**
- `HEAD`, branch names (e.g., `main`, `staging`)
- Full SHA-256 commit hashes or partial hashes (`>= 4` characters)
- Relative parent refs: `HEAD~1`, `HEAD~2`, `main~1`, `HEAD^`, `HEAD^^`

**Examples:**
```bash
trace diff                  # Working environment vs HEAD
trace diff HEAD~1           # Working environment vs previous commit
trace diff HEAD~1 HEAD      # Commit-to-commit diff
trace diff main..staging    # Branch-to-branch diff
```

**Output behavior:**
- In an interactive terminal (TTY), opens a scrollable Bubble Tea viewport (`j`/`k`/arrows to scroll, `q` or `Esc` to quit).
- When piped or run non-interactively, prints plain text directly to stdout.

---

## `trace log`

Display commit history starting from `HEAD`.

**Usage:**
```bash
trace log [-n <count>]
```

**Examples:**
```bash
trace log
trace log -n 5
```

---

## `trace watch`

Launch a real-time Bubble Tea TUI that monitors environment drift, active project processes, and listening TCP ports.

**Usage:**
```bash
trace watch [-i|--interval <duration>]
```

**Options:**
- `-i`, `--interval <duration>`: Polling interval (default `2s`, e.g. `500ms`, `5s`).

**Keybindings:**
- `↑` / `k` and `↓` / `j`: Select an active process
- `Enter`, `x`, or `Delete`: Kill the selected process
- `q` or `Ctrl+C`: Quit

---

## `trace kill`

Terminate a running process by PID or listening TCP port.

**Usage:**
```bash
trace kill <port|pid>
```

**Examples:**
```bash
trace kill 3000      # Kill process listening on TCP port 3000
trace kill 48120     # Kill process with PID 48120
```

**Notes:**
- If a number matches both a running PID and a different process listening on that port, Trace aborts and asks you to use the specific PID to avoid killing the wrong process.

---

## `trace restore`

Restore tracked files from `.trace/objects/blobs/` to their state in a commit.

**Usage:**
```bash
trace restore [--commit <ref>] [--no-backup] [<file>...]
```

**Options:**
- `--commit <ref>`: Restore from a specific commit, branch, or relative ref (default `HEAD`).
- `--no-backup`: Skip creating `<file>.backup.<unix_timestamp>` files before overwriting.
- `<file>...`: Restore only the specified files.

**Examples:**
```bash
trace restore                        # Interactive TUI picker in TTY (or all files in non-TTY)
trace restore --commit HEAD~1 .env   # Restore .env from previous commit
trace restore --no-backup            # Restore without creating backup files
```

**Hooks:**
If `hooks.pre_restore` or `hooks.post_restore` are configured in `.trace/config.json`, they are executed via `sh -c` before and after restoration.

---

## `trace branch`

List, create, or delete environment branches.

**Usage:**
```bash
trace branch [name] [-d|--delete]
```

**Examples:**
```bash
trace branch               # List all branches (* marks current branch)
trace branch staging       # Create 'staging' at HEAD and switch to it
trace branch -d staging    # Delete 'staging' (cannot delete current branch)
```

---

## `trace checkout`

Switch `HEAD` to an existing branch or detach `HEAD` at a commit reference.

**Usage:**
```bash
trace checkout <ref>
```

**Examples:**
```bash
trace checkout main
trace checkout staging
trace checkout HEAD~1
```

> [!NOTE]
> `trace checkout` updates `HEAD` without overwriting working files. Run `trace restore` afterward if you want to restore working files from the checked-out commit.

---

## `trace export`

Export a **secret-free** JSON manifest (`trace.manifest.json` by default) containing tracked `.env` key names and non-secret file SHA-256 hashes.

**Usage:**
```bash
trace export [-o|--output <path>] [--commit <ref>] [--working]
```

**Options:**
- `-o`, `--output <path>`: Output file path (default `trace.manifest.json` at project root; pass `-` for stdout).
- `--commit <ref>`: Export from a specific commit ref (default `HEAD`).
- `--working`: Export from the current working environment instead of a commit.

**Examples:**
```bash
trace export
trace export --working -o trace.manifest.json
trace export --commit main -o -
```

**Security guarantee:** `.env*` files are excluded from `file_hashes`; only sorted variable **key names** (`env_keys`) are exported, never values or `.env` hashes.

---

## `trace verify`

Verify the local working environment against a shared `trace.manifest.json`.

**Usage:**
```bash
trace verify [<manifest>]
```

**Examples:**
```bash
trace verify
trace verify path/to/trace.manifest.json
```

**What it checks:**
- Missing required `.env` keys (`- [ENV MISSING]`) and extra local keys (`+ [ENV EXTRA]`).
- Missing (`- [FILE MISSING]`) or modified (`* [FILE MODIFIED]`) non-secret tracked files.
- Exits non-zero if any required `.env` keys or tracked files are missing or modified.

---

## `trace help` & `trace version`

```bash
trace help      # or -h, --help
trace version   # or -v, --version (prints: trace version 2.0.0)
```
