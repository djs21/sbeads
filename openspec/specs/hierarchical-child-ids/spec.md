# hierarchical-child-ids Specification

## Purpose
TBD - created by archiving change hierarchical-child-ids. Update Purpose after archive.
## Requirements
### Requirement: Hierarchical child ID creation
`sbeads create --parent <issue-id>` SHALL create a child issue whose ID is `<parent-id>.<n>`, where `<n>` is a positive decimal integer. The parent MUST resolve to an existing issue. The first direct child under a parent MUST use suffix `1`; each subsequent direct child MUST use the highest existing direct-child suffix plus one. Grandchildren and other non-direct descendants MUST NOT affect the next direct-child suffix. The child ID namespace MUST come from the resolved parent ID, and combining `--parent` with `--prefix` MUST fail with a validation error.

#### Scenario: Create first child
- **WHEN** a root issue exists with ID `sbeads-abc` and the user runs `sbeads create "Child task" --parent sbeads-abc`
- **THEN** the new issue has ID `sbeads-abc.1` and is stored as a normal issue

#### Scenario: Create next direct child
- **WHEN** `sbeads-abc.1` exists and the user runs `sbeads create "Second child" --parent sbeads-abc`
- **THEN** the new issue has ID `sbeads-abc.2`

#### Scenario: Grandchildren do not consume direct child suffix
- **WHEN** `sbeads-abc.1` and its child `sbeads-abc.1.1` exist, and the user creates another child of `sbeads-abc`
- **THEN** the new issue has ID `sbeads-abc.2`

#### Scenario: Missing parent rejected
- **WHEN** the user runs `sbeads create "Child task" --parent sbeads-missing`
- **THEN** the command exits non-zero with a parent-not-found error and no issue is created

#### Scenario: Parent and prefix flags conflict
- **WHEN** the user runs `sbeads create "Child task" --parent sbeads-abc --prefix other`
- **THEN** the command exits non-zero with a validation error and no issue is created

### Requirement: Hierarchical depth limit
Hierarchical IDs SHALL support at most three child segments below a root issue ID (`<root>.1`, `<root>.1.1`, `<root>.1.1.1`). Creating a child under an issue already at depth 3 MUST fail with `ErrMaxHierarchyDepth` and MUST NOT create an issue.

#### Scenario: Depth three child allowed
- **WHEN** issues exist through `<root>.1.1` and the user creates a child with `--parent <root>.1.1`
- **THEN** the new issue has ID `<root>.1.1.1`

#### Scenario: Depth four child rejected
- **WHEN** `<root>.1.1.1` exists and the user runs `sbeads create "Too deep" --parent <root>.1.1.1`
- **THEN** the command exits non-zero with `ErrMaxHierarchyDepth` and no issue is created

### Requirement: Hierarchy is non-blocking
Creating a hierarchical child SHALL NOT insert a dependency edge and SHALL NOT change the child's status, blocked flag, `ready` membership, or `prime` counts. Hierarchy and blocking dependencies SHALL remain independent concerns.

#### Scenario: Child of open parent is ready
- **GIVEN** an open unclaimed root issue `sbeads-abc` and no dependencies
- **WHEN** the user creates `sbeads create "Child task" --parent sbeads-abc`
- **THEN** `sbeads-abc.1` has no dependency edges and appears as an open ready issue

#### Scenario: Blocking still requires dep add
- **WHEN** the user adds a dependency from `sbeads-abc.1` to an open issue with `sbeads dep add`
- **THEN** `sbeads-abc.1` becomes blocked while the hierarchy itself adds no blocking

### Requirement: Child suffix collision retry
If allocating or inserting a hierarchical child ID collides with an existing issue ID, `sbeads` SHALL retry with the next available positive direct-child suffix up to a bounded retry limit. Flat root ID collision retry and adaptive hash length behavior MUST remain unchanged.

#### Scenario: Collision retries next suffix
- **WHEN** the computed child ID `<parent>.1` already exists at insert time
- **THEN** creation retries and succeeds with `<parent>.2` without altering flat root hash retry behavior

### Requirement: Hierarchical tree rendering
`sbeads list --tree` SHALL nest each issue under its derived hierarchical parent when that parent is present in the filtered issue set, regardless of the parent's issue type. When a hierarchical parent is absent from the filtered set, the child SHALL appear as a root. For issues without a hierarchical parent, the existing fallback of nesting under an `epic` dependency parent SHALL continue to work. A child attached by hierarchy MUST NOT be duplicated under a legacy epic parent. Text output connectors and `--tree --json` `children` arrays SHALL represent the same tree, and roots/siblings SHALL sort by `priority ASC, created_at ASC, id ASC`.

#### Scenario: Text tree nests non-epic parent hierarchy
- **WHEN** `sbeads-abc` is a task (not an epic) with children `sbeads-abc.1` and `sbeads-abc.2`
- **THEN** `sbeads list --tree` prints the children indented with tree connectors under `sbeads-abc`

#### Scenario: JSON tree mirrors hierarchy
- **WHEN** the user runs `sbeads list --tree --json`
- **THEN** the root object for `sbeads-abc` contains its hierarchical children in `children`

#### Scenario: Filtered-out parent promotes child to root
- **WHEN** the parent is excluded by the active filter and the child is included
- **THEN** the child is rendered as a root without a ghost parent entry

#### Scenario: Legacy epic dependency tree preserved
- **WHEN** a child without a hierarchical parent depends on an `epic` via `dep add`
- **THEN** `sbeads list --tree` still nests that child under the epic

#### Scenario: Hierarchy wins over legacy epic fallback without duplication
- **WHEN** a hierarchical child also has a dependency edge to an epic
- **THEN** it appears once under its hierarchical parent

### Requirement: Hierarchy metadata in show and JSON
The shared issue JSON representation SHALL include an optional `parent_id` field derived from the issue ID for hierarchical children (omitted for root issues). `sbeads show` text output SHALL display a `Parent: <id>` line for hierarchical children and a `Children:` list of direct hierarchical child IDs when present. `show --json` SHALL include `parent_id`.

#### Scenario: Show child parent in text
- **WHEN** the user runs `sbeads show sbeads-abc.1`
- **THEN** stdout includes `Parent: sbeads-abc`

#### Scenario: Show parent children in text
- **WHEN** `sbeads-abc` has direct children `sbeads-abc.1` and `sbeads-abc.2` and the user runs `sbeads show sbeads-abc`
- **THEN** stdout includes a `Children:` section listing both child IDs

#### Scenario: JSON includes parent_id for child
- **WHEN** the user runs `sbeads show sbeads-abc.1 --json` or `sbeads list --json`
- **THEN** the JSON object for `sbeads-abc.1` includes `"parent_id": "sbeads-abc"`

### Requirement: Hierarchical delete guard and cascade
Deleting an issue that has hierarchical children MUST be refused unless `--force` or `--cascade` is passed. With `--force` or `--cascade`, the target issue and all of its hierarchical descendants MUST be deleted atomically, along with their dependency rows, labels, and comments. Deleting a leaf issue without children SHALL keep existing delete behavior.

#### Scenario: Refuse deleting parent with children
- **WHEN** `sbeads-abc` has child `sbeads-abc.1` and the user runs `sbeads delete sbeads-abc` without force
- **THEN** the command exits non-zero, the parent and child remain, and the error names the hierarchical child count

#### Scenario: Force cascades descendants
- **WHEN** `sbeads-abc` has child `sbeads-abc.1` with grandchild `sbeads-abc.1.1`, and the user runs `sbeads delete sbeads-abc --force`
- **THEN** all three issues and their labels, comments, and dependency rows are removed atomically

#### Scenario: Leaf delete unaffected
- **WHEN** the user deletes a hierarchical leaf with no children
- **THEN** it is removed using normal delete semantics

### Requirement: Hierarchy survives JSONL sync
`sbeads export` and `sbeads import` SHALL preserve hierarchical IDs and therefore hierarchy structure without a JSONL schema change or new record type. Importing a child without its parent SHALL be allowed by storage and later reported by `doctor` as an orphaned hierarchy reference.

#### Scenario: Export and import preserve hierarchy
- **WHEN** a parent and hierarchical children are exported and imported into an empty database
- **THEN** the same full IDs exist and `list --tree` reconstructs the parent/child nesting

#### Scenario: Child imported without parent
- **WHEN** an import file contains `sbeads-abc.1` but not `sbeads-abc`
- **THEN** import stores `sbeads-abc.1` and `sbeads doctor` reports an orphaned hierarchical issue

