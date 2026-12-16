# project-memories Specification

## Purpose
TBD - created by archiving change classic-beads-alignment. Update Purpose after archive.
## Requirements
### Requirement: Memories storage
The backend SHALL store project memories in a `memories(key TEXT PRIMARY KEY, value TEXT NOT NULL, created_at TEXT NOT NULL, updated_at TEXT NOT NULL)` table created via a versioned migration.

#### Scenario: Memory persisted
- **WHEN** a memory is saved with a key and value
- **THEN** it is stored and can be read back with matching timestamps

### Requirement: Remember command
`sbeads remember <key> [value]` SHALL store or update a key/value memory; `--key` SHALL allow single-word content as the value.

#### Scenario: Remember key and value
- **WHEN** user runs `sbeads remember stack "Go + SQLite"`
- **THEN** the memory `stack` has value `Go + SQLite`

#### Scenario: Recall exact key
- **WHEN** user runs `sbeads recall stack`
- **THEN** only the value for `stack` is printed

#### Scenario: Missing key fails
- **WHEN** user runs `sbeads recall missing`
- **THEN** the command exits non-zero and stores nothing

### Requirement: Recall listing and forget
`sbeads recall` without arguments SHALL list all memories; `sbeads forget <key>` SHALL delete an existing memory and fail for unknown keys.

#### Scenario: List memories
- **WHEN** user runs `sbeads recall`
- **THEN** all stored key/value memories are listed

#### Scenario: Forget removes memory
- **WHEN** user runs `sbeads forget stack`
- **THEN** the memory is removed and subsequent recall fails

### Requirement: Memories JSONL sync
`sbeads export` SHALL include memories as `record_type: "memory"` JSONL records and `sbeads import` SHALL restore them, ignoring unknown record types safely.

#### Scenario: Export and import memories
- **GIVEN** stored memories
- **WHEN** user exports to JSONL and imports into a fresh database
- **THEN** the memories are present with the same keys and values

