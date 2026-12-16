package backend

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// KnownSchemaVersion is the highest schema version this binary understands.
const KnownSchemaVersion = 2

// Options controls database open behavior.
type Options struct {
	IgnoreSchemaSkew bool
}

type migration struct {
	version int
	apply   func(tx *sql.Tx) error
}

// migrations is the ordered list of schema upgrades. Append new versions; never edit shipped ones.
var migrations = []migration{
	{version: 1, apply: migrateV1},
	{version: 2, apply: migrateV2},
}

// EnvIgnoreSchemaSkew reports whether SBEADS_IGNORE_SCHEMA_SKEW requests bypassing the guard.
func EnvIgnoreSchemaSkew() bool {
	v := strings.TrimSpace(strings.ToLower(os.Getenv("SBEADS_IGNORE_SCHEMA_SKEW")))
	return v == "1" || v == "true" || v == "yes" || v == "on"
}

// CreateTables creates the SQLite tables and applies ordered migrations.
func CreateTables(path string) error {
	return CreateTablesWithOptions(path, Options{IgnoreSchemaSkew: EnvIgnoreSchemaSkew()})
}

// CreateTablesWithOptions opens path, enforces the schema guard and applies pending migrations.
func CreateTablesWithOptions(path string, opts Options) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("creating database directory: %w", err)
	}
	db, err := sql.Open("sqlite", fmt.Sprintf("%s?_journal_mode=WAL&_busy_timeout=5000", path))
	if err != nil {
		return err
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	return ensureSchema(db, opts)
}

// ensureSchema creates meta tables, enforces the schema skew guard and runs pending migrations.
func ensureSchema(db *sql.DB, opts Options) error {
	metaDDL := `CREATE TABLE IF NOT EXISTS schema_meta (
		key TEXT PRIMARY KEY,
		value TEXT NOT NULL
	);
	CREATE TABLE IF NOT EXISTS schema_migrations (
		version INTEGER PRIMARY KEY,
		applied_at TEXT NOT NULL
	);`
	if _, err := db.Exec(metaDDL); err != nil {
		return fmt.Errorf("creating schema metadata tables: %w", err)
	}

	current, err := readSchemaVersion(db)
	if err != nil {
		return fmt.Errorf("reading schema version: %w", err)
	}
	if current > KnownSchemaVersion {
		msg := fmt.Sprintf("schema version mismatch: database is at v%d, binary knows up to v%d; upgrade sbeads (or rebuild from source), or bypass with --ignore-schema-skew / SBEADS_IGNORE_SCHEMA_SKEW=1", current, KnownSchemaVersion)
		if !opts.IgnoreSchemaSkew {
			return fmt.Errorf("%s", msg)
		}
		fmt.Fprintf(os.Stderr, "warning: ignoring schema skew (%s)\n", msg)
		return nil
	}

	for _, m := range migrations {
		if m.version <= current {
			continue
		}
		tx, err := db.Begin()
		if err != nil {
			return fmt.Errorf("starting migration v%d: %w", m.version, err)
		}
		if err := m.apply(tx); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("applying migration v%d: %w", m.version, err)
		}
		if _, err := tx.Exec("INSERT OR IGNORE INTO schema_migrations (version, applied_at) VALUES (?, ?)", m.version, time.Now().Format(time.RFC3339)); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("recording migration v%d: %w", m.version, err)
		}
		if _, err := tx.Exec("INSERT INTO schema_meta (key, value) VALUES ('schema_version', ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value", strconv.Itoa(m.version)); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("updating schema_version to v%d: %w", m.version, err)
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("committing migration v%d: %w", m.version, err)
		}
	}
	return nil
}

func readSchemaVersion(db *sql.DB) (int, error) {
	var raw string
	err := db.QueryRow("SELECT value FROM schema_meta WHERE key = 'schema_version'").Scan(&raw)
	if err == sql.ErrNoRows {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(strings.TrimSpace(raw))
}

// SchemaVersion returns the database's recorded schema version.
func SchemaVersion(db *sql.DB) (int, error) {
	return readSchemaVersion(db)
}

// KnownVersion returns the highest schema version this binary knows.
func KnownVersion() int {
	return KnownSchemaVersion
}

// migrateV1 is the baseline schema (issues, dependencies, indices, agent/assignee/mutation_hash).
func migrateV1(tx *sql.Tx) error {
	schema := `CREATE TABLE IF NOT EXISTS issues (
		id TEXT PRIMARY KEY,
		title TEXT NOT NULL,
		issue_type TEXT NOT NULL,
		priority INTEGER NOT NULL DEFAULT 0,
		description TEXT,
		is_blocked INTEGER DEFAULT 0,
		is_closed INTEGER DEFAULT 0,
		is_claimed INTEGER DEFAULT 0,
		agent TEXT DEFAULT '',
		assignee TEXT DEFAULT '',
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL
	);
	CREATE TABLE IF NOT EXISTS dependencies (
		child_id TEXT NOT NULL,
		parent_id TEXT NOT NULL,
		PRIMARY KEY (child_id, parent_id)
	);
	CREATE INDEX IF NOT EXISTS idx_dependencies_parent ON dependencies(parent_id);
	CREATE INDEX IF NOT EXISTS idx_issues_status ON issues(is_closed, is_claimed, is_blocked);`
	if _, err := tx.Exec(schema); err != nil {
		return err
	}
	columns := []struct{ name, ddl string }{
		{"agent", "ALTER TABLE issues ADD COLUMN agent TEXT DEFAULT ''"},
		{"assignee", "ALTER TABLE issues ADD COLUMN assignee TEXT DEFAULT ''"},
		{"mutation_hash", "ALTER TABLE issues ADD COLUMN mutation_hash TEXT DEFAULT ''"},
	}
	for _, c := range columns {
		if err := ensureColumnTx(tx, "issues", c.name, c.ddl); err != nil {
			return err
		}
	}
	return nil
}

// migrateV2 adds quick-win tables: memories, issue_labels, comments.
func migrateV2(tx *sql.Tx) error {
	_, err := tx.Exec(`CREATE TABLE IF NOT EXISTS memories (
		key TEXT PRIMARY KEY,
		value TEXT NOT NULL,
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL
	);
	CREATE TABLE IF NOT EXISTS issue_labels (
		issue_id TEXT NOT NULL,
		label TEXT NOT NULL,
		PRIMARY KEY (issue_id, label)
	);
	CREATE INDEX IF NOT EXISTS idx_issue_labels_label ON issue_labels(label);
	CREATE TABLE IF NOT EXISTS comments (
		id TEXT PRIMARY KEY,
		issue_id TEXT NOT NULL,
		author TEXT NOT NULL,
		body TEXT NOT NULL,
		created_at TEXT NOT NULL
	);
	CREATE INDEX IF NOT EXISTS idx_comments_issue ON comments(issue_id);`)
	return err
}

func ensureColumnTx(tx *sql.Tx, table, column, ddl string) error {
	rows, err := tx.Query(fmt.Sprintf("PRAGMA table_info(%s)", table))
	if err != nil {
		return err
	}
	found := false
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull, pk int
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			_ = rows.Close()
			return err
		}
		if name == column {
			found = true
		}
	}
	if err := rows.Close(); err != nil {
		return err
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if found {
		return nil
	}
	_, err = tx.Exec(ddl)
	return err
}

// CountIssues returns the number of issue rows in the database.
func (s *StorageImpl) CountIssues() (int, error) {
	var count int
	if err := s.db.QueryRow("SELECT COUNT(1) FROM issues").Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}

// GetMeta reads a schema_meta key; missing keys return an empty string.
func (s *StorageImpl) GetMeta(key string) (string, error) {
	var value string
	err := s.db.QueryRow("SELECT value FROM schema_meta WHERE key = ?", key).Scan(&value)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return value, err
}

// SetMeta writes a schema_meta key.
func (s *StorageImpl) SetMeta(key, value string) error {
	_, err := s.db.Exec("INSERT INTO schema_meta (key, value) VALUES (?, ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value", key, value)
	return err
}

// SchemaVersion returns the database's schema version via the storage handle.
func (s *StorageImpl) SchemaVersion() (int, error) {
	return readSchemaVersion(s.db)
}
