# classic-identity Specification

## Purpose
TBD - created by archiving change classic-beads-alignment. Update Purpose after archive.
## Requirements
### Requirement: Classic Beads in Go positioning
`README.md` SHALL present `sbeads` as "Classic Beads in Go" and include a "Relationship to upstream beads" section comparing storage (SQLite WAL vs Dolt), sync (JSONL export/import vs `bd dolt push/pull`), integrity (HMAC-SHA256 vs none), and explicitly listing non-goals (Dolt, HTTP server, MCP, formulas/gates, external tracker sync, federation). Hierarchical child IDs SHALL be documented as a supported `sbeads` capability rather than listed as a non-goal.

#### Scenario: Reader finds upstream comparison
- **WHEN** a reader opens `README.md`
- **THEN** the document states the "Classic Beads in Go" identity, contains the upstream comparison, and its non-goals list does not include hierarchical child IDs

#### Scenario: Hierarchical child IDs documented as supported
- **WHEN** a reader inspects `README.md` or `skills/sbeads/SKILL.md`
- **THEN** the documents describe `--parent`, `<parent>.<n>` child ID format, depth limit, and non-blocking hierarchy semantics

### Requirement: Remove stale upstream-parity claims
`README.md` SHALL NOT describe the database resolution order as the "standard beads search order"; it SHALL describe the sbeads-specific resolution order (`SBEADS_DIR`, `SBEADS_DB`, repository-scoped `.sbeads/` ancestor search stopping at the git root, default at main worktree root).

#### Scenario: No stale wording remains
- **WHEN** `README.md` is searched for "standard beads search order"
- **THEN** no match is found and the resolution section describes the sbeads order only

### Requirement: Root CLI help carries the identity
`sbeads` invoked with no arguments or `--help` SHALL show a short description identifying it as the Classic Beads issue tracker in Go rather than "Minimal issue tracker".

#### Scenario: Root help tagline
- **WHEN** user runs `sbeads --help`
- **THEN** the usage description identifies sbeads as Classic Beads in Go

