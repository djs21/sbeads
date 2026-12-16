# cli-json-output Specification

## Purpose
TBD - created by archiving change classic-beads-alignment. Update Purpose after archive.
## Requirements
### Requirement: Consistent --json support
Commands that produce structured data (`create`, `update`, `close`, `claim`, `unclaim`, `reopen`, `block`, `unblock`, `assign`, `delete`, `dep add/list/rm`, `list`, `ready`, `show`, `export`, `import`, `init`, `prime`, `remember`, `recall`, `forget`, `label add/rm/list`, `comment add`/`comments`, `doctor`, `skill status`) SHALL accept `--json` and emit valid JSON to stdout.

#### Scenario: JSON flag on mutation
- **WHEN** user runs `sbeads create "Task" --json`
- **THEN** stdout contains a single valid JSON object describing the created issue and no human text

#### Scenario: JSON flag on reads
- **WHEN** user runs `sbeads list --json` or `sbeads show <id> --json` or `sbeads ready --json`
- **THEN** stdout contains valid JSON arrays/objects with stable field names

### Requirement: Shared JSON encoder
CLI command slices SHALL use one shared JSON output helper (fields and error encoding centralized) rather than ad-hoc `encoding/json` calls per command.

#### Scenario: Shared helper encodes issue
- **WHEN** a command emits an issue as JSON
- **THEN** it uses the shared helper and produces the same field names across commands

