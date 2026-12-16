## ADDED Requirements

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
