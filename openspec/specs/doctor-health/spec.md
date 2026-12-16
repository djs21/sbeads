# doctor-health Specification

## Purpose
TBD - created by archiving change classic-beads-alignment. Update Purpose after archive.
## Requirements
### Requirement: Doctor health checks
`sbeads doctor` SHALL run and report: HMAC-SHA256 verification of every issue row, `auth.key` existence and 0600 permissions, database schema version vs known binary version, orphan dependency edges, orphaned or malformed hierarchical IDs, JSONL export drift (when `.sbeads/issues.jsonl` exists), and bundled skill sync status.

#### Scenario: Healthy workspace
- **GIVEN** a workspace with valid HMAC signatures, correct permissions, current schema, and no orphans
- **WHEN** user runs `sbeads doctor`
- **THEN** every check reports OK and the command exits 0

#### Scenario: Tampered issue detected
- **GIVEN** an issue row whose stored HMAC does not match its contents
- **WHEN** user runs `sbeads doctor`
- **THEN** the tamper check reports the issue id as failed and the command exits non-zero

#### Scenario: Orphan dependency reported
- **GIVEN** a dependency edge referencing a nonexistent issue
- **WHEN** user runs `sbeads doctor`
- **THEN** the check reports the orphan edge and exits non-zero

#### Scenario: Orphan hierarchical child reported
- **GIVEN** a hierarchical issue such as `sbeads-abc.1` whose parent `sbeads-abc` does not exist
- **WHEN** user runs `sbeads doctor` or `sbeads doctor --json`
- **THEN** the hierarchy check reports the offending child id as failed and the command exits non-zero

#### Scenario: Malformed hierarchical ID reported
- **GIVEN** an issue whose ID has a non-numeric, zero, leading-zero, or over-depth hierarchy suffix
- **WHEN** user runs `sbeads doctor`
- **THEN** the hierarchy check reports the malformed id and the command exits non-zero

#### Scenario: Doctor fix leaves missing hierarchy parent unresolved
- **GIVEN** an orphaned hierarchical child
- **WHEN** user runs `sbeads doctor --fix`
- **THEN** doctor does not invent a parent issue and the hierarchy check still reports failure

### Requirement: Doctor fix and JSON output
`sbeads doctor --fix` SHALL repair safe issues (e.g. re-signing legacy unsigned rows, re-applying `.gitignore` protection) while leaving unrepairable failures reported; `sbeads doctor --json` SHALL emit structured check results.

#### Scenario: Fix legacy unsigned rows
- **GIVEN** legacy issue rows with empty `mutation_hash`
- **WHEN** user runs `sbeads doctor --fix`
- **THEN** the rows are signed and a subsequent `sbeads doctor` passes the HMAC check

#### Scenario: Doctor JSON
- **WHEN** user runs `sbeads doctor --json`
- **THEN** stdout is valid JSON containing each check's name, status, and details

