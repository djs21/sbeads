## Context

`sbeads` is a Go, pure-SQLite (`modernc.org/sqlite`, WAL), HMAC-signed issue tracker with Cobra DD-VSA CLI slices and a strict <400 LOC per file ceiling. Upstream `beads` (`gastownhall/beads`) moved to Dolt as source of truth, added adaptive hash IDs (3 → 8 chars), schema-version skew protection, and a much larger agent-memory surface.

`sbeads` today has: fixed 3-char IDs, priority `0..10` with "higher = more urgent" and default `0`, idempotent `ALTER TABLE` migrations without versioning, no explicit init/prime/remember/labels/comments/doctor, and README language that implies upstream parity ("standard beads search order"). We keep the "Classic Beads" core (SQLite WAL + JSONL + HMAC) and align the semantics/ergonomics that matter, without adopting Dolt/HTTP/MCP.

## Goals / Non-Goals

**Goals:**
- Make the "Classic Beads in Go" identity explicit and consistent in README, AGENTS.md chain, skills, and root help.
- Align priorities to `0..4` (P0 highest, default P2, lower = more urgent), matching upstream.
- Make schema upgrades safe: ordered migrations + skew guard + escape hatch.
- Grow hash ID length adaptively (3→8) with collision retry; keep legacy IDs resolvable.
- Ship lightweight agent workflow commands: `init`, `prime`, `remember`/`recall`/`forget`, labels, comments, consistent `--json`, `doctor`.
- Embed the `sbeads` skill in the binary and lazily sync it to `~/.agents/skills/sbeads` without checking the filesystem on every command.

**Non-Goals:**
- Dolt, branching/merge at DB level, HTTP backend/`bd serve`, MCP server, federation.
- Formulas/molecules/gates, external tracker integrations (GitHub/Jira/Linear).
- Hierarchical child IDs (`<prefix>-<hash>.1`) — separate future change.
- Changing the `.sbeads/` layout or the HMAC-based integrity contract.

## Decisions

### 1. Positioning lives in README, AGENTS.md, skills, and root help
- **README.md**: top tagline "Classic Beads in Go", new "Relationship to upstream beads" section (comparison table + non-goals), replace "standard beads search order" with an accurate sbeads-specific description, update priority/schema/ID docs.
- **AGENTS.md (root + children)**: bind the identity, priority semantics, schema guard, adaptive IDs, and new commands as durable contracts.
- **skills/sbeads/SKILL.md**: agent-facing positioning + new workflows.
- **cmd/bd/root.go**: root `Short`/`Long` description updated from "Minimal issue tracker".
- Alternative: dedicated `docs/architecture/classic-beads.md`. Rejected — README is the front door; docs/ is for research records.

### 2. Priority: P0-P4, default P2, lower = urgent
- Constants in `internal/types`: `PriorityMin=0`, `PriorityMax=4`, `PriorityDefault=2`.
- Domain validation returns `ErrInvalidPriority` outside `0..4` on create/update.
- Sorting: `ORDER BY priority ASC, created_at ASC, id ASC` (P0 first). `FormatOneLiner` keeps `(P<n>/<type>)`.
- Legacy rows `>4`: readable and displayed as-is; any write rejects out-of-range values (no silent remap, since old "higher = urgent" cannot be mapped losslessly).
- Alternative: keep `0..10` and only flip direction. Rejected — upstream parity and default-P2 expectations favor P0-P4.

### 3. Schema versioning: one integer version, ordered migration list
- New file `backend/storage_migrate.go` (<400 LOC) owning `schema_meta(key,value)` (stores `schema_version`) and `schema_migrations(version, applied_at)`.
- Migrations are an ordered Go slice of migration steps; baseline `v1` = current schema (issues, dependencies, indices, agent/assignee/mutation_hash columns). Future changes append `v2…`.
- On open: read DB version; if `dbVersion > knownVersion` → actionable error (`schema version mismatch: database is at vN, binary knows up to vM`) + hint to upgrade/rebuild or set `SBEADS_IGNORE_SCHEMA_SKEW=1` / `--ignore-schema-skew`.
- Alternative: `PRAGMA user_version`. Rejected — a table gives applied_at/audit and matches upstream semantics; still simple.
- `CreateTables` becomes a thin wrapper over the migration runner so existing callers/tests keep working.

### 4. Adaptive hash IDs: count-based length table + retry
- `internal/types` provides `HashLengthForCount(n int) int` with deterministic thresholds: 3 chars for small DBs (<500), then 4, 5, 6, 7, 8 as issue count grows.
- Generator accepts length; create path passes `storage.CountIssues()`; on unique-constraint collision retry (re-roll, and step up length after repeated collisions).
- Existing IDs are untouched: lookup by exact ID and prefix/suffix pattern continues to work since only generation changes.
- Alternative: random-length from the start. Rejected — deterministic, testable, and matches upstream's adaptive-ID model.

### 5. Quick wins as thin slices, no new dependencies
- `sbeads init`: calls migration runner, creates `.sbeads/`, `auth.key` (0600), `.gitignore` protection, AGENTS.md onboarding marker, then skill sync; flags `--prefix`, `--quiet`, `--json`; idempotent.
- `memories(key PRIMARY KEY, value, created_at, updated_at)` + commands `remember <key> [value]` (`--key` for single-word content), `recall [key]`, `forget <key>`; exported/imported as JSONL record type `memory`.
- `labels` (`issue_labels(issue_id,label)` PK pair) with `label add/rm/list`, `--label` on create/update/list, shown in `show`.
- `comments(id, issue_id, author, body, created_at)` with `comment add`, `comments <issue>`, count in `show`.
- Shared JSON layer in `cmd/bd/output.go`: one encoder helper; every command exposes `--json` with stable field names.
- `doctor [--fix] [--json]`: HMAC verify all issues, auth.key mode 0600, schema version/skew, orphan dependency edges, JSONL drift, skill sync status; `--fix` repairs safe items; non-zero exit on failure.

### 6. Bundled skill: embed from `skills/sbeads/` + lazy sync only when needed
- Single source of truth stays `skills/sbeads/SKILL.md`. Add `skills/embed.go` (package `skills`) with `//go:embed sbeads/SKILL.md` exposing content + SHA-256 hash (Go embed cannot reach parent dirs, so the package lives next to the asset).
- Sync triggers only: `sbeads init` and explicit `sbeads skill install [--force]` / `sbeads skill status [--json]`. **Never** in `PersistentPreRunE` or other commands.
- Sync algorithm for target `~/.agents/skills/sbeads/SKILL.md` (honor `SBEADS_SKILLS_DIR` for tests):
  - missing or empty directory → create dirs and write embedded skill; report.
  - exists and bytes identical → no write, no message.
  - exists and differs → **preserve** user copy, emit one-line stderr notice with `--force` hint; never overwrite implicitly.
- Skip-check marker: after a sync/verification, store embedded skill hash in `schema_meta` key `skill_sync_hash`. `init` skips filesystem reads/hashing when marker matches the embedded hash; re-checks only when hash changes or explicit skill command runs.
- Alternative: check on every CLI invocation. Rejected — unnecessary filesystem work and surprising side effects; user explicitly asked not to always probe the skills folder.

## Risks / Trade-offs

- **[Priority breaking change]** Existing scripts using priorities >4 or relying on "higher = urgent" break → document as **BREAKING** in README/AGENTS.md; legacy rows stay readable; reject only new writes.
- **[Schema guard false positives]** A DB touched by a future dev build blocks older binaries → escape hatch `SBEADS_IGNORE_SCHEMA_SKEW=1` and `--ignore-schema-skew` with warning; `doctor` reports versions.
- **[Migration runner regression]** Folding existing idempotent `ALTER TABLE` into migrations could break old DBs → baseline v1 detects existing tables/columns and is idempotent; tests cover fresh, legacy, and forward-migrated DBs.
- **[Adaptive ID growth]** Longer IDs may confuse scripts parsing IDs → IDs remain opaque tokens; document that IDs are not fixed width; existing lookups unaffected.
- **[Skill file drift]** User modifications silently overwritten → explicit overwrite only with `--force`; `doctor`/`skill status` show hash state.
- **[File ceiling]** New features could push slices past 400 LOC → each command gets its own file; split backend tables into separate files when needed.

## Migration Plan

1. Land positioning + priority changes (docs and domain/CLI together; breaking priority documented).
2. Land schema migration runner + skew guard (safe for existing DBs: baseline v1 adopts current schema).
3. Land adaptive IDs (generation-only change; no data rewrite).
4. Land quick-win commands and shared `--json`; extend JSONL export/import with memories.
5. Land bundled skill + lazy sync (embed from existing `skills/sbeads/SKILL.md`).
6. Closeout: E2E tests, DOX pass, LOC audit, `go test -race ./...`, `./build.sh --dev`, `openspec validate classic-beads-alignment`.

Rollback: each workstream is independently revertable; schema v1 is additive (new meta tables), priority change is code+docs only, adaptive IDs change generation only.

## Open Questions

- Should `doctor --fix` re-sign legacy rows missing `mutation_hash`, or only report them? (Default plan: report; re-sign only with explicit `--fix`.)
- Should `remember` memories be included in HMAC signing? (Default plan: no — memories are not issue rows; `doctor` reports counts, and JSONL export stays human-readable.)
- Exact growth thresholds for hash length: start with 3→<500, 4→<10k, 5→<200k, 6→<4M, 7→<80M, 8→above; tune via tests.
