# id-format Specification

## Purpose
TBD - created by archiving change cli-modernization-and-core-fixes. Update Purpose after archive.
## Requirements
### Requirement: REQ-IDF-1: 3-character hash ID generation with configurable/default project prefix
The system SHALL generate new issue identifiers using a 3-character lowercase hexadecimal or alphanumeric hash string prefixed with the project or tracker namespace (e.g., `sbeads-xxx` or `issue-xxx`), and SHALL automatically resolve collisions upon generation.

#### Scenario: Generation with default prefix
- **WHEN** an issue is created without custom configuration
- **THEN** the generated identifier matches the regular expression pattern `^(sbeads|issue)-[0-9a-f]{3}$`

#### Scenario: Collision avoidance during ID generation
- **WHEN** the generator generates a 3-character hash that already exists in the target storage
- **THEN** the system generates another distinct 3-character hash without failing the creation request

#### Scenario: Subcommand lookup by short ID
- **WHEN** user invokes commands like `sbeads show <id>`, `sbeads claim <id>`, or `sbeads close <id>` with the 3-character hash ID
- **THEN** the system matches and operates on the corresponding issue record

### Requirement: REQ-IDF-2: Hierarchical child ID format
In addition to flat `<prefix>-<hash>` IDs, `sbeads` SHALL support hierarchical child IDs formatted as `<parent-id>.<n>` where `<n>` is a positive decimal integer without leading zeros. Hierarchy segments MUST be counted below the root ID, with a maximum of three child segments. Flat root ID generation and adaptive Base36 hash behavior MUST remain unchanged.

#### Scenario: Child ID format
- **WHEN** a child is created under parent `sbeads-abc`
- **THEN** its identifier matches `^sbeads-abc\.[1-9][0-9]*$`

#### Scenario: Invalid hierarchy segments rejected as parents
- **WHEN** an ID contains a zero, leading-zero, or non-numeric hierarchy segment
- **THEN** hierarchy validation reports it as malformed rather than treating it as a valid parent or child

#### Scenario: Flat IDs remain unchanged
- **WHEN** a root issue is created without `--parent`
- **THEN** its identifier remains `<prefix>-<adaptive Base36 hash>` with no dot segment

