## Why

`sbeads` has diverged from upstream `beads` (`gastownhall/beads`, Dolt-backed) without stating it, and currently keeps inverted priority semantics (0-10, higher = more urgent) plus documentation that references a "standard beads search order" that no longer matches upstream. We want `sbeads` to be clearly positioned as **Classic Beads in Go** — the lightweight SQLite WAL + JSONL + HMAC lineage — while closing the highest-value parity gaps (schema version safety, adaptive hash IDs, agent workflow commands, doctor health checks, bundled skill) without adopting upstream's heavy runtime (Dolt, HTTP server, MCP).

## What Changes

- **Positioning ("Classic Beads in Go")**: README identity, "Relationship to upstream beads" comparison and explicit non-goals (no Dolt, no HTTP server, no MCP, no formulas/gates), removal of stale "standard beads search order" wording, root CLI help tagline, and DOX/skill documentation sync.
- **BREAKING — Priority alignment**: priority range becomes `0..4` (`P0` critical … `P4` backlog), default `2` (P2), lower number = more urgent; CLI validation, ASC sorting (`P0` first), and `(P<n>/<type>)` formatting follow upstream. Legacy rows with priority > 4 remain readable but are rejected on write.
- **Schema version table + skew guard**: ordered migration runner with `schema_migrations`/`schema_meta`, baseline v1, and a guard that refuses to open a database migrated by a newer binary (escape hatch `--ignore-schema-skew` / `SBEADS_IGNORE_SCHEMA_SKEW=1`).
- **Adaptive hash ID length**: hash segment starts at 3 Base36 chars and grows up to 8 based on issue count, with collision retry; existing short IDs remain resolvable.
- **Quick-win commands (no MCP)**: `sbeads init`, `sbeads prime`, `sbeads remember`/`recall`/`forget` (project memories with JSONL sync), issue labels, issue comments, shared `--json` output layer, and `sbeads doctor [--fix]`.
- **Bundled skill with lazy sync**: `skills/sbeads/SKILL.md` is embedded in the binary (`go:embed`) and synced to `~/.agents/skills/sbeads` only on `init` and explicit `sbeads skill install/status` — creating it when missing/empty, leaving identical copies untouched, preserving user-modified copies, and skipping checks via a stored embedded-skill hash marker.

## Capabilities

### New Capabilities
- `classic-identity`: positioning, upstream comparison, non-goals, and removal of stale docs wording
- `priority-alignment`: P0-P4 priority range, default, validation, sorting, formatting, legacy compatibility
- `schema-versioning`: versioned migrations, schema guard, escape hatch, version reporting
- `adaptive-ids`: issue-count-based hash length growth and collision retry
- `workspace-init`: `sbeads init` idempotent workspace initialization
- `project-memories`: durable key/value project memories and JSONL sync
- `agent-prime`: `sbeads prime` workflow context output
- `issue-labels`: label storage, subcommands, filters, display
- `issue-comments`: comment storage, add/list commands, display
- `cli-json-output`: consistent `--json` contract across commands
- `doctor-health`: integrity/health checks with `--fix`
- `bundled-skill-sync`: embedded skill, lazy install/sync to `~/.agents/skills/sbeads`

### Modified Capabilities
(none — this repo has no archived baseline specs yet)

## Impact

- **Docs/contracts**: `README.md`, root `AGENTS.md`, child `AGENTS.md` files (`backend`, `cmd/bd`, `internal/domain`, `internal/types`, `skills`, `openspec`), `skills/sbeads/SKILL.md`.
- **Code**: `internal/types` (constants, adaptive ID generation), `internal/domain` (priority validation, memories/labels/comments rules, doctor checks), `backend` (migration runner, schema guard, new tables, sync), `cmd/bd` (new command slices, shared JSON output, root help, skill embed/install), `skills/` (embed file).
- **Data**: new tables (`schema_meta`/`schema_migrations`, `memories`, `issue_labels`, `comments`); `.sbeads/issues.jsonl` extended with memories; skill sync marker.
- **Dependencies**: no new external dependencies; remains pure-Go (`CGO_ENABLED=0`) and under the 400 LOC per source/test file ceiling.
- **Explicit non-goals**: MCP server, HTTP backend/`serve`, Dolt, formulas/molecules/gates, external tracker sync.
