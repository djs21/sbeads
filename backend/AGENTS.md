# Backend

## Purpose

SQLite persistence engine and database operations for sbeads.

## Ownership

- Storage interface definitions (`Storage`) and SQLite implementation (`StorageImpl`)
- Versioned schema migrations (`storage_migrate.go`), table creation, and indices
- SQLite connection lifecycle, WAL configuration, and busy timeouts
- Issue CRUD, dependency persistence, hierarchical child allocation/audit (`storage_hierarchy.go`), transactional deletion (with cascade), and query execution
- Project memories (`storage_memory.go`), labels (`storage_label.go`), comments (`storage_comment.go`), integrity audit/fix (`storage_audit.go`), and JSONL sync including memory records (`storage_sync.go`)

## Local Contracts

- SQLite driver must use pure-Go implementation `modernc.org/sqlite` with `CGO_ENABLED=0`
- Issue mutation records are signed with HMAC-SHA256 using `.sbeads/auth.key` (strictly enforcing 0600 file permissions)
- Connections configure WAL mode and busy timeout via connection string parameters: `_journal_mode=WAL&_busy_timeout=5000`
- Connection pool limits open connections to 1 (`db.SetMaxOpenConns(1)`) to avoid file locking conflicts
- Storage creates missing parent directories automatically with permissions `0755`
- Default database file resolves to `.sbeads/sbeads.db`
- Schema is managed by an ordered migration runner (`KnownSchemaVersion = 2`): baseline v1 covers existing tables/indices/columns; v2 adds `memories`, `issue_labels`, `comments`; `schema_meta` stores `schema_version`, active `prefix`, and `skill_sync_hash`; `schema_migrations` records applied versions
- Opening a database whose `schema_version` exceeds the binary's known version fails with an actionable error unless `Options.IgnoreSchemaSkew` is set (from `--ignore-schema-skew` or `SBEADS_IGNORE_SCHEMA_SKEW=1`), which proceeds with a stderr warning
- Issue listings and dependency queries sort `priority ASC, created_at ASC, id ASC` (lower priority number = more urgent)
- Root ID collision retry steps the hash length up (`NextRetryLength`) while preserving the prefix; new root IDs size hash length by issue count. Child IDs use `<parent>.<n>` and retry the next direct-child suffix on collision; hierarchy is derived from the ID with max depth 3 and never creates dependency edges
- `memories` stores key/value facts; `issue_labels` and `comments` cascade-delete with their issue
- Deleting an issue with hierarchical children is refused unless cascade is true; cascade atomically removes all descendants plus their dependency rows, labels, and comments
- JSONL export emits issues, dependencies, and `record_type: "memory"` records; import skips unknown record types safely; full hierarchical IDs round-trip with no format change and no schema version bump
- Integrity audit API (`VerifyAllIssueSignatures`, `FixSignatures`, `OrphanDependencies`, `HierarchyIssues`, `AuthKeyInfo`, `SchemaVersion`, `KnownVersion`, `CountIssues`) backs `sbeads doctor`

## Work Guidance

- Ensure all SQL statements use query parameters rather than string concatenation
- Handle closed database handles cleanly during application shutdown
- Maintain collision retry logic with adaptive hash lengths when inserting new records
- Add durable schema changes as new numbered migrations rather than editing existing ones
- Keep every source and test file under 400 LOC

## Verification

- Run test suite: `go test ./backend/...`

## Child DOX Index

(No child DOX files)
