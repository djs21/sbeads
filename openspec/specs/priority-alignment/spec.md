# priority-alignment Specification

## Purpose
TBD - created by archiving change classic-beads-alignment. Update Purpose after archive.
## Requirements
### Requirement: Priority range P0-P4
Priorities SHALL be integers in the inclusive range `0..4`, where `0` (P0) is the most urgent and `4` (P4) the least urgent. Constants SHALL be exported from `internal/types` (`PriorityMin=0`, `PriorityMax=4`, `PriorityDefault=2`).

#### Scenario: Valid priority accepted
- **WHEN** user runs `sbeads create "Task" --priority 1`
- **THEN** the issue is created with priority 1

#### Scenario: Out-of-range priority rejected
- **WHEN** user runs `sbeads create "Task" --priority 5` or `--priority -1`
- **THEN** the command fails with an error stating priority must be between 0 and 4

### Requirement: Default priority is P2
When `--priority` is omitted, `sbeads create` SHALL assign priority `2`.

#### Scenario: Default priority on create
- **WHEN** user runs `sbeads create "Task"` without `--priority`
- **THEN** the created issue has priority 2

### Requirement: Priority ascending ordering
`ready` and `list` listings SHALL order issues by priority ascending (`P0` first), then `created_at` ascending, then `id` ascending.

#### Scenario: P0 listed before P3
- **GIVEN** ready issues with priorities 3 and 0
- **WHEN** user runs `sbeads ready` or `sbeads list`
- **THEN** the P0 issue appears before the P3 issue

### Requirement: Priority badge format
Formatted one-liners SHALL display priority and type as `(P<priority>/<type>)`.

#### Scenario: Badge rendering
- **GIVEN** an issue with priority 1 and type "feature"
- **WHEN** the one-liner is formatted
- **THEN** the output contains `(P1/feature)`

### Requirement: Legacy priority compatibility
Issues stored with priority values above 4 SHALL remain readable and displayable as-is; create and update SHALL reject any value outside `0..4`.

#### Scenario: Legacy row readable
- **GIVEN** a database row with priority 9
- **WHEN** user runs `sbeads show <id>` or `sbeads list`
- **THEN** the issue renders without error showing its stored priority

#### Scenario: Update legacy row rejected
- **GIVEN** an issue with priority 9
- **WHEN** user runs `sbeads update <id> --priority 7`
- **THEN** the command fails with a priority range error

