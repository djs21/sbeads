# sbeads

`sbeads` is **Classic Beads in Go**: an ultra-lightweight, high-performance issue tracker and task coordinator for autonomous AI agents and software engineers. Built in pure Go on top of SQLite with Write-Ahead Logging (WAL), `sbeads` delivers zero-friction local task tracking, explicit dependency graphs, and atomic agent claim/close operations without external services, daemons, or servers.

---

## Relationship to Upstream Beads

`sbeads` follows the **Classic Beads** model — a single local SQLite database, simple Git-friendly JSONL export/import, and a compact CLI — rather than the newer Dolt-backed upstream stack.

| Area | `sbeads` (Classic Beads in Go) | Upstream `beads` |
|---|---|---|
| Storage | Pure-Go SQLite (`modernc.org/sqlite`), WAL, HMAC-signed rows | Dolt-backed database (`bd` CLI) |
| Sync | `export` / `import` over `.sbeads/issues.jsonl` | Dolt remotes / federation / tracker integrations |
| Binary | Single static Go binary, `CGO_ENABLED=0` | Go binary + external Dolt dependency |
| Priority | `P0` (critical) … `P4` (backlog), default `P2` | Same `P0`–`P4` scale, default `P2` |
| IDs | `<prefix>-<hash>` with adaptive hash length (3→8 chars); hierarchical children `<parent>.<n>` (max depth 3) | Adaptive hash IDs (3→8 chars) plus hierarchical child IDs |
| Schema | Versioned migrations with skew guard | Schema v45+, `BD_IGNORE_SCHEMA_SKEW` guard |
| Agent surface | Bundled skill, `prime`, issue-tracking CLI | Bundled skill, `prime`, MCP server, `bd serve` |

**Compatible concepts:** issue lifecycle (`open`/`claimed`/`blocked`/`closed`), dependency edges, hierarchical child IDs (`<parent>.<n>`), labels, comments, project memories, `prime`, `doctor`, `init`, and JSON output.

**Non-goals:** MCP server, HTTP server (`serve`), Dolt storage, formulas/gates, external tracker sync, and federation. `sbeads` stays small and dependency-light on purpose.

---

## Overview & Purpose

Modern autonomous agent swarms and multi-agent development workflows require structured, reliable task coordination:
- **Zero Overhead**: Single static binary with embedded SQLite storage. No server daemon, Docker container, or cloud service required.
- **Agent-First Coordination**: Explicit claim semantics (`sbeads claim`) prevent duplicate work across concurrent agent panes or subagents.
- **Dependency Graphs**: First-class parent/child issue dependencies (`sbeads dep add`) block dependent tasks until prerequisite tasks finish.
- **Fast Ready Queues**: Query unblocked, actionable issues instantly (`sbeads ready`) to drive autonomous loops.
- **Deterministic Storage**: Local SQLite database stored at `.sbeads/sbeads.db`. The containing `.sbeads/` directory is automatically created.
- **Project-Scoped Discovery**: Like git, `sbeads` scopes its search to the current repository. From a nested subdirectory it walks upwards only as far as the git root to find the nearest `.sbeads/` directory. Outside a git repository it never looks at parent directories, so an unrelated `.sbeads/` higher up can never hijack your database. Git worktrees of one repository share a single `.sbeads/` at the main working tree root; a `.sbeads/` inside a worktree root is a deliberate per-worktree override.

---

## Architecture & Storage

`sbeads` is architected into clean, modular layers:

```
sbeads/
├── cmd/bd/           # CLI entrypoint, command slices, flag parsing, output formatting
├── internal/
│   ├── types/        # Core data models (Issue, Memory, Comment) and adaptive ID generation
│   ├── domain/       # Business logic, state transitions, validation, and domain errors
│   └── skill/        # Bundled skill discovery and lazy sync into ~/.agents/skills/sbeads
├── skills/           # Embedded skill assets (//go:embed sbeads/SKILL.md)
└── backend/          # SQLite WAL storage engine, schema migrations, integrity and queries
```

### Storage Engine: Pure-Go SQLite in WAL Mode
- **Database Location (`.sbeads/sbeads.db`)**: By default, issues and dependencies are stored in `.sbeads/sbeads.db`. Both `NewStorage` and `CreateTables` automatically invoke `os.MkdirAll` to create `.sbeads/` (with permissions `0755`) if it does not exist.
- **Pure-Go Architecture (`CGO_ENABLED=0`)**: Backed by `modernc.org/sqlite`, `sbeads` requires zero C toolchains (`gcc`, `clang`, or `musl`) and compiles into 100% static, cross-platform standalone binaries for Linux, macOS, and Windows.
- **Ancestor Discovery (repository-scoped)**: When executed from a nested subdirectory of a git repository, `sbeads` searches upwards only as far as the git root, resolving to `<foundDir>/sbeads.db`. A `.sbeads/` directory above the git root is never used, and outside a git repository the search is limited to the current working directory. From a git worktree, the search covers the worktree itself and then falls back to the shared `.sbeads/` at the main working tree root, so every worktree of a repository sees one database.
- **WAL Mode (`_journal_mode=WAL&_busy_timeout=5000`)**: Connections open SQLite with Write-Ahead Logging and a 5,000ms busy timeout enabled. This allows concurrent readers, non-blocking reads while writes occur, and graceful lock acquisition, making it robust for concurrent agent swarms and subagents.
- **Versioned Schema & Skew Guard**: Schema changes run through numbered migrations tracked in `schema_meta` and `schema_migrations`. The current schema version is `2`. Opening a database created by a newer binary fails fast with a clear message; pass `--ignore-schema-skew` (or set `SBEADS_IGNORE_SCHEMA_SKEW=1`) to override.
- **Adaptive Hash IDs**: New root IDs use a short hash whose length grows with database size — 3 characters under 500 issues, then 4/5/6/7/8 at 500 / 10k / 200k / 4M / 80M issues. Collision retries step the hash length up. Existing IDs stay resolvable unchanged.
- **Hierarchical Child IDs**: `create --parent <issue-id>` allocates `<parent>.<n>` (`.1`, `.2`, ...) up to three levels below a root (`<root>.1.1.1`). Hierarchy is derived from the ID, non-blocking, independent of dependency edges, and needs no schema or JSONL format change; `--parent` cannot be combined with `--prefix`.
- **Row Integrity**: Every issue row is signed with HMAC-SHA256 using `.sbeads/auth.key` (mode `0600`). Out-of-band edits to SQLite are rejected on read, and `sbeads doctor` verifies and (with `--fix`) signs legacy rows.

### Data Schema

#### `issues`
| Field | SQLite Type | Description |
|---|---|---|
| `id` | `TEXT PRIMARY KEY` | Unique ID: root `<prefix>-<hash>` (adaptive 3–8 character Base36 hash; default prefix auto-detected from active git repository, persisted at `init`, or overridden by `--prefix`) or hierarchical child `<parent>.<n>` (max depth 3) |
| `title` | `TEXT NOT NULL` | Short title or summary of the task |
| `issue_type` | `TEXT NOT NULL` | Type classification (e.g. `bug`, `feature`, `task`) |
| `priority` | `INTEGER NOT NULL` | Priority level `0..4` (`0` = P0 critical … `4` = P4 backlog; default `2`; lower value = more urgent) |
| `description`| `TEXT` | Detailed problem description, criteria, or agent brief |
| `is_blocked` | `INTEGER DEFAULT 0`| Blocked state: `0` = unblocked / ready, `1` = blocked or in-progress |
| `is_closed`  | `INTEGER DEFAULT 0`| Lifecycle status: `0` = open, `1` = closed |
| `is_claimed` | `INTEGER DEFAULT 0`| Claim status: `0` = unclaimed, `1` = claimed by an agent |
| `agent`      | `TEXT`             | Name or identifier of claiming agent (e.g. `@worker-1`) |
| `assignee`   | `TEXT`             | Optional assignee username or role |
| `created_at` | `TEXT NOT NULL` | RFC3339 timestamp of creation |
| `updated_at` | `TEXT NOT NULL` | RFC3339 timestamp of last update |

#### `dependencies`
| Field | SQLite Type | Description |
|---|---|---|
| `child_id` | `TEXT NOT NULL` | ID of the dependent child issue |
| `parent_id` | `TEXT NOT NULL` | ID of the prerequisite parent issue |

*Primary Key:* `(child_id, parent_id)`  
*Semantics:* Child issue depends on parent issue (`child -> parent`). The parent issue must be completed before the child can proceed.

#### `memories`
Project-level facts stored as key/value pairs (`key` primary key, `value`, `created_at`, `updated_at`). Managed with `sbeads remember` / `recall` / `forget` and carried through JSONL sync as `record_type: "memory"` records.

#### `issue_labels`
Many-to-many labels attached to issues (`issue_id`, `label`, composite primary key). Removed automatically when an issue is deleted.

#### `comments`
Issue discussion entries (`id`, `issue_id`, `author`, `body`, `created_at`). Removed automatically when an issue is deleted.

#### `schema_meta` & `schema_migrations`
Metadata key/value store (active `prefix`, `skill_sync_hash`) plus applied migration versions and timestamps.

---

## Status Badges & Observability

`sbeads` provides high-density observability badges designed for quick visual scanning by engineers and precise parsing by autonomous AI agents.

### Status Badge Indicators

| Badge | Status | Description |
|---|---|---|
| `[O]` | `OPEN` | Ready to be worked on; unblocked with no unclosed parent dependencies. |
| `[C]` | `CLAIMED` | Actively claimed and being executed by an agent or assignee (`[@agent]`). |
| `[B]` | `BLOCKED` | Blocked explicitly (`is_blocked = 1`) or waiting on unclosed parent dependencies. |
| `[X]` | `CLOSED` | Task has been successfully resolved or closed (`is_closed = 1`). |
| `[EPIC]` | *(type)* | Marker tag identifying parent epic issues containing subtasks. |

### Status Computation Precedence

The effective status of an issue is dynamically computed from its flags and dependency tree:
1. **`CLOSED` (`[X]`)**: `is_closed != 0`
2. **`BLOCKED` (`[B]`)**: `is_blocked != 0` OR any prerequisite parent dependency is unclosed.
3. **`CLAIMED` (`[C]`)**: `is_claimed != 0`
4. **`OPEN` (`[O]`)**: Default state when open, unclaimed, and unblocked.

---

## Installation & Build

### Prerequisites
- Go 1.27+ (or Go 1.21+)
- Zero external C toolchains or GCC required (100% pure-Go SQLite via `modernc.org/sqlite`, fully static binaries)

### Build from Source

```bash
# Clone the repository
git clone https://github.com/djs21/sbeads.git
cd sbeads

# Build using build script
./build.sh --dev     # Development binary with git commit
./build.sh --prod    # Production stripped binary with git tag

# Or build directly with go
go build -o sbeads ./cmd/bd

# Verify installation
./sbeads version
```

### Install (`install` / `uninstall`)
Install, update, or remove the binary with `firepro`-style safety. When run as a normal user, `sbeads install` scans `PATH` for a writable directory under `$HOME` — preferring `$HOME/.local/bin`, then `$HOME/bin`, then the first writable `PATH` entry under `$HOME` — and installs there without root. If no usable `$HOME` `PATH` directory exists (or when run as root), it falls back to `/usr/local/bin/sbeads`, which requires root.

```bash
sbeads install                 # non-root: install into a writable $HOME PATH dir (e.g. ~/.local/bin/sbeads)
sudo sbeads install            # root: install to /usr/local/bin/sbeads (0755)
sbeads install --update        # validate ELF candidate, then atomically replace the resolved target
sbeads uninstall               # remove the resolved binary (workspace data preserved)
```

- Target resolution: non-root picks the first usable `$HOME` `PATH` directory in precedence order `~/.local/bin`, `~/bin`, then other `PATH` entries under `$HOME`; entries outside `$HOME` are ignored. Missing conventional `~/.local/bin`/`~/bin` entries listed on `PATH` are created. Root always targets `/usr/local/bin/sbeads`.
- Root is required only when the resolved target is `/usr/local/bin/sbeads` (`must run as root (use sudo)`). `uninstall` uses the same resolution; if only a system binary exists, non-root uninstall reports the `sudo` requirement.
- `install` is idempotent: if the running binary is already the target file (same inode), it reports `unchanged` without writing.
- `install --update` rejects non-regular, sub-1024-byte, or non-ELF candidates and refuses to replace the active target with itself before any write.
- Copying uses a temporary file in the destination directory plus atomic rename, so replacing a running binary is safe.
- `install`/`uninstall` never open the database or touch `.sbeads/`, `.gitignore`, `AGENTS.md`, or `~/.agents/skills/sbeads`. There is no systemd unit, config file, or service lifecycle.
- Both commands support `--json` (`status`, `target`, `version`).

Alternatively install into `$GOPATH/bin`:
```bash
go install ./cmd/bd
# Binary will be named 'bd' in $GOPATH/bin
```

---

## Configuration & Database Discovery

`sbeads` resolves its database path using this discovery order:

1. **`SBEADS_DIR`**: If set, `sbeads` uses this directory (appending `sbeads.db`) or uses the direct path if pointing directly to a `.db` file.
2. **`SBEADS_DB`**: If set, `sbeads` uses this database file path directly (or appends `sbeads.db` if pointing to a directory).
3. **Ancestor Search (repository-scoped)**: Walks upwards from the current working directory looking for a directory named `.sbeads`, but stops at the git root. A `.sbeads/` above the git root is ignored. Outside a git repository there is no upward walk at all — only the current directory is checked. From a git worktree this covers the worktree first (a worktree-local `.sbeads/` wins) before falling back to the main working tree root.
4. **Default**: With no `.sbeads` found, creates one at the main working tree root when inside a repository — for a git worktree that is the main repository root, so all worktrees share one database (`<mainRoot>/.sbeads/sbeads.db`) — otherwise in the current working directory.

### Examples

```bash
# 1. Default / Ancestor discovery (stops at the git root; nowhere to look outside a repo)
cd /my/project/nested/subpkg
sbeads ready  # automatically finds /my/project/.sbeads/sbeads.db (same git repository)

# 2. Directory override using SBEADS_DIR
export SBEADS_DIR="/var/tmp/sbeads-storage"
sbeads ready  # uses /var/tmp/sbeads-storage/sbeads.db

# 3. Direct DB file override using SBEADS_DB
export SBEADS_DB="/shared/path/swarm.db"
sbeads ready  # uses /shared/path/swarm.db directly
```

---

## CLI Command Reference

All subcommands support both explicit flags and positional shorthand where intuitive. Invoking `sbeads` without arguments or with `--help` dynamically displays the full list of available subcommands, flags, and descriptions.

### 1. `create`
Creates a new issue in the tracker.

```bash
sbeads create [flags] [title]
```

**Options & Flags:**
- `-t`, `--title <string>`: Issue title (required if positional title omitted).
- `-y`, `--type`, `--issue-type <string>`: Type category (e.g. `bug`, `feature`, `task`). Default: `task`.
- `-p`, `--priority <int>`: Priority level `0..4` (`P0` critical … `P4` backlog; default: `2`). Values outside `0..4` are rejected.
- `--label <string>`: Attach a label (repeatable).
- `--json`: Output the created issue as JSON.
- `-d`, `--description <string>`: Detailed issue description or specification.
- `-b`, `--blocked <0|1>`: Explicit blocked flag (`0` = unblocked, `1` = blocked). Default: `0`.
- `--prefix <string>`: Custom issue ID prefix (defaults to active git project name, SBEADS_PREFIX, persisted `init` prefix, or `sbeads`). Cannot be combined with `--parent`.
- `--parent <issue-id>`: Create a non-blocking hierarchical child with ID `<parent>.<n>` (max depth 3 below root). The parent must exist; sibling suffix allocation counts direct children only.
- `-h`, `--help`: Help for create command.

**Positional Shorthand:**
If `--title` is omitted, the first positional argument is treated as the title.

**Examples:**
```bash
# Positional title
sbeads create "Fix database reconnection timeout"

# Short flags specification
sbeads create -t "Implement user auth token revocation" -y "feature" -p 2 -d "Tokens must be immediately invalidated"

# Full flag specification
sbeads create \
  --title "Implement user auth token revocation" \
  --issue-type "feature" \
  --priority 2 \
  --description "Tokens must be immediately invalidated in SQLite cache upon logout"

# Creating a pre-blocked task
sbeads create "Deploy to staging" -b 1

# Creating an issue with custom project prefix
sbeads create "Design storage engine" --prefix godzilla

# Creating a hierarchical child (ID becomes <parent-id>.1, .2, ...)
sbeads create "Write parser" --parent sbeads-k7a
```

**Output:**
```
Created issue: sbeads-k7a (Fix database reconnection timeout)
```

---

### 2. `ready`
Lists all actionable issues that are ready to be claimed or worked on (unblocked, unclaimed, and unclosed). Outputs a standardized one-liner format with status badges, priority tag `(P<pri>/<type>)`, and optional `[EPIC]` tag.

```bash
sbeads ready
```

**Options & Flags:**
None.

**Output Format:**
```
<id> [<STATUS>] <[EPIC]> (P<priority>/<type>) <title> <[@agent]>
```

**Examples:**
```bash
sbeads ready
```

**Output:**
```
sbeads-k7a [OPEN] (P2/bug) Fix database reconnection timeout
sbeads-3qt [OPEN] [EPIC] (P1/epic) Epic: Status Badges, Observability, and Coordination Lifecycle
```
If no issues are ready:
```
No ready issues
```

---

### 3. `list`
Lists issues with comprehensive filtering and hierarchical tree visualization.

```bash
sbeads list [flags]
```

**Options & Flags:**
- `-a`, `--all`: Show all issues (including closed).
- `-b`, `--blocked`: Show only blocked issues (explicitly blocked or waiting on unclosed parent dependencies).
- `-c`, `--closed`: Show only closed issues.
- `-t`, `--tree`: Show hierarchical tree view: issues nest under their hierarchical parent regardless of issue type; issues without a hierarchical parent still nest under a dependency-linked epic. Children of filtered-out parents appear as roots.
- `--json`: Output in machine-readable JSON format.
- `-h`, `--help`: Help for list command.

**Default Behavior:**
When run without filter flags (`-a`, `-b`, `-c`), `sbeads list` displays all unclosed issues (`is_closed == 0`).

**Examples:**
```bash
# Default: list unclosed issues
sbeads list

# Hierarchical dependency tree view
sbeads list --tree

# List all issues including completed/closed
sbeads list -a

# Filter only blocked issues
sbeads list --blocked

# Filter only closed issues
sbeads list --closed

# Machine-readable JSON output
sbeads list --json
sbeads list --label bug
sbeads ready --label bug --json
```

**Output (Flat):**
```
sbeads-k7a [OPEN] (P2/bug) Fix database reconnection timeout
sbeads-4z9 [CLAIMED] (P2/feature) Implement user auth token revocation [@worker-1]
sbeads-b8x [BLOCKED] (P1/task) Deploy authentication service
```

**Output (Tree `--tree`):**
```
sbeads-3qt [OPEN] [EPIC] (P1/epic) Epic: Status Badges, Observability, and Coordination Lifecycle
  ├── sbeads-k7a [OPEN] (P2/bug) Fix database reconnection timeout
  └── sbeads-b8x [BLOCKED] (P1/task) Deploy authentication service
```

---

### 4. `claim`
Claims an issue for an agent or developer. Sets `is_claimed = 1` and `is_blocked = 1` to prevent race conditions and concurrent double-claims across agent panes.

```bash
sbeads claim [flags] [issue-id]
```

**Options & Flags:**
- `-i`, `--issue-id <string>`: Issue ID to claim (required if positional ID omitted).
- `-m`, `--agent <string>`: Name or identifier of claiming agent (default: `"me"`).
- `-a`, `--assignee <string>`: Assignee username or role.
- `-h`, `--help`: Help for claim command.

**Validation & Error Conditions:**
- Fails if the issue is already claimed (`issue already claimed`).
- Fails if the issue does not exist (`issue not found`).

**Examples:**
```bash
# Claim using positional ID (or short hash) with agent identifier
sbeads claim sbeads-k7a --agent worker-1

# Positional claim with default agent ("me")
sbeads claim sbeads-k7a

# Claim with explicit flags
sbeads claim --issue-id sbeads-k7a --agent worker-1 --assignee djs
```

**Output:**
```
Claimed issue: sbeads-k7a (Fix database reconnection timeout) by worker-1
```

---

### 5. `unclaim`
Releases a previous claim on an issue. Clears the assigned agent and assignee, resets `is_claimed = 0`, and unblocks the issue (`is_blocked = 0`) unless it remains blocked by unclosed parent dependencies.

```bash
sbeads unclaim [flags] [issue-id]
```

**Options & Flags:**
- `-i`, `--issue-id <string>`: Issue ID to unclaim (required if positional ID omitted).
- `-h`, `--help`: Help for unclaim command.

**Validation & Error Conditions:**
- Fails if the issue does not exist (`issue not found`).

**Examples:**
```bash
# Positional issue ID
sbeads unclaim sbeads-k7a

# Flag-based
sbeads unclaim --issue-id sbeads-k7a
```

**Output:**
```
Unclaimed issue: sbeads-k7a (Fix database reconnection timeout)
```

---

### 6. `close`
Marks an open issue as resolved/closed (`is_closed = 1`).

```bash
sbeads close [flags] [issue-id]
```

**Options & Flags:**
- `-i`, `--issue-id <string>`: Issue ID to close (required if positional ID omitted).

**Validation & Error Conditions:**
- Fails if the issue is already closed (`issue already closed`).
- Fails if the issue does not exist (`issue not found`).

**Examples:**
```bash
# Positional issue ID
sbeads close sbeads-k7a

# Flag-based
sbeads close --issue-id sbeads-k7a
```

**Output:**
```
Closed issue: sbeads-k7a (Fix database reconnection timeout)
```

---

### 7. `show`
Displays full details, computed lifecycle status, agent metadata, hierarchy metadata (`Parent:` and `Children:` when present), and bidirectional dependency relationships (`Blocked by:` and `Blocks:`) for a specific issue.

```bash
sbeads show [flags] [issue-id]
```

**Options & Flags:**
- `-i`, `--issue-id <string>`: Issue ID to display (required if positional ID omitted).

**Examples:**
```bash
sbeads show sbeads-k7a
```

**Output:**
```
Issue: sbeads-k7a
Parent: sbeads-3qt
Title: Fix database reconnection timeout
Type: bug
Priority: 2
Labels: bug, backend
Comments: 1
Children:
  sbeads-k7a.1
Status: OPEN [O]
Agent: @worker-1
Description: Tokens must be immediately invalidated in SQLite cache upon logout
Blocked by:
  sbeads-3qt: Epic: Status Badges, Observability, and Coordination Lifecycle
Blocks:
  sbeads-b8x: Deploy authentication service
```

---

### 8. `dep` (Dependencies)
Manage dependency edges between issues.

#### `dep add`
Defines that a child issue depends on a parent issue (`child -> parent`). The child task cannot be started until the parent task is finished.

```bash
sbeads dep add [flags] [child-id] [parent-id]
```

**Options & Flags:**
- `--child <string>`: Child issue ID.
- `--parent <string>`: Parent issue ID.

**Validation & Error Conditions:**
- Self-dependency is disallowed: `child == parent` returns error `cannot depend on self`.
- Duplicate dependencies return error `dependency already exists`.

**Examples:**
```bash
# Using positional arguments (child parent)
sbeads dep add issue-child-id issue-parent-id

# Using flags
sbeads dep add --child issue-child-id --parent issue-parent-id
```

**Output:**
```
Added dependency: issue-child-id -> issue-parent-id
```

#### `dep list`
Lists all parent issues that a given issue depends on.

```bash
sbeads dep list [flags] [issue-id]
```

**Options & Flags:**
- `--issue-id <string>`: Issue ID to inspect (required if positional ID omitted).

**Examples:**
```bash
sbeads dep list issue-child-id
```

**Output:**
```
  issue-parent-id-1
  issue-parent-id-2
```
If no dependencies exist:
```
No dependencies
```

#### `dep rm` (aliases: `remove`, `del`)
Removes a dependency relationship between a child issue and a parent issue.

```bash
sbeads dep rm [flags] [child-id] [parent-id]
# Or using aliases:
sbeads dep remove [child-id] [parent-id]
sbeads dep del [child-id] [parent-id]
```

**Options & Flags:**
- `--child <string>`: Child issue ID.
- `--parent <string>`: Parent issue ID.

**Validation & Error Conditions:**
- Returns error `dependency not found` if the relation does not exist.

---

### 9. `delete` (aliases: `rm`, `del`)
Permanently deletes an issue from the tracker.

```bash
sbeads delete [flags] [issue-id]
# Or using aliases:
sbeads rm [issue-id]
sbeads del [issue-id]
```

**Options & Flags:**
- `--id <string>`: Issue ID to delete (required if positional ID omitted).
- `-f`, `--force`: Force delete and cascade remove related dependency edges and all hierarchical descendants.
- `-c`, `--cascade`: Alias for `--force`.
- `-h`, `--help`: Help for delete command.

**Validation & Safety Guards:**
- Refuses deletion if active issues depend on this issue (`cannot delete issue <id>: X issues depend on it`), preventing broken dependency graphs.
- Refuses deletion if the issue has hierarchical children (`cannot delete issue <id>: N hierarchical children exist`), preventing orphaned child IDs.
- To override safety guards and clear dependency edges plus recursively delete hierarchical descendants (with their labels and comments), pass `--force` or `-f`. Leaf deletes are unaffected.

**Examples:**
```bash
# Delete issue by positional ID
sbeads rm sbeads-k7a

# Force delete with cascade
sbeads del -f sbeads-k7a
```

**Output:**
```
Deleted issue: sbeads-k7a
```

---

### 10. `update`
Updates mutable fields of an issue ad-hoc.

```bash
sbeads update [flags] [issue-id]
```

**Options & Flags:**
- `-t`, `--title <string>`: New title.
- `-y`, `--type`, `--issue-type <string>`: New issue type.
- `-p`, `--priority <int>`: New priority level `0..4`.
- `--label <string>`: Attach a label (repeatable).
- `--json`: Output the updated issue as JSON.
- `-d`, `--description <string>`: New description.
- `-b`, `--blocked <0|1>`: Set blocked state.

---

### 11. `reopen`
Reopens an issue that was previously closed (`is_closed = 0`).

```bash
sbeads reopen [issue-id]
```

---

### 12. `block` & `unblock`
Manually mark issues as blocked or unblocked without altering dependency edges.

```bash
sbeads block [issue-id]
sbeads unblock [issue-id]
```

---

### 13. `assign`
Assigns an issue to a user or agent without unclaiming.

```bash
sbeads assign [issue-id] --assignee <user> --agent <agent-name>
```

---

### 14. `export` & `import` (Remote Sync)
Exports and imports tasks, dependencies, and project memories to/from a merge-friendly line-by-line JSONL file (`.sbeads/issues.jsonl`) for Git collaboration. Memories are serialized as records with `"record_type": "memory"`; unknown record types are skipped safely.

```bash
# Export local SQLite database to JSONL
sbeads export [-o .sbeads/issues.jsonl]

# Import JSONL into local SQLite database
sbeads import [-i .sbeads/issues.jsonl]
# Or using alias:
sbeads sync
```

---

### 15. `version`
Prints the application version string.

```bash
sbeads version
```

**Output:**
```
sbeads version dev-8fe518a
```

---

### 16. `init`
Initializes the workspace idempotently: creates `.sbeads/`, the database, `auth.key` (mode `0600`), `.gitignore` entries, `AGENTS.md` onboarding hints, and lazily syncs the bundled skill to `~/.agents/skills/sbeads`.

```bash
sbeads init [--prefix <prefix>] [--quiet] [--json]
```

---

### 17. `prime`
Prints a compact startup briefing for agents: status counts, top ready issues, project memories, and workflow hints.

```bash
sbeads prime [--limit 5] [--json]
```

---

### 18. `remember`, `recall`, `forget` (Project Memories)
Stores durable project facts that agents should know across sessions.

```bash
sbeads remember <value> --key <key>     # or positional shorthand
sbeads recall <key>                     # value only
sbeads recall                           # all memories (or --json)
sbeads forget <key>
```

---

### 19. `label`
Attaches, removes, and lists labels on issues. Labels can also be set via `create --label` / `update --label` and filtered via `list --label` / `ready --label`.

```bash
sbeads label add <issue-id> <label>
sbeads label rm <issue-id> <label>
sbeads label list <issue-id>
```

---

### 20. `comment`, `comments`
Adds and lists issue comments. `show` displays the comment count.

```bash
sbeads comment add <issue-id> <body> [--author <name>]
sbeads comments <issue-id> [--json]
```

---

### 21. `doctor`
Checks workspace health and exits non-zero when a failure is found: `auth.key` permissions, HMAC signatures, schema version/skew, orphan dependencies, orphaned or malformed hierarchical IDs, `.sbeads/issues.jsonl` drift, and bundled skill sync status.

```bash
sbeads doctor [--fix] [--json]
```

Safe repairs with `--fix`: sign legacy unsigned rows, enforce `auth.key` mode `0600`, and rewrite a drifted JSONL export. `--fix` does not invent missing hierarchy parents or rewrite IDs.

---

### 22. `skill`
Inspects or installs the bundled `sbeads` agent skill into `~/.agents/skills/sbeads`. Sync runs lazily on `init` and `skill` commands only — ordinary commands never touch the skills directory. User-modified copies are preserved; use `--force` to overwrite.

```bash
sbeads skill status [--json]
sbeads skill install [--force] [--json]
```

---

### 23. `install` & `uninstall`
Installs or removes the sbeads binary. Non-root installs target a writable `PATH` directory under `$HOME` (preferring `~/.local/bin`, then `~/bin`, then other writable `PATH` entries under `$HOME`); root installs and the fallback use `/usr/local/bin/sbeads`. Root is required only for the `/usr/local/bin/sbeads` target (`must run as root (use sudo)`). Workspace data and installed skills are never modified.

```bash
sbeads install [--update] [--json]        # user PATH dir when available
sudo sbeads install [--update] [--json]   # /usr/local/bin/sbeads
sbeads uninstall [--json]
```

---

### JSON Output

All mutating and query commands accept `--json` for machine-readable output with consistent issue fields (`id`, optional `parent_id`, `title`, `issue_type`, `priority`, `status`, `labels`, `comment_count`, timestamps). List and ready commands return arrays; single-issue commands return objects. `install`/`uninstall` return `{status, target, version}`; `init`, `doctor`, `prime`, and `skill` return their own structured objects.

---

## Concrete Workflow Examples

### Workflow 1: Feature Decomposition & Dependency Tracking
Break down an architectural milestone into dependent subtasks:

```bash
# 1. Create parent prerequisite task (Database Schema)
PARENT_ID=$(sbeads create "Design SQLite WAL migration schema" --issue-type feature --priority 3 | awk '{print $3}')

# 2. Create child dependent task (Service Logic)
CHILD_ID=$(sbeads create "Implement storage service layer" --issue-type feature --priority 2 | awk '{print $3}')

# 3. Create integration testing task
TEST_ID=$(sbeads create "Write end-to-end integration tests" --issue-type task --priority 1 | awk '{print $3}')

# 4. Link dependencies:
# - Service logic depends on Schema
sbeads dep add "$CHILD_ID" "$PARENT_ID"

# - Tests depend on Service logic
sbeads dep add "$TEST_ID" "$CHILD_ID"

# 5. Check dependencies for integration tests
sbeads dep list "$TEST_ID"

# 6. Inspect overall dependency tree hierarchy
sbeads list --tree
```

### Workflow 2: Autonomous Agent Task Triage & Claim Cycle
An autonomous agent loop picking, executing, or releasing tasks:

```bash
# Step 1: Scan for ready tasks
sbeads ready
# Output:
# sbeads-k7a [OPEN] (P2/task) Fix database reconnection timeout

# Step 2: Agent selects the top ready issue and claims it
ISSUE_ID="sbeads-k7a"
sbeads claim "$ISSUE_ID" --agent "worker-pnr-1"

# Step 3: Inspect detailed requirements and blockers
sbeads show "$ISSUE_ID"

# Step 4a: [If task execution succeeds]
# Run tests and verification, then close:
sbeads close "$ISSUE_ID"

# Step 4b: [If task must be aborted or handed off]
# Release claim so other agents can pick it up:
sbeads unclaim "$ISSUE_ID"

# Step 5: Query next ready work item
sbeads ready
```

---

## Running Tests

Run the full Go test suite across all layers:

```bash
# Run all unit and integration tests
go test -v ./...

# Run tests with race detection enabled
go test -race -v ./...

# Run targeted CLI routing tests
go test -v ./cmd/bd/...
```

All tests pass using SQLite in-memory and temporary directory files with clean tear-down.

---

## License

MIT License. See LICENSE for details.
