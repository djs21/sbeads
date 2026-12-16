# adaptive-ids Specification

## Purpose
TBD - created by archiving change classic-beads-alignment. Update Purpose after archive.
## Requirements
### Requirement: Adaptive hash length policy
The `internal/types` package SHALL provide `HashLengthForCount(n int) int` returning a Base36 hash length between 3 and 8 based on issue count thresholds (3 for <500 issues, then growing through 4, 5, 6, 7, up to 8 for the largest databases).

#### Scenario: Small database uses 3 characters
- **WHEN** `HashLengthForCount(0)` or `HashLengthForCount(499)` is called
- **THEN** it returns 3

#### Scenario: Length grows with count
- **WHEN** `HashLengthForCount` is called with progressively larger counts
- **THEN** the returned length is monotonically non-decreasing and never exceeds 8 or falls below 3

### Requirement: Created issues use adaptive length
Issue creation SHALL generate IDs whose hash segment uses `HashLengthForCount(current issue count)` while preserving the `<prefix>-<hash>` format.

#### Scenario: Create in small database
- **GIVEN** an empty database and prefix "sbeads"
- **WHEN** an issue is created
- **THEN** the new ID has the form `sbeads-` followed by 3 Base36 characters

### Requirement: Collision retry
On an ID collision during creation, generation SHALL retry with a new random hash, and after repeated collisions SHALL increase the hash length within the 3..8 bounds.

#### Scenario: Collision is retried
- **GIVEN** an existing issue with a given 3-character hash
- **WHEN** generation produces the same ID on insert
- **THEN** the create path retries and succeeds with a unique ID

### Requirement: Legacy ID compatibility
Existing IDs of any prior length SHALL remain resolvable by exact ID and existing abbreviated-ID lookup; adaptive length SHALL only affect newly generated IDs.

#### Scenario: Existing short ID still resolves
- **GIVEN** an issue created with the old fixed 3-character ID
- **WHEN** user runs `sbeads show <id>`
- **THEN** the issue is returned successfully

