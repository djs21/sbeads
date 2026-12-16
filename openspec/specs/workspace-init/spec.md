# workspace-init Specification

## Purpose
TBD - created by archiving change classic-beads-alignment. Update Purpose after archive.
## Requirements
### Requirement: Explicit init command
`sbeads init` SHALL initialize the current repository workspace idempotently: ensure `.sbeads/` exists, create `.sbeads/auth.key` with 0600 permissions when absent, run schema migrations, ensure `.gitignore` protection, write the AGENTS.md onboarding marker when absent, and trigger skill sync.

#### Scenario: Init on fresh repository
- **GIVEN** a git repository with no `.sbeads/` directory
- **WHEN** user runs `sbeads init`
- **THEN** `.sbeads/` and `.sbeads/auth.key` (0600) exist, the database schema is initialized, and init prints next steps

#### Scenario: Init is idempotent
- **GIVEN** an already initialized workspace
- **WHEN** user runs `sbeads init` again
- **THEN** it exits successfully without overwriting existing data or auth key

### Requirement: Init flags
`sbeads init` SHALL support `--prefix <string>`, `--quiet`, and `--json`.

#### Scenario: Quiet init
- **WHEN** user runs `sbeads init --quiet`
- **THEN** no human-oriented summary is printed and exit code is 0

#### Scenario: JSON init
- **WHEN** user runs `sbeads init --json`
- **THEN** valid JSON describing the initialized workspace is printed

