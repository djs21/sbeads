# DOX framework

- DOX is highly performant AGENTS.md hierarchy installed here
- Agent must follow DOX instructions across any edits

## Core Contract

- AGENTS.md files are binding work contracts for their subtrees
- Work products, source materials, instructions, records, assets, and durable docs must stay understandable from the nearest applicable AGENTS.md plus every parent AGENTS.md above it

## Read Before Editing

1. Read the root AGENTS.md
2. Identify every file or folder you expect to touch
3. Walk from the repository root to each target path
4. Read every AGENTS.md found along each route
5. If a parent AGENTS.md lists a child AGENTS.md whose scope contains the path, read that child and continue from there
6. Use the nearest AGENTS.md as the local contract and parent docs for repo-wide rules
7. If docs conflict, the closer doc controls local work details, but no child doc may weaken DOX

Do not rely on memory. Re-read the applicable DOX chain in the current session before editing.

## Update After Editing

Every meaningful change requires a DOX pass before the task is done.

Update the closest owning AGENTS.md when a change affects:

- purpose, scope, ownership, or responsibilities
- durable structure, contracts, workflows, or operating rules
- required inputs, outputs, permissions, constraints, side effects, or artifacts
- user preferences about behavior, communication, process, organization, or quality
- AGENTS.md creation, deletion, move, rename, or index contents

Update parent docs when parent-level structure, ownership, workflow, or child index changes. Update child docs when parent changes alter local rules. Remove stale or contradictory text immediately. Small edits that do not change behavior or contracts may leave docs unchanged, but the DOX pass still must happen.

## Hierarchy

- Root AGENTS.md is the DOX rail: project-wide instructions, global preferences, durable workflow rules, and the top-level Child DOX Index
- Child AGENTS.md files own domain-specific instructions and their own Child DOX Index
- Each parent explains what its direct children cover and what stays owned by the parent
- The closer a doc is to the work, the more specific and practical it must be

## Child Doc Shape

- Create a child AGENTS.md when a folder becomes a durable boundary with its own purpose, rules, responsibilities, workflow, materials, or quality standards
- Work Guidance must reflect the current standards of the project or user instructions; if there are no specific standards or instructions yet, leave it empty
- Verification must reflect an existing check; if no verification framework exists yet, leave it empty and update it when one exists

Default section order:
- Purpose
- Ownership
- Local Contracts
- Work Guidance
- Verification
- Child DOX Index

## Style

- Keep docs concise, current, and operational
- Document stable contracts, not diary entries
- Put broad rules in parent docs and concrete details in child docs
- Prefer direct bullets with explicit names
- Do not duplicate rules across many files unless each scope needs a local version
- Delete stale notes instead of explaining history
- Trim obvious statements, repeated rules, misplaced detail, and warnings for risks that no longer exist

## Closeout

1. Re-check changed paths against the DOX chain
2. Update nearest owning docs and any affected parents or children
3. Refresh every affected Child DOX Index
4. Remove stale or contradictory text
5. Run existing verification when relevant
6. Report any docs intentionally left unchanged and why

## User Preferences

- Architecture preference: Enforce Domain-Driven Vertical Slice Architecture (DD-VSA) across the codebase with a strict ceiling of under 400 LOC per file for all source and test files
- Projects support dynamic prefix naming based on git root folder, SBEADS_PREFIX, or custom `--prefix` flag
- Issue deletion is supported via `delete` (aliases `rm`, `del`) with dependency and hierarchical-child safety guards and `--force` cascade
- When deleting dependency edges, use `dep rm` (aliases `remove`, `del`)
- Database integrity: All issue rows are signed using HMAC-SHA256 via `.sbeads/auth.key` (with strict 0600 file permissions). Raw external modifications to SQLite are rejected.
- Remote synchronization: Use `sbeads export` and `sbeads import` with `.sbeads/issues.jsonl` for clean, merge-friendly multi-machine Git workflows (memories travel as `record_type: "memory"` records)
- Identity & scope: `sbeads` is positioned as "Classic Beads in Go" — local SQLite + JSONL sync only; MCP server, HTTP server, Dolt, formulas/gates, external tracker sync, and federation are non-goals. Hierarchical child IDs (`<parent>.<n>`, max depth 3) are supported and derived from the ID, non-blocking, with no schema or JSONL format change
- Priority contract: issue priorities are `0..4` (`P0` critical … `P4` backlog, default `2`); lower value is more urgent; all list/ready/tree/dep orderings sort `priority ASC, created_at ASC, id ASC`; out-of-range values are rejected on write (`ErrInvalidPriority`)
- Schema contract: numbered migrations in `backend` tracked via `schema_meta`/`schema_migrations` (`KnownSchemaVersion`); opening a newer-schema database fails fast unless `--ignore-schema-skew` or `SBEADS_IGNORE_SCHEMA_SKEW=1` is set (warning to stderr)
- ID contract: adaptive Base36 hash length `3..8` based on issue count (`HashLengthForCount`), stepping up on collision retry; existing IDs stay resolvable; hierarchical children use `<parent>.<n>` with positive decimal suffix, max depth 3 below root, and child-suffix collision retry separate from flat hash retry
- Agent surface: `init`, `prime`, project memories (`remember`/`recall`/`forget`), labels, comments, `doctor [--fix]`, shared `--json` output layer, and bundled skill embedded from `skills/sbeads/SKILL.md` with lazy sync to `~/.agents/skills/sbeads` triggered only by `init` and `skill` commands (user-modified copies preserved unless `--force`)
- Binary installation: top-level `sbeads install [--update]` and `sbeads uninstall` mirror `firepro`. Non-root resolves the target to the first writable `PATH` directory under `$HOME` (preference `~/.local/bin`, `~/bin`, then other `PATH` entries under `$HOME`) without root; root installs and fallback use `/usr/local/bin/sbeads` (root only when target is that system path). Atomic temp+rename copy 0755, same-file no-op, ELF candidate validation and self-copy rejection on `--update`, `--json` output, `uninstall` mirrors resolution and preserves workspace data/skills; both commands are exempt from `PersistentPreRunE` DB initialization and have no systemd/config/service lifecycle

## Child DOX Index

Direct children and their ownership scopes:
- [backend/AGENTS.md](backend/AGENTS.md): SQLite persistence engine, table schemas, queries, WAL configuration, and database connection lifecycle
- [cmd/AGENTS.md](cmd/AGENTS.md): Command line binary entry points and CLI application dispatchers
- [internal/AGENTS.md](internal/AGENTS.md): Domain business rules, status evaluation, issue lifecycle, dependency graph validation, and core data models
- [docs/AGENTS.md](docs/AGENTS.md): Technical research, benchmarks, and architecture documentation
- [openspec/AGENTS.md](openspec/AGENTS.md): OpenSpec change proposals, design documents, specifications, and task checklists
- [skills/AGENTS.md](skills/AGENTS.md): Autonomous AI agent skill definitions and operational protocols

Root scope retains repository-wide governance, root build scripts (`build.sh`), Go module definitions (`go.mod`, `go.sum`), project license, and top-level README.

## Task Tracking with sbeads

This repository uses sbeads for lightweight, dependency-aware local issue tracking and multi-agent coordination.

- **Session start**: Run `sbeads prime` for counts, top ready work, and project memories.
- **Check ready tasks**: Run `sbeads ready` to view unblocked tasks.
- **Claim a task**: Run `sbeads claim <id> --agent <name>` before working.
- **Release a claim**: Run `sbeads unclaim <id>` if aborted or blocked.
- **Inspect details**: Run `sbeads show <id>` to view computed status and dependency edges.
- **Close completed work**: Run `sbeads close <id>` after tests pass.
- **Mutations & safety**: Use `sbeads update`, `sbeads reopen`, `sbeads delete`, and `sbeads dep add/rm`. Never modify database SQLite files directly.
