---
name: sbeads
description: Classic Beads in Go — lightweight SQLite-backed issue tracker and task coordinator for AI agents and developers. Use when managing tasks, breaking work into subtasks or bugs, coordinating multi-agent queues, tracking dependencies, or when the user mentions sbeads, bd, or issue tracking.
---

# sbeads Agent Skill

`sbeads` (binary `sbeads` or `bd`) is **Classic Beads in Go**: a local, fast, pure-Go SQLite task coordinator (`modernc.org/sqlite`, `CGO_ENABLED=0`). It uses WAL mode (`_journal_mode=WAL&_busy_timeout=5000`), explicit claim semantics, dependency edges, labels, comments, and project memories. No server, daemon, MCP, or external database required.

---

## When to Use `sbeads`

Use `sbeads` when:
- Breaking a complex user request or milestone into ordered subtasks.
- Coordinating work across multiple subagents (`worker`, `pnr`, `reviewer`) where tasks must be claimed, tracked, and closed.
- Managing bug backlogs or feature roadmaps locally without network or cloud issue trackers.
- Explicit task dependency tracking is required (e.g., Task B cannot start until Task A completes).

---

## Binary & Environment Setup

```bash
./build.sh --dev
# or directly:
go build -o sbeads ./cmd/bd

# Install binary (non-root: writable $HOME PATH dir, e.g. ~/.local/bin; root/fallback: /usr/local/bin/sbeads)
sbeads install                 # or: sbeads install --update (ELF-validated replace)
sudo sbeads install            # force /usr/local/bin/sbeads system install
sbeads uninstall               # removes resolved binary only; workspace data and skills stay

# Initialize a workspace (idempotent; creates .sbeads/, auth.key, .gitignore, AGENTS.md hints, bundled skill)
sbeads init
```

### Database Storage & Discovery
By default, `sbeads` stores issues in `.sbeads/sbeads.db` (creating `.sbeads/` automatically). Resolution order:
1. **`SBEADS_DIR`**: Explicit directory path containing `sbeads.db`.
2. **`SBEADS_DB`**: Explicit database file path.
3. **Repository-Scoped Ancestor Search**: Walks upwards from the current directory looking for `.sbeads/`, stopping at the git root. Outside a git repository only the current directory is checked. A `.sbeads/` above the git root is ignored.
4. **Default**: `<mainRoot>/.sbeads/sbeads.db` inside a repository (git worktrees share the main worktree database; a worktree-local `.sbeads/` overrides), otherwise `<cwd>/.sbeads/sbeads.db`.

When running concurrent subagents across unrelated directories or panes, export `SBEADS_DIR` or `SBEADS_DB`:
```bash
export SBEADS_DIR="/home/djs/project/sbeads/.sbeads"
# or
export SBEADS_DB="/home/djs/project/sbeads/.sbeads/sbeads.db"
```

---

## Priority Scale

`P0` highest urgency through `P4` backlog, default `P2`. Lower numeric value = more urgent. Lists, ready queues, and `prime` sort by priority ascending (`P0` first), then creation time.

| Value | Label | Meaning |
|---|---|---|
| `0` | `P0` | Critical / drop everything |
| `1` | `P1` | Urgent |
| `2` | `P2` | Default / normal |
| `3` | `P3` | Low |
| `4` | `P4` | Backlog / someday |

Values outside `0..4` are rejected on create/update (`priority must be between 0 and 4`).

---

## Agent Protocol & State Machine

```
[Init / Prime] (sbeads init && sbeads prime)
      │
      ▼
[Ready Queue] (sbeads ready)
      │
      ▼
[Claim Issue] (sbeads claim <id> --agent <name>)
      │  └─ If already claimed: Pick another ready issue
      ▼
[Execute Task]
      │
      ├── (if failed/aborted) ──> [Unclaim Issue] (sbeads unclaim <id>) ──> [Ready Queue]
      ▼
[Close Issue] (sbeads close <id>)
      │
      ▼
[Check Next Ready] (sbeads ready)
```

### Status Badge Lifecycle & Observability

| Badge | Status | Description | Action for LLM / Subagent |
|---|---|---|---|
| `[O]` | `OPEN` | Ready to be worked on; no unclosed parent dependencies. | Candidate to claim with `sbeads claim <id> --agent <name>`. |
| `[C]` | `CLAIMED` | Actively claimed by an agent or assignee (`[@agent]`). | Do not touch unless assigned to you. |
| `[B]` | `BLOCKED` | Blocked explicitly or waiting on unclosed parent tasks. | Do not attempt to claim; inspect blockers with `sbeads show <id>`. |
| `[X]` | `CLOSED` | Resolved / completed. | Finished work. |
| `[EPIC]` | *(type)* | Marker identifying a parent epic issue. | Inspect subtasks with `sbeads list --tree`. |

### Core Invariants
1. **Always Prime First**: Run `sbeads prime` at session start to load counts, top ready work, and project memories.
2. **Always Claim Before Execution**: Run `sbeads claim <id> --agent <agent-id>` before modifying code or performing work. If claiming fails, do not proceed.
3. **Context Inspection via Trees**: Run `sbeads list --tree` to understand hierarchical parent/child relationships (derived from `<parent>.<n>` IDs) and legacy epic dependencies.
4. **Unclaim on Abort or Failure**: Run `sbeads unclaim <id>` so another agent or master can reassign the work.
5. **Atomic Completion**: Only run `sbeads close <id>` after tests, linting, or verification pass.
6. **Dependencies Block Ready State**: When Task B depends on Task A (`dep add <TaskB> <TaskA>`), Task B will not appear in `sbeads ready` until Task A is closed.
7. **Record Durable Facts**: Store cross-session project knowledge with `sbeads remember`; retrieve with `sbeads recall`.

---

## CLI Recipes & Invocation Cheatsheet

### 1. Creating Issues
```bash
# Basic task creation (positional or short flag)
sbeads create "Implement user session timeout"
sbeads create -t "Implement user session timeout" -p 2

# Detailed task with priority, classification, labels
sbeads create \
  -t "Fix memory leak in buffer pool" \
  -y "bug" \
  -p 1 \
  --label backend --label perf \
  -d "Buffer slice retains old references causing GC retention"

# Custom project prefix (default auto-detects from git root or SBEADS_PREFIX)
sbeads create "Build core engine" --prefix godzilla

# Hierarchical child: ID becomes <parent-id>.1, .2, ... (max depth 3, non-blocking)
sbeads create -t "Parse config" --parent "$ROOT_ID"
# Note: --parent cannot be combined with --prefix

# Capture the generated Issue ID
ISSUE_ID=$(sbeads create "Draft API specification" --json | sed -n 's/.*"id":"\([^"]*\)".*/\1/p')
```

### 2. Checking Ready Issues
```bash
sbeads ready
# sbeads-k7a [OPEN] (P2/task) Draft API specification
# sbeads-3qt [OPEN] [EPIC] (P1/epic) Epic: Coordination Architecture

sbeads ready --label backend
sbeads ready --json
FIRST_READY=$(sbeads ready | awk '{print $1}' | head -n 1)
```

### 3. Inspecting Project Hierarchy & Lists
```bash
sbeads list --tree          # hierarchical tree (ID parent first, legacy epic deps fallback)
sbeads list                 # all open (unclosed) issues
sbeads list -a              # include closed
sbeads list --blocked       # only blocked
sbeads list --closed        # only closed
sbeads list --label bug     # filter by label
sbeads list --json
```

### 4. Claiming an Issue
```bash
sbeads claim "$ISSUE_ID" --agent "worker-agent"
sbeads claim --issue-id "$ISSUE_ID" --agent "worker-agent" --assignee "djs"
```

### 5. Unclaiming an Issue (Aborting / Releasing)
```bash
sbeads unclaim "$ISSUE_ID"
sbeads unclaim --issue-id "$ISSUE_ID"
```

### 6. Inspecting Issue Details
```bash
sbeads show "$ISSUE_ID"
# Issue: sbeads-k7a
# Parent: sbeads-3qt          (only for hierarchical children)
# Title: Draft API specification
# Type: task
# Priority: 2
# Status: OPEN [O]
# Labels: backend, perf
# Agent: @worker-agent
# Description: ...
# Comments: 1
# Children:                   (only when direct hierarchical children exist)
#   sbeads-k7a.1
# Blocked by:
#   sbeads-3qt: Epic: Coordination Architecture
# Blocks:
#   sbeads-b8x: Deploy service
```

### 7. Managing Dependencies
```bash
sbeads dep add "$CHILD_ISSUE_ID" "$PARENT_ISSUE_ID"
sbeads dep list "$CHILD_ISSUE_ID"
sbeads dep rm "$CHILD_ISSUE_ID" "$PARENT_ISSUE_ID"   # aliases: remove, del
```

### 8. Closing Completed Issues
```bash
sbeads close "$ISSUE_ID"
```

### 9. Deleting Issues (del / rm)
```bash
sbeads delete "$ISSUE_ID"
sbeads delete -f "$ISSUE_ID"    # cascade clear dependency edges and delete hierarchical descendants
```
Deleting an issue with hierarchical children is refused without `-f`; forced deletion recursively removes all descendants plus their labels/comments/dependency edges.

### 10. Labels, Comments, Memories
```bash
sbeads label add "$ISSUE_ID" bug
sbeads label list "$ISSUE_ID"
sbeads label rm "$ISSUE_ID" bug

sbeads comment add "$ISSUE_ID" "Blocked on schema change" --author alice
sbeads comments "$ISSUE_ID"

sbeads remember "always run go test -race ./..." --key workflow
sbeads recall workflow
sbeads recall
sbeads forget workflow
```

### 11. Prime, Doctor, Skill
```bash
sbeads prime                      # session briefing: counts, top ready, memories, hints
sbeads prime --json --limit 5

sbeads doctor                     # health checks incl. orphan/malformed hierarchy; exits non-zero on failures
sbeads doctor --fix               # sign legacy rows, fix auth.key perms, rewrite drifted export (never invents parents)

sbeads skill status               # bundled skill state (~/.agents/skills/sbeads)
sbeads skill install [--force]    # sync bundled skill; preserves user-modified copies unless --force
```

### 12. JSON Output
Most commands accept `--json` for machine-readable output (`create`, `update`, `list`, `ready`, `show`, `claim`, `unclaim`, `close`, `reopen`, `block`, `unblock`, `assign`, `delete`, `dep`, `export`, `import`, `prime`, `remember`, `recall`, `forget`, `label`, `comment`, `comments`, `doctor`, `skill`). List/ready commands return arrays; single-issue commands return objects; hierarchical children include optional `parent_id`.

---

## Output Parsing Patterns

### Extracting Issue IDs
Root issue IDs follow `<prefix>-<hash>` where the hash length adapts to database size (3 chars under 500 issues, growing up to 8). Hierarchical children append numeric dot segments `<parent>.<n>` up to 3 levels deep (for example `sbeads-abc.1.2`). Prefix lookup is supported: query exact ID `sbeads-abc` or short hash `abc`.

```regex
[a-z0-9_-]+-[0-9a-z]{3,8}(\.[1-9][0-9]*)*
```

- From `sbeads create`:
  ```bash
  ID=$(echo "$OUTPUT" | sed -n 's/.*Created issue: \([a-z0-9.-]*\).*/\1/p')
  ```

- From `sbeads ready`:
  ```bash
  ID=$(echo "$LINE" | awk '{print $1}')
  STATUS=$(echo "$LINE" | awk '{print $2}')
  ```

- From `sbeads show`:
  ```bash
  TITLE=$(echo "$SHOW_OUTPUT" | awk -F': ' '$1=="Title" {print $2}')
  STATUS=$(echo "$SHOW_OUTPUT" | awk -F': ' '$1=="Status" {print $2}')
  AGENT=$(echo "$SHOW_OUTPUT" | awk -F': ' '$1=="Agent" {print $2}')
  ```

---

## Dependency Coordination Patterns

### Pattern A: Linear Chain (Sequential Tasks)
```bash
ID1=$(sbeads create "Step 1: Database Migration" | awk '{print $3}')
ID2=$(sbeads create "Step 2: API Endpoints" | awk '{print $3}')
ID3=$(sbeads create "Step 3: Frontend Client" | awk '{print $3}')
sbeads dep add "$ID2" "$ID1"
sbeads dep add "$ID3" "$ID2"
```

### Pattern B: Fan-Out / Fan-In (Diamond Dependency)
```bash
SETUP=$(sbeads create "Setup baseline configuration" | awk '{print $3}')
TASK_A=$(sbeads create "Implement Backend Service" | awk '{print $3}')
TASK_B=$(sbeads create "Implement Worker Queue" | awk '{print $3}')
VERIFY=$(sbeads create "Run Integration Suite" | awk '{print $3}')
sbeads dep add "$TASK_A" "$SETUP"
sbeads dep add "$TASK_B" "$SETUP"
sbeads dep add "$VERIFY" "$TASK_A"
sbeads dep add "$VERIFY" "$TASK_B"
```

---

## Error Recovery & Conflict Handling

| Error Output | Root Cause | Recovery Strategy |
|---|---|---|
| `issue already claimed` | Another subagent claimed this issue first | Re-run `sbeads ready` and select the next available issue. |
| `issue already closed` | Task was already completed | Verify with `sbeads show <id>`. Move to next task. |
| `issue not found: <id>` | Invalid or mistyped Issue ID | Verify ID using `sbeads ready`. Do not fabricate IDs. |
| `cannot depend on self` | Same ID as child and parent | Child and parent must be distinct. |
| `dependency already exists` | Edge already exists | Safe to ignore; relationship is already established. |
| `--title is required` | Missing title | Provide `--title "<text>"` or positional title. |
| `priority must be between 0 and 4` | Out-of-range priority | Use `0..4` (`P0` critical … `P4` backlog). |
| `maximum hierarchy depth exceeded` | Creating a child below depth 3 | Maximum hierarchy is `<root>.1.1.1`; start a new root issue instead. |
| `parent issue not found` | `--parent` target does not exist | Use an existing issue ID or create the parent first. |
| `cannot combine --parent with --prefix` | Both flags passed to `create` | Pass only `--parent`: the child inherits the parent ID namespace. |
| `N hierarchical children exist` | Deleting a hierarchy parent without force | Use `sbeads delete -f <id>` to cascade descendants, or delete children first. |
| `schema version ... newer than supported` | Database created by newer binary | Upgrade `sbeads`, or pass `--ignore-schema-skew` / `SBEADS_IGNORE_SCHEMA_SKEW=1` if safe. |
| `tamper detected` | Out-of-band SQLite edit broke HMAC | Do not modify SQLite directly; run `sbeads doctor` and use CLI mutations. |

---

## Concurrency & Integrity Best Practices

1. **Leverage WAL Mode**: Short CLI calls keep lock hold times in milliseconds.
2. **Check-Then-Claim Is Atomic in Storage**: `sbeads claim` updates claim/blocked flags within a transaction. Exit code 0 means exclusive ownership.
3. **Abort Hygiene**: Release work immediately with `sbeads unclaim <id>` on failure or handoff.
4. **Never Edit SQLite Directly**: Rows are HMAC-SHA256 signed with `.sbeads/auth.key` (mode `0600`). Use CLI mutations and `export`/`import` JSONL for Git sync.
5. **Sync with Git**: `sbeads export` / `sbeads import` move issues (including hierarchical IDs), dependencies, and memories through `.sbeads/issues.jsonl`; `sbeads doctor` reports drift and orphaned/malformed hierarchy IDs.
