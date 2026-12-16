## 1. Positioning & Docs (Epic: `sbeads-0ye`)

- [x] 1.1 Rewrite `README.md` identity as "Classic Beads in Go": tagline, "Relationship to upstream beads" comparison table, explicit non-goals (no Dolt/HTTP/MCP/formulas), remove stale "standard beads search order" wording. (Bead: `sbeads-l2l`)
- [x] 1.2 Update `cmd/bd/root.go` root `Short`/`Long` description from "Minimal issue tracker" to the Classic Beads in Go identity. (Bead: `sbeads-l2l`)
- [x] 1.3 Add README sections for P0-P4 priorities, schema version guard, adaptive hash IDs, and the new quick-win commands. (Bead: `sbeads-l2l`, finalized in `sbeads-ban`)

## 2. Priority Alignment P0-P4 (Beads: `sbeads-nb9`, `sbeads-cn5`, `sbeads-iuu`)

- [x] 2.1 Add priority constants (`PriorityMin=0`, `PriorityMax=4`, `PriorityDefault=2`) and validation error `ErrInvalidPriority` in `internal/types` / `internal/domain` with unit tests. (Bead: `sbeads-nb9`)
- [x] 2.2 Enforce `0..4` validation in `create` and `update`, set create default to `2`, and update flag help text. (Bead: `sbeads-cn5`)
- [x] 2.3 Change `ready`/`list` sorting to `priority ASC, created_at ASC, id ASC` (P0 first) and keep `(P<n>/<type>)` badge formatting; add CLI tests. (Bead: `sbeads-cn5`)
- [x] 2.4 Handle legacy priority values > 4: readable/displayable as-is, rejected on create/update; add compatibility and documentation tests/notes. (Bead: `sbeads-iuu`)

## 3. Schema Versioning & Guard (Beads: `sbeads-iju`, `sbeads-ook`, `sbeads-h9z`)

- [x] 3.1 Implement `backend/storage_migrate.go` (<400 LOC) with `schema_meta`, `schema_migrations`, ordered migrations, baseline v1 adopting current schema and existing columns; make `CreateTables` delegate to it. (Bead: `sbeads-iju`)
- [x] 3.2 Add tests for fresh DB at v1, idempotent re-open, and legacy DB adoption without data loss. (Bead: `sbeads-iju`)
- [x] 3.3 Implement schema skew guard at open: fail with actionable error when DB version > binary known version; add `--ignore-schema-skew` global flag and `SBEADS_IGNORE_SCHEMA_SKEW=1` escape hatch with stderr warning. (Bead: `sbeads-ook`)
- [x] 3.4 Add skew rejection and bypass tests (flag + env). (Bead: `sbeads-ook`)
- [x] 3.5 Expose `SchemaVersion()` / `KnownSchemaVersion()` for `doctor` and `version`; add forward-migration and idempotency tests; document upgrade behavior. (Bead: `sbeads-h9z`)

## 4. Adaptive Hash IDs (Beads: `sbeads-0e0`, `sbeads-ze9`)

- [x] 4.1 Implement `HashLengthForCount(n int) int` (3..8 by issue-count thresholds) and hash generation with configurable length in `internal/types`; unit tests for thresholds and bounds. (Bead: `sbeads-0e0`)
- [x] 4.2 Add collision retry that re-rolls and steps up length within 3..8; tests simulating collisions. (Bead: `sbeads-0e0`)
- [x] 4.3 Wire `CountIssues()` through storage/domain/create path so new IDs use the adaptive length; preserve `<prefix>-<hash>` and existing ID lookups. (Bead: `sbeads-ze9`)
- [x] 4.4 Add tests for create in small DB (3 chars) and legacy short-ID resolution. (Bead: `sbeads-ze9`)

## 5. Quick-Win Commands (Beads: `sbeads-2nd`, `sbeads-9rf`, `sbeads-u3g`, `sbeads-ugi`, `sbeads-55r`, `sbeads-d70`, `sbeads-0fv`)

- [x] 5.1 Implement `sbeads init` (`cmd/bd/init.go`, <400 LOC): `.sbeads/`, `auth.key` 0600, migrations, `.gitignore` protection, AGENTS.md onboarding marker, skill sync trigger, flags `--prefix`, `--quiet`, `--json`; idempotent; tests. (Bead: `sbeads-2nd`)
- [x] 5.2 Add `memories` table via migration and `sbeads remember` / `recall` / `forget` slices with tests (`--key` single-word value support, missing-key failure). (Bead: `sbeads-9rf`)
- [x] 5.3 Extend `export`/`import` JSONL with `record_type: "memory"` records and round-trip tests. (Bead: `sbeads-9rf`)
- [x] 5.4 Implement `sbeads prime [--json]` workflow context: ready/claimed/blocked/closed counts, top ready issues, memories, command hints; tests. (Bead: `sbeads-u3g`)
- [x] 5.5 Add `issue_labels` table via migration and `sbeads label add/rm/list` plus `--label` on `create`/`update`/`list` and `ready` filter, label display in `show`; tests. (Bead: `sbeads-ugi`)
- [x] 5.6 Add `comments` table via migration and `sbeads comment add` / `sbeads comments <issue-id>`, author flag, comment count in `show`; cascade on force delete; tests. (Bead: `sbeads-55r`)
- [x] 5.7 Implement shared JSON output layer (`cmd/bd/output.go`, <400 LOC) and `--json` on all commands including new ones; schema stability tests. (Bead: `sbeads-d70`)
- [x] 5.8 Implement `sbeads doctor [--fix] [--json]`: HMAC verify, auth.key mode, schema version/skew, orphan deps, JSONL drift, skill sync status; non-zero exit on failure; tests. (Bead: `sbeads-0fv`)

## 6. Bundled Skill with Lazy Sync (Bead: `sbeads-b2f`)

- [x] 6.1 Add `skills/embed.go` (package `skills`) with `//go:embed sbeads/SKILL.md` exposing content and SHA-256 hash; test hash matches `skills/sbeads/SKILL.md`. (Bead: `sbeads-b2f`)
- [x] 6.2 Implement sync logic in `internal/domain` or `internal/skill`: missing/empty → create+write; identical → no write/no notice; differs → preserve + one-line stderr notice with `--force` hint; `SBEADS_SKILLS_DIR` override. (Bead: `sbeads-b2f`)
- [x] 6.3 Add `schema_meta.skill_sync_hash` marker to skip filesystem checks on unchanged `init`; re-check only when embedded hash changes or explicit skill commands run. (Bead: `sbeads-b2f`)
- [x] 6.4 Implement `sbeads skill install [--force]` and `sbeads skill status [--json]` slices; wire sync trigger into `sbeads init` only (never in `PersistentPreRunE`); tests covering all sync paths. (Bead: `sbeads-b2f`)
- [x] 6.5 Update `skills/sbeads/SKILL.md` content for the new workflow commands and document the embedded/lazy-sync behavior in README/AGENTS.md. (Bead: `sbeads-b2f`)

## 7. E2E Verification (Bead: `sbeads-yu6`)

- [x] 7.1 E2E tests: `init` → create P0/P2 → adaptive IDs → label/comment → `remember` → `prime` → `doctor` → export/import → schema skew guard → skill sync paths (missing/identical/modified). (Bead: `sbeads-yu6`)
- [x] 7.2 Keep every new test file under the 400 LOC ceiling and verify `go test ./...`. (Bead: `sbeads-yu6`)

## 8. Closeout & DOX Pass (Bead: `sbeads-ban`)

- [x] 8.1 DOX pass: update root `AGENTS.md` User Preferences/Child DOX Index, `backend/AGENTS.md`, `cmd/bd/AGENTS.md`, `internal/domain/AGENTS.md`, `internal/types/AGENTS.md`, `skills/AGENTS.md`, `openspec/AGENTS.md`, and `README.md` so contracts match the new behavior. (Bead: `sbeads-ban`)
- [x] 8.2 Audit all source/test files < 400 LOC, run `go test -race ./...`, `./build.sh --dev`, and `openspec validate classic-beads-alignment`. (Bead: `sbeads-ban`)
