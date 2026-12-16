## Why

`sbeads` currently has only flat hash IDs (`<prefix>-<hash>`). Agents and humans working on epics must express hierarchy separately with dependency edges, and `list --tree` can only nest issues under an epic through that dependency graph. Upstream `beads` offers human-readable hierarchical child IDs (`<parent>.<n>`) that make parent/child structure visible directly in the identifier. Adding the same capability while keeping `sbeads`' SQLite + JSONL simplicity makes multi-level work breakdowns easier to read, reference, and traverse without introducing a new blocking dependency type or schema migration.

## What Changes

- Add `--parent <issue-id>` to `sbeads create`. A child issue receives an ID of the form `<parent-id>.<n>` where `n` is a positive decimal child number assigned under that immediate parent (first child `.1`, next `.2`, and so on).
- Treat the ID itself as the source of truth for hierarchy: parent = ID with the last `.` segment removed; depth = number of hierarchy segments. Prefixes are cleaned to lowercase alphanumeric plus dashes, so dots are unambiguous hierarchy separators.
- Enforce a maximum hierarchy depth of 3 child segments below a root ID (root `.1` … `.1.1.1`); creating a child under a depth-3 parent fails with `ErrMaxHierarchyDepth`.
- Require the parent issue to exist and resolve to one existing issue. Reject combining `--parent` with `--prefix` because a child ID inherits its namespace from the parent.
- Allocate the next child number deterministically from existing direct children, and on a unique-ID collision retry with the next suffix instead of applying root hash collision retry. Root hash ID behavior and adaptive hash lengths remain unchanged.
- The hierarchical parent relationship is **non-blocking**: it does not add a dependency edge, does not mark the child blocked, and does not change `ready` or `prime` counts. Blocking relationships continue to use `sbeads dep add`.
- Update `list --tree` (text and `--json`) to nest issues under their hierarchical parent regardless of issue type, while keeping the existing dependency-on-epic tree fallback for legacy issues without hierarchical parent IDs. A child already nested by hierarchy is not duplicated by the legacy fallback.
- Expose parent metadata: add optional `parent_id` to issue JSON output and show `Parent: <id>` and `Children:` entries in `sbeads show` text output (derived from IDs).
- Update `delete`: deleting an issue that has hierarchical children is refused unless `--force`/`--cascade` is passed; forced deletion recursively removes all descendants along with their dependencies, labels, and comments.
- Update `doctor` to report orphaned or malformed hierarchical IDs (e.g. a child whose parent issue is missing) as a failed integrity check; `--fix` does not invent missing parents.
- Preserve hierarchy through `export` / `import` automatically because full IDs travel in JSONL; no schema change, no new table, and no JSONL wire-format change are required.
- Update documentation and positioning: remove hierarchical child IDs from the `sbeads` non-goals list, document `--parent` and the hierarchy contract in `README.md`, `skills/sbeads/SKILL.md`, and the applicable `AGENTS.md` files.

## Capabilities

### New Capabilities

- `hierarchical-child-ids`: `create --parent`, `<parent>.<n>` child ID allocation and validation, max depth, non-blocking parent semantics, tree and show integration, cascade delete guard, doctor orphan detection, and JSONL round-trip preservation.

### Modified Capabilities

- `classic-identity`: hierarchical child IDs are no longer listed as a non-goal; positioning and documentation describe them as supported.
- `id-format`: the ID format contract gains hierarchical child IDs in addition to flat `<prefix>-<hash>` adaptive hash IDs.
- `doctor-health`: `doctor` additionally checks for orphaned or malformed hierarchical IDs.

## Impact

- `internal/types/types.go`: hierarchy parsing/formatting/allocation helpers and depth constants.
- `internal/domain/errors.go`, `internal/domain/service.go` (or a new hierarchy slice file): parent validation, `CreateWithParent`, max-depth and malformed/conflict errors.
- `backend/storage.go`: child creation collision retry and hierarchy lookups; `DeleteIssue` cascade of descendants; export/import remain compatible.
- `cmd/bd/create.go`, `cmd/bd/show.go`, `cmd/bd/list.go`, `cmd/bd/delete.go`, `cmd/bd/doctor.go`, `cmd/bd/output.go`: CLI flag, parent rendering, tree construction, cascade, orphan check, and `parent_id` JSON field.
- Tests under `internal/types`, `internal/domain`, `backend`, and `cmd/bd` (all files kept under the 400 LOC ceiling).
- Docs: `README.md`, `AGENTS.md`, `cmd/bd/AGENTS.md`, `internal/domain/AGENTS.md`, `internal/types/AGENTS.md`, `backend/AGENTS.md`, `skills/sbeads/SKILL.md`, and OpenSpec specs.
- No dependency additions, no schema version bump, no change to `ready`/priority ordering, and no impact on existing flat IDs, dependencies, labels, comments, memories, or `install`/`uninstall` commands.
