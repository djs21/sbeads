## Context

`sbeads` currently stores flat issue IDs of the form `<prefix>-<hash>` using adaptive Base36 hashes (`internal/types/types.go`) and builds `list --tree` hierarchy only from dependency edges that target an `epic` issue (`cmd/bd/list.go`). `sbeads dep add` edges are blocking: an open parent dependency makes the child blocked and keeps it out of `ready`/`prime`. There is no first-class parent/child containment model, and hierarchical child IDs are currently listed as a non-goal in `README.md` and `AGENTS.md`.

The database schema is at version 2 with immutable ordered migrations; JSONL export/import carries issues, dependencies, and memories as full IDs. All issue rows are HMAC-SHA256 signed (including the ID string), and all source/test files must stay under 400 LOC under the DD-VSA layout.

Upstream `beads` exposes human-readable child IDs such as `bd-a3f8e9.1` and `bd-a3f8e9.1.1`. `sbeads` needs an equally simple hierarchy that stays compatible with its local SQLite + JSONL design and does not change blocking semantics.

## Goals / Non-Goals

**Goals:**
- Let `sbeads create --parent <issue-id>` create children with deterministic IDs `<parent-id>.<n>`, up to three hierarchy levels below a root ID.
- Treat the hierarchical ID as the single source of truth for parent/child containment; no schema migration and no new JSONL record type.
- Keep hierarchy non-blocking: parent/child containment must not create dependency edges or otherwise affect `ready`, `prime`, or status computation.
- Render hierarchy in `list --tree` (text and JSON) and expose parent/children metadata in `show` and shared JSON output.
- Guard deletion of hierarchical parents and allow explicit cascade deletion with `--force`/`--cascade`.
- Detect orphaned/malformed hierarchical IDs in `sbeads doctor` without inventing missing parents during `--fix`.
- Preserve existing flat IDs, adaptive hash generation/collision retry, prefix resolution, HMAC integrity, and JSONL compatibility.

**Non-Goals:**
- No dependency-edge type system (`parent-child`, `blocks`, etc.), no formulas/gates/molecules, no Dolt/server/distributed sync changes.
- No schema bump or new `parent_id` column/table.
- No reparenting, moving, or renaming an existing issue ID; hierarchical IDs are immutable once created.
- No automatic blocking of children while a parent is open; users still add explicit `sbeads dep add` edges for blocking.
- No change to `install`/`uninstall`, skill sync, label/comment/memory formats, or `ready` ordering.

## Decisions

### Decision 1: Encode hierarchy in the ID, not a schema column or dependency edge

**Choice:** A hierarchical child ID is `<parent-id>.<n>` where `<n>` is a positive decimal integer. Parent and depth are derived from the ID: remove the last dot segment to get the parent; count dot-separated segments for depth.

**Rationale:**
- Prefixes are sanitized by `domain.CleanPrefix` to lowercase letters, digits, and dashes, so `.` can only appear as a hierarchy separator. Parsing is unambiguous.
- No migration to schema v3, no new table/column, no export/import wire-format change, and no risk of an ID/column mismatch.
- HMAC signing already covers the full ID; no signing change is required.
- A dependency edge would reuse `sbeads`' blocking model, which would incorrectly block children while an epic parent is open.

**Alternatives rejected:**
- `parent_id` column in `issues` requires schema v3, migration/export changes, and consistency repair if a row is edited out-of-band.
- Reusing dependency edges changes `ready`/status semantics and cannot express containment independently of blocking.

### Decision 2: Hierarchy helper contract in `internal/types`

**Choice:** Add small pure helpers and constants:
- `MaxHierarchyDepth = 3` (maximum number of dot-separated suffix segments below a root ID; root depth 0, `.1` depth 1, `.1.1` depth 2, `.1.1.1` depth 3).
- Parse/format helpers: extract immediate `ParentID(id)` and `HierarchyDepth(id)`; validate that the final segment is a positive decimal integer with no leading zeros; format `ChildID(parentID, n)`.
- Allocation helper that scans only direct children (`<parent>.<n>` with no further dot) and returns `max(n)+1`, or `1` when none exist. Grandchildren such as `<parent>.1.2` are ignored for allocation.
- Malformed hierarchy IDs (empty/non-numeric/zero/leading-zero dot segments or depth above 3) are reported by validation/doctor rather than silently treated as valid parents.

**Rationale:** Pure functions are easy to unit test, reused by domain, backend, CLI tree/show, and doctor, and stay under the LOC ceiling in small files if needed.

### Decision 3: Child creation path and collision retry

**Choice:**
- `sbeads create --parent <id>` resolves the parent to an existing issue (the existing `GetIssue` exact/short lookup is acceptable; the resolved full ID is used to build the child ID).
- Reject `--parent` combined with `--prefix` with a clear validation error, because a child inherits its namespace from its parent.
- Reject creating a child when the resolved parent is already at `MaxHierarchyDepth`.
- `ServiceDomain.CreateWithParent` validates title/priority like normal creation, computes the next direct child suffix, and persists through a new backend hierarchy method in `backend/storage_hierarchy.go`.
- On a unique-ID insert collision, recompute the next unused suffix and retry (bounded retries), rather than invoking the flat hash collision logic. Root `CreateIssue` hash retry behavior remains unchanged.
- Child creation never inserts into `dependencies`.

**Rationale:** Keeps root and child ID allocation independent, avoids the existing root retry branch splitting child IDs on `-`/`.` incorrectly, and isolates hierarchy SQL in a new file so `backend/storage.go` stays under 400 LOC.

### Decision 4: Tree rendering in `list --tree`

**Choice:** Build the tree in two passes over filtered issues:
1. Attach each issue to its hierarchical parent when that parent is present in the filtered set.
2. For issues not attached by hierarchy, preserve the legacy fallback: attach to the first parent dependency that is an `epic` in the filtered set.

Roots and siblings sort by the existing contract `priority ASC, created_at ASC, id ASC`. A hierarchical attachment takes precedence over the legacy epic fallback, so an issue with both appears only once. If a filtered-out parent (e.g., hidden by `--closed` or `--label`) is absent, the child becomes a root rather than a ghost entry. Both text connectors (`├──`/`└──`) and `--json` `children` arrays use the same structure. Existing visited/cycle/depth guards remain as a safety net.

**Rationale:** Preserves current legacy behavior for lines already using epic dependencies while making `--parent` hierarchy work for any issue type and keeping text/JSON parity.

### Decision 5: Show and JSON metadata

**Choice:** Derive `parent_id` (optional, omitted for root issues) in the shared `issueJSON`/`issueToJSON` path. `sbeads show` prints a `Parent: <id>` line for children and a `Children:` list of direct child IDs (via a hierarchy query), in addition to existing details. `show --json` includes the derived `parent_id` field.

**Rationale:** Makes hierarchy directly inspectable with the same JSON schema across commands and gives humans a quick view of children without changing stored data.

### Decision 6: Delete guard and cascade semantics

**Choice:**
- Without `--force`/`--cascade`, deleting an issue that has any hierarchical children is refused with an error naming the child count; dependency guard behavior remains unchanged.
- With `--force`/`--cascade`, atomically delete the target plus all hierarchical descendants (valid `<id>.*` IDs), and remove dependency rows, labels, and comments for every deleted issue. External dependency rows referencing deleted issues are removed as today; dependency dependents themselves are not deleted.
- Leaf child deletion is a normal single-issue delete.

**Rationale:** Hierarchical children live in the parent's ID namespace; leaving them orphaned after deleting the parent would corrupt the derived model. One transaction keeps intermediate states impossible.

### Decision 7: Doctor hierarchy integrity check

**Choice:** Add a `hierarchy` check in `sbeads doctor` backed by a backend helper in `backend/storage_hierarchy.go`. It reports:
- malformed hierarchical IDs (invalid/zero/leading-zero segments, depth > `MaxHierarchyDepth`), and
- orphaned children whose immediate parent issue is missing.

The check fails and exits non-zero when any item exists, and includes offending IDs in text and `--json` items. `--fix` does not create missing parent issues or rewrite IDs; the failure remains actionable.

**Rationale:** Hierarchy is now a durable integrity invariant that JSONL import subsets or out-of-band edits can violate; doctor already owns orphan-dependency and integrity reporting.

### Decision 8: JSONL sync and compatibility

**Choice:** No JSONL format change. Full hierarchical IDs are exported and imported as ordinary issue `id` values. Import of a child does not require its parent record to be present; if the parent is absent, doctor reports the orphan. Existing flat IDs and short-ID lookup continue to work unchanged.

**Rationale:** Preserves the existing `export`/`import` workflow and schema version 2 without introducing cross-record synchronization rules.

## Risks / Trade-offs

- [Concurrent child creation can pick the same suffix] → Collision retry recomputes the next suffix on unique constraint failure; within one SQLite database `SetMaxOpenConns(1)` serializes writes. Across independently edited JSONL copies, duplicate IDs remain a general sync limitation; last-writer-wins import behavior is unchanged and doctor will catch structural anomalies only.
- [Sequential suffix reuse after deleting the highest child] → Deleted child IDs may be reassigned if the highest suffix is removed and a new child is created; document that IDs are immutable while the issue exists and that deleting/creating should be coordinated. No persisted per-parent counter is introduced to keep the model schema-free.
- [Large number of children or whole-table scans for helpers/tree] → `is_hierarchy` parsing happens in memory on filtered issue sets, which is consistent with existing `list`/`doctor` patterns; use indexed prefix query (`id LIKE parent || '.%'`) for direct-child lookups where needed.
- [`GetIssue` short-ID fallback can resolve a prefix to a descendant] → Parent validation uses the resolved full ID and hierarchy helpers validate dot-segment shape; tests cover full-ID parent creation and ambiguous short lookups.
- [Tree depth/orphan display when parent is filtered out] → Child is promoted to root as with any filtered tree; documented behavior and tested.
- [File LOC ceiling] → Put hierarchy helpers in small dedicated files (`backend/storage_hierarchy.go`, tests split as needed) and avoid growing existing near-limit files (`backend/storage.go` is 375 LOC) beyond 400.

## Migration Plan

No database or JSONL migration is required. Existing flat IDs, schema version 2, HMAC keys, labels, comments, memories, and exports remain valid. Rollback is removing the feature code/docs; all new data is ordinary issue rows with dot-containing IDs, which older binaries may still read/list as flat IDs (and their tree view will treat them as roots). No destructive rollback step is needed.

## Open Questions

None. Defaults chosen: max depth 3 child segments, monotonic `max+1` direct-child suffix allocation, parent-child non-blocking semantics, and `--parent` + `--prefix` rejected.
