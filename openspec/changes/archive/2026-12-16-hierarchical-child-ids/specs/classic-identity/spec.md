## MODIFIED Requirements

### Requirement: Classic Beads in Go positioning
`README.md` SHALL present `sbeads` as "Classic Beads in Go" and include a "Relationship to upstream beads" section comparing storage (SQLite WAL vs Dolt), sync (JSONL export/import vs `bd dolt push/pull`), integrity (HMAC-SHA256 vs none), and explicitly listing non-goals (Dolt, HTTP server, MCP, formulas/gates, external tracker sync, federation). Hierarchical child IDs SHALL be documented as a supported `sbeads` capability rather than listed as a non-goal.

#### Scenario: Reader finds upstream comparison
- **WHEN** a reader opens `README.md`
- **THEN** the document states the "Classic Beads in Go" identity, contains the upstream comparison, and its non-goals list does not include hierarchical child IDs

#### Scenario: Hierarchical child IDs documented as supported
- **WHEN** a reader inspects `README.md` or `skills/sbeads/SKILL.md`
- **THEN** the documents describe `--parent`, `<parent>.<n>` child ID format, depth limit, and non-blocking hierarchy semantics
