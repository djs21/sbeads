# issue-labels Specification

## Purpose
TBD - created by archiving change classic-beads-alignment. Update Purpose after archive.
## Requirements
### Requirement: Issue labels storage
The backend SHALL store labels in an `issue_labels(issue_id TEXT NOT NULL, label TEXT NOT NULL, PRIMARY KEY (issue_id, label))` table created via a versioned migration, with label edges cleaned up when an issue is deleted.

#### Scenario: Label persisted
- **WHEN** a label is added to an issue
- **THEN** it is stored and returned when listing that issue's labels

### Requirement: Label subcommands
`sbeads label add <issue-id> <label>`, `sbeads label rm <issue-id> <label>`, and `sbeads label list [issue-id]` SHALL manage labels; adding a duplicate or removing a missing label SHALL fail with a clear error.

#### Scenario: Add and list labels
- **WHEN** user runs `sbeads label add sbeads-abc bug` then `sbeads label list sbeads-abc`
- **THEN** output contains `bug`

#### Scenario: Remove label
- **WHEN** user runs `sbeads label rm sbeads-abc bug`
- **THEN** the label no longer appears for that issue

### Requirement: Label flags and filters
`create` and `update` SHALL accept repeatable `--label` flags; `list` and `ready` SHALL support `--label <label>` filtering; `show` SHALL display the issue's labels.

#### Scenario: Filter list by label
- **GIVEN** two issues, only one labeled `bug`
- **WHEN** user runs `sbeads list --label bug`
- **THEN** only the labeled issue is listed

#### Scenario: Show displays labels
- **GIVEN** an issue with label `bug`
- **WHEN** user runs `sbeads show <id>`
- **THEN** output includes the `bug` label

