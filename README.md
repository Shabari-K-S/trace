# Trace: Project-Level Environment Versioning

**Trace** is a developer tool that versions your **local development environment** at the project level. It ensures that if a project "worked yesterday," you can return to that exact environment state today.

Trace focuses on the **Project Boundary**: it ignores system-wide clutter and tracks only the ports, variables, and configs that belong to *this* codebase.

---

## 🔍 The Goal: Stop "Environmental Drift"

Code is versioned by Git. But the **environment** (the DB connection, the port, the `.env` file, local manifests) is usually invisible. Trace makes it visible.

### Project-Level Pillars:
1. **Project Ports & Processes:** What ports and active processes belong to *this specific project*?
2. **Local Context:** Changes in `.env`, `.env.local`, or configuration files within the project root.
3. **Dependency State:** Tracking changes in lockfiles and manifests (`package-lock.json`, `go.mod`, `go.sum`, `requirements.txt`). Trace hashes tracked files rather than whole directory trees.

---

## ✅ Features & Roadmap

### Implemented (`v2.0.0` + Phase 2)
- [x] Project initialization (`trace init`) and `.traceignore` file filtering (with `**` recursive glob support)
- [x] File and recursive directory tracking (`trace track`) and content-addressed snapshots (`trace snap`)
- [x] Environment drift detection (`trace status`, `trace diff` with interactive TUI viewport)
- [x] Commit-to-commit CLI diffing (`trace diff <from> <to>`, `trace diff <from>..<to>`) and relative commit refs (`HEAD~1`, `HEAD^`)
- [x] Full subdirectory execution across config, object store, refs, and process detection
- [x] Commit history (`trace log`) and branching (`trace branch`, `trace checkout`)
- [x] File restoration with automatic backups, interactive TUI file selector, and `pre_restore`/`post_restore` hooks (`trace restore`)
- [x] Project-scoped process & TCP port detection (`trace status`) and process termination (`trace kill`)
- [x] Real-time TUI drift and process monitor (`trace watch`)
- [x] Secret-free schema/hash manifest export (`trace export`) and local verification (`trace verify`) for team sharing without exposing `.env` values or blobs

---

## 🚀 Installation & Usage

### Installation

```bash
git clone https://github.com/Shabari-K-S/trace.git
cd trace
go install ./cmd/trace
```

> [!NOTE]
> `go.mod` currently declares `module trace` (local module path), so `go install ./cmd/trace` is executed from a cloned checkout rather than `go install github.com/Shabari-K-S/trace/cmd/trace@latest`.

Alternatively, use the `Makefile`:
```bash
make build          # Builds binary to ./trace
make install        # Moves binary to $(GOPATH)/bin/trace
```

### Usage

```bash
# Initialize Trace in your project root
trace init

# Track files (automatically updates .trace/config.json)
trace track .env docker-compose.yml

# Capture a snapshot with a required commit message
trace snap "configure database connection and redis"

# Check status and drift
trace status
trace diff
```

When run in an interactive terminal, `trace diff` opens a scrollable TUI viewport; when piped or run non-interactively, it emits plain text.

---

## 📊 Realistic `trace diff` Example

```text
🔍 Comparing working environment with HEAD (a1b2c3d)

  + [FILE ADDED]    package-lock.json
  - [FILE REMOVED]  config/legacy.yml
  * [FILE MODIFIED] .env
  * [FILE MODIFIED] docker-compose.yml
  + [ENV ADDED]   REDIS_URL
  - [ENV REMOVED] LEGACY_API_KEY
  * [ENV CHANGED] DATABASE_URL
```

---

## 🛡️ Technical Architecture, Privacy & `.gitignore`

### Storage Model
- **Commit Metadata (`.trace/objects/commits/<hash>.json`)**: Stores `.env` variable **key names** alongside SHA-256 value hashes, as well as tracked file SHA-256 hashes and commit parent pointers. Diff, status, and log operations **never** print or expose secret values.
- **Blob Storage (`.trace/objects/blobs/<hash>`)**: Stores full raw snapshots of tracked files locally in content-addressable storage so `trace restore` can recover exact file contents.

### `.gitignore` Recommendation
Because `.trace/objects/blobs/` stores local file copies and `.trace/` may track `.env` secrets, **`.trace/` should be added to `.gitignore` by default** (and is already ignored in this repository's `.gitignore`).

### Use Cases & Workflows
- **Morning-After Debugging**: Run `trace status` or `trace diff` to inspect what changed in `.env` or config files since yesterday.
- **Environment Branching & Rollback**: Use `trace branch`, `trace checkout`, and `trace restore` to switch environments or roll back misconfigured states.
- **New Contributor**: After cloning a repository and copying `.env.example` -> `.env`, a developer initializes Trace locally (`trace init`, `trace track`, `trace snap`) to track ongoing local drift against their initial working setup.
- **Shared Team Configs**: Teams wishing to commit or share `.trace/` snapshots should track non-secret files only (`docker-compose.yml`, `.env.example`, lockfiles) and exclude `.env*` via `.traceignore`.

---

## 📚 Command Reference

| Command | Description |
| :--- | :--- |
| `trace init` | Initialize `.trace` directory, `config.json`, and default branch (`main`). |
| `trace track <path>...` | Add files or directories to tracked list in `config.json` (respecting `.traceignore`). |
| `trace snap <message>` | Capture a content-addressed snapshot with a mandatory commit message. |
| `trace status` | Show current branch, uncommitted file/env drift, and active project processes/ports. |
| `trace diff [ref \| <from> <to>]` | Compare working environment against a ref (`HEAD`, `HEAD~1`) or compare two commits (`a b` or `a..b`). |
| `trace log [-n <count>]` | View commit history from `HEAD`. |
| `trace watch [-i\|--interval <duration>]` | Real-time TUI monitoring drift, processes, and TCP ports (default `2s`; interactive process termination). |
| `trace kill <port\|pid>` | Terminate a process by TCP port or PID. |
| `trace restore [--commit <ref>] [--no-backup] [<file>...]` | Restore files from blobs (interactive file selector in TTY; creates `.backup.<ts>` by default). |
| `trace branch [name] [-d\|--delete]` | List branches, create and switch to a new branch, or delete a branch. |
| `trace checkout <ref>` | Switch branch or detach `HEAD` at a commit ref. |
| `trace export [-o\|--output <path>] [--commit <ref>] [--working]` | Export a secret-free manifest (`env_keys` + non-secret `file_hashes`) to `trace.manifest.json` or stdout (`-`). |
| `trace verify [<manifest>]` | Verify the local working environment against a shared `trace.manifest.json`. |
| `trace help [-h\|--help]` | Display help information. |
| `trace version [-v\|--version]` | Print CLI version (`trace version 2.0.0`). |

> [!NOTE]
> `trace branch <name>` creates and immediately switches to the new branch. `trace checkout <ref>` moves `HEAD` without overwriting working files until `trace restore` is run.

For full examples, flags, and end-to-end guides, see the documentation in [`docs/`](docs/):
- **[Command Reference](docs/commands.md)** — Detailed usage, flags, and examples for every command.
- **[Workflows & Configuration](docs/workflows.md)** — Morning-after debugging, branching/rollback, team manifest sharing, `.traceignore`, and restore hooks.

---

## 🗂️ What `.trace/` Creates

```text
.trace/
├── HEAD               # Current branch ref or detached commit hash
├── config.json        # Tracked files, default branch, restore options & hooks
├── logs/              # Log directory created on init (reserved)
├── objects/
│   ├── blobs/         # Content-addressed raw file snapshots
│   └── commits/       # JSON commit metadata (env key hashes & file hashes)
└── refs/
    └── heads/         # Branch pointers
```

Additionally, users can define optional `.traceignore` files and shell command hooks (`pre_restore`, `post_restore`) inside `config.json`.

---

## ⚙️ Prerequisites & License

- **Go Version**: `1.25.5` or higher (from `go.mod`).
- **Supported Platforms**: Linux, macOS, and Windows (note: optional restore hooks invoke `sh -c`).
- **License**: No `LICENSE` file is currently present in the repository.
