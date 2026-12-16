# agent-prime Specification

## Purpose
TBD - created by archiving change classic-beads-alignment. Update Purpose after archive.
## Requirements
### Requirement: Prime workflow context
`sbeads prime` SHALL print compact workflow context for agents: counts of ready, claimed, blocked, and closed issues, the top ready issues ordered by priority, stored project memories, and workflow command hints (`ready`, `show`, `claim`, `close`).

#### Scenario: Prime output includes workflow state
- **GIVEN** a database with ready issues and stored memories
- **WHEN** user runs `sbeads prime`
- **THEN** output includes ready/claimed/blocked counts, top ready issues, memories, and workflow hints

### Requirement: Prime JSON output
`sbeads prime --json` SHALL emit the same context as structured JSON with stable field names.

#### Scenario: Prime JSON
- **WHEN** user runs `sbeads prime --json`
- **THEN** valid JSON with counts, ready issues, and memories is printed

