# schema-versioning Specification

## Purpose
TBD - created by archiving change classic-beads-alignment. Update Purpose after archive.
## Requirements
### Requirement: Versioned migration runner
The backend SHALL maintain `schema_meta(key, value)` with a `schema_version` entry and a `schema_migrations(version, applied_at)` audit table, applying ordered migrations idempotently on open. Baseline version `1` covers the existing schema (issues, dependencies, indices, `agent`/`assignee`/`mutation_hash` columns); version `2` adds the quick-win tables (`memories`, `issue_labels`, `comments`). Current known schema version SHALL be `2`.

#### Scenario: Fresh database reaches current version
- **WHEN** a new database file is opened
- **THEN** `schema_version` is `2` and baseline plus quick-win tables exist

#### Scenario: Migration is idempotent
- **GIVEN** a database already at version 2
- **WHEN** it is opened again
- **THEN** no migration is re-applied and `schema_migrations` has a single record per version

#### Scenario: Legacy database is adopted
- **GIVEN** a database created before schema versioning with existing tables and columns
- **WHEN** it is opened
- **THEN** it is adopted at version 1 and migrated to version 2 without data loss

### Requirement: Schema skew guard
When opening a database whose `schema_version` is greater than the highest version known by the binary, the tool SHALL fail with an actionable error stating both versions and suggesting upgrade instructions.

#### Scenario: Newer database rejected
- **GIVEN** a database at `schema_version` 5 and a binary that knows up to version 2
- **WHEN** any command opens the database
- **THEN** the command exits non-zero with a message containing both the database version and the binary's maximum version

### Requirement: Skew escape hatch
The guard SHALL be bypassable with the global flag `--ignore-schema-skew` or environment variable `SBEADS_IGNORE_SCHEMA_SKEW=1`, emitting a warning to stderr while proceeding.

#### Scenario: Bypass via environment variable
- **GIVEN** a newer-schema database and `SBEADS_IGNORE_SCHEMA_SKEW=1`
- **WHEN** user runs a read command
- **THEN** the command proceeds and prints a skew warning to stderr

#### Scenario: Bypass via flag
- **GIVEN** a newer-schema database
- **WHEN** user runs `sbeads --ignore-schema-skew ready`
- **THEN** the command proceeds and prints a skew warning to stderr

### Requirement: Schema version reporting API
The backend SHALL expose the current database schema version and the binary's highest known version for use by `doctor` and `version` output.

#### Scenario: Version reporting
- **WHEN** callers request schema version information
- **THEN** both the database version and the known binary version are returned

