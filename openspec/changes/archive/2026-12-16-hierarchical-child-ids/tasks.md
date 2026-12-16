## 1. Hierarchy ID Model & Create Path (Epic: `sbeads-ylx`, Bead: `sbeads-xg3`)

- [x] 1.1 Add hierarchy constants and pure helpers in `internal/types` (and keep files <400 LOC): `MaxHierarchyDepth = 3`, `ChildID(parent, n)`, parent extraction, depth calculation, strict positive-decimal suffix validation (no zero/leading zeros), malformed detection, and direct-child suffix allocation ignoring grandchildren; add unit tests. (Bead: `sbeads-xg3`)
- [x] 1.2 Add `ErrMaxHierarchyDepth` and parent/hierarchy validation errors in `internal/domain/errors.go`; add `CreateWithParent` service path that resolves the parent to an existing issue, rejects depth-3 parents, derives `<parent>.<n>`, and never inserts a dependency edge. (Bead: `sbeads-xg3`)
- [x] 1.3 Add `backend/storage_hierarchy.go` with direct-child lookup, next-suffix insertion with bounded collision retry for child IDs only, and hierarchy audit queries; preserve root `CreateIssue` adaptive hash retry unchanged and keep `backend/storage.go` under 400 LOC. (Bead: `sbeads-xg3`)

## 2. Delete Safety & Doctor Integrity (Bead: `sbeads-2y8`)

- [x] 2.1 Update deletion logic (in `backend/storage_hierarchy.go` helper called by `DeleteIssue`) to refuse deleting an issue with hierarchical children unless `--force`/`--cascade`; forced deletion atomically removes all hierarchical descendants plus their dependency rows, labels, and comments while preserving existing flat dependency cascade behavior. (Bead: `sbeads-2y8`)
- [x] 2.2 Extend `sbeads doctor` with a `hierarchy` check (text and `--json` items) reporting malformed hierarchical IDs and orphaned children whose immediate parent is missing; `--fix` must not invent parents or rewrite IDs. (Bead: `sbeads-2y8`)

## 3. CLI Integration (Bead: `sbeads-la9`)

- [x] 3.1 Add `--parent <issue-id>` to `sbeads create`, reject combining it with `--prefix`, wire to the new service/create path, and update flag help and JSON/text output paths. (Bead: `sbeads-la9`)
- [x] 3.2 Add derived optional `parent_id` to shared `issueJSON`/`issueToJSON`; update `sbeads show` text to print `Parent: <id>` for children and `Children:` direct child IDs when present. (Bead: `sbeads-la9`)
- [x] 3.3 Update `sbeads list --tree` text and `--tree --json` to nest by hierarchical parent regardless of type, keep legacy dependency-on-epic fallback for non-hierarchical issues, prevent duplicate attachment, promote children of filtered-out parents to roots, and preserve `priority ASC, created_at ASC, id ASC` sorting. (Bead: `sbeads-la9`)

## 4. Tests & Verification (Bead: `sbeads-1u7`)

- [x] 4.1 Add unit and backend tests covering child ID formatting/allocation, depth 1–3 success and depth-4 rejection, missing parent, `--parent`/`--prefix` conflict, malformed suffix parsing, collision retry, delete guard/cascade atomicity, and doctor orphan/malformed checks. (Bead: `sbeads-1u7`)
- [x] 4.2 Add CLI/E2E tests covering `create --parent`, `show` parent/children (text + JSON), `list --tree` text/JSON for non-epic parents, legacy epic tree fallback, filtered parent promotion, non-blocking ready behavior, export/import round-trip hierarchy, and orphan detection after partial import; keep every test file <400 LOC. (Bead: `sbeads-1u7`)

## 5. Docs & Closeout (Bead: `sbeads-b4h`)

- [x] 5.1 Update `README.md`, `AGENTS.md`, `cmd/bd/AGENTS.md`, `internal/domain/AGENTS.md`, `internal/types/AGENTS.md`, `backend/AGENTS.md`, and `skills/sbeads/SKILL.md` to document `--parent`, `<parent>.<n>`, max depth 3, non-blocking semantics, tree/show behavior, cascade delete, doctor check, and remove hierarchical child IDs from non-goals. (Bead: `sbeads-b4h`)
- [x] 5.2 Verify all source/test files are under 400 LOC, run `go test -race ./...`, `./build.sh --dev`, and `openspec validate hierarchical-child-ids`; close beads `sbeads-xg3`, `sbeads-2y8`, `sbeads-la9`, `sbeads-1u7`, `sbeads-b4h`, and epic `sbeads-ylx`. (Bead: `sbeads-b4h`)
