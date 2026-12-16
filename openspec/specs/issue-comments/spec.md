# issue-comments Specification

## Purpose
TBD - created by archiving change classic-beads-alignment. Update Purpose after archive.
## Requirements
### Requirement: Comments storage
The backend SHALL store comments in a `comments(id TEXT PRIMARY KEY, issue_id TEXT NOT NULL, author TEXT NOT NULL, body TEXT NOT NULL, created_at TEXT NOT NULL)` table created via a versioned migration, with comments removed when an issue is force-deleted.

#### Scenario: Comment persisted
- **WHEN** a comment is added to an issue
- **THEN** it is stored with issue id, author, body, and timestamp

### Requirement: Comment commands
`sbeads comment add <issue-id> <text>` SHALL append a comment (author from `--author` or default agent/env), and `sbeads comments <issue-id>` SHALL list comments in chronological order.

#### Scenario: Add and list comment
- **WHEN** user runs `sbeads comment add sbeads-abc "blocked on schema"` then `sbeads comments sbeads-abc`
- **THEN** the listing shows the comment body and author

### Requirement: Issue show displays comment count
`sbeads show <id>` SHALL display the number of comments for the issue.

#### Scenario: Show comment count
- **GIVEN** an issue with two comments
- **WHEN** user runs `sbeads show <id>`
- **THEN** output includes a comment count of 2

