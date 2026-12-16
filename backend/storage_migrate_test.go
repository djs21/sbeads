package backend

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMigrationRunnerFreshDB(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "fresh.db")
	if err := CreateTables(dbPath); err != nil {
		t.Fatalf("CreateTables failed: %v", err)
	}
	storage, err := NewStorage(dbPath)
	if err != nil {
		t.Fatalf("NewStorage failed: %v", err)
	}
	defer storage.Close()

	v, err := storage.SchemaVersion()
	if err != nil {
		t.Fatalf("SchemaVersion failed: %v", err)
	}
	if v != KnownSchemaVersion {
		t.Fatalf("expected schema version %d, got %d", KnownSchemaVersion, v)
	}
	if KnownVersion() != KnownSchemaVersion {
		t.Fatalf("KnownVersion mismatch")
	}

	// v2 tables exist
	for _, table := range []string{"memories", "issue_labels", "comments", "schema_meta", "schema_migrations"} {
		var name string
		err := storage.db.QueryRow("SELECT name FROM sqlite_master WHERE type='table' AND name=?", table).Scan(&name)
		if err != nil {
			t.Errorf("expected table %s: %v", table, err)
		}
	}
}

func TestMigrationRunnerIdempotent(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "idem.db")
	for i := 0; i < 3; i++ {
		if err := CreateTables(dbPath); err != nil {
			t.Fatalf("CreateTables run %d failed: %v", i, err)
		}
	}
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open failed: %v", err)
	}
	defer db.Close()
	var count int
	if err := db.QueryRow("SELECT COUNT(1) FROM schema_migrations").Scan(&count); err != nil {
		t.Fatalf("count migrations failed: %v", err)
	}
	if count != KnownSchemaVersion {
		t.Fatalf("expected %d migration records, got %d", KnownSchemaVersion, count)
	}
}

func TestMigrationRunnerAdoptsLegacyDB(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "legacy.db")
	raw, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("raw open failed: %v", err)
	}
	legacySchema := `CREATE TABLE issues (
		id TEXT PRIMARY KEY, title TEXT NOT NULL, issue_type TEXT NOT NULL,
		priority INTEGER NOT NULL DEFAULT 0, description TEXT,
		is_blocked INTEGER DEFAULT 0, is_closed INTEGER DEFAULT 0, is_claimed INTEGER DEFAULT 0,
		created_at TEXT NOT NULL, updated_at TEXT NOT NULL
	);
	CREATE TABLE dependencies (child_id TEXT NOT NULL, parent_id TEXT NOT NULL, PRIMARY KEY (child_id, parent_id));`
	if _, err := raw.Exec(legacySchema); err != nil {
		t.Fatalf("legacy schema failed: %v", err)
	}
	if _, err := raw.Exec("INSERT INTO issues (id, title, issue_type, priority, description, created_at, updated_at) VALUES ('old-abc', 'Legacy', 'task', 2, '', '2025-01-01T00:00:00Z', '2025-01-01T00:00:00Z')"); err != nil {
		t.Fatalf("legacy insert failed: %v", err)
	}
	_ = raw.Close()

	if err := CreateTables(dbPath); err != nil {
		t.Fatalf("CreateTables on legacy DB failed: %v", err)
	}
	storage, err := NewStorage(dbPath)
	if err != nil {
		t.Fatalf("NewStorage failed: %v", err)
	}
	defer storage.Close()

	iss, err := storage.GetIssue("old-abc")
	if err != nil {
		t.Fatalf("legacy row lost: %v", err)
	}
	if iss.Title != "Legacy" {
		t.Errorf("unexpected title %q", iss.Title)
	}
	v, _ := storage.SchemaVersion()
	if v != KnownSchemaVersion {
		t.Errorf("expected version %d after adoption, got %d", KnownSchemaVersion, v)
	}
}

func TestSchemaSkewGuard(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "skew.db")
	if err := CreateTables(dbPath); err != nil {
		t.Fatalf("CreateTables failed: %v", err)
	}
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open failed: %v", err)
	}
	future := KnownSchemaVersion + 3
	if _, err := db.Exec("UPDATE schema_meta SET value = ? WHERE key = 'schema_version'", fmt.Sprint(future)); err != nil {
		t.Fatalf("setting future version failed: %v", err)
	}
	_ = db.Close()

	// Rejected by default
	err = CreateTablesWithOptions(dbPath, Options{})
	if err == nil {
		t.Fatalf("expected skew error, got nil")
	}
	if !strings.Contains(err.Error(), fmt.Sprintf("v%d", future)) || !strings.Contains(err.Error(), fmt.Sprintf("v%d", KnownSchemaVersion)) {
		t.Errorf("error should mention both versions, got: %v", err)
	}

	// NewStorage rejects too
	if _, err := NewStorageWithOptions(dbPath, Options{}); err == nil {
		t.Fatalf("expected NewStorage skew error")
	}

	// Bypass via option
	if err := CreateTablesWithOptions(dbPath, Options{IgnoreSchemaSkew: true}); err != nil {
		t.Fatalf("expected bypass to succeed, got: %v", err)
	}
	st, err := NewStorageWithOptions(dbPath, Options{IgnoreSchemaSkew: true})
	if err != nil {
		t.Fatalf("expected NewStorage bypass to succeed, got: %v", err)
	}
	_ = st.Close()

	// Bypass via env
	t.Setenv("SBEADS_IGNORE_SCHEMA_SKEW", "1")
	st2, err := NewStorage(dbPath)
	if err != nil {
		t.Fatalf("expected env bypass to succeed, got: %v", err)
	}
	_ = st2.Close()
}

func TestForwardMigrationFromV1(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "v1.db")
	if err := CreateTables(dbPath); err != nil {
		t.Fatalf("CreateTables failed: %v", err)
	}
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open failed: %v", err)
	}
	// Simulate a database that only knows migration v1.
	if _, err := db.Exec("DROP TABLE memories; DROP TABLE issue_labels; DROP TABLE comments;"); err != nil {
		t.Fatalf("dropping v2 tables failed: %v", err)
	}
	if _, err := db.Exec("DELETE FROM schema_migrations WHERE version > 1; UPDATE schema_meta SET value='1' WHERE key='schema_version';"); err != nil {
		t.Fatalf("resetting to v1 failed: %v", err)
	}
	_ = db.Close()

	if err := CreateTables(dbPath); err != nil {
		t.Fatalf("forward migration failed: %v", err)
	}
	storage, err := NewStorage(dbPath)
	if err != nil {
		t.Fatalf("NewStorage failed: %v", err)
	}
	defer storage.Close()
	v, _ := storage.SchemaVersion()
	if v != KnownSchemaVersion {
		t.Errorf("expected forward migration to %d, got %d", KnownSchemaVersion, v)
	}
	if err := storage.SetMemory("k", "v"); err != nil {
		t.Errorf("v2 table memories should exist after forward migration: %v", err)
	}
}

func TestAuthKeyInfo(t *testing.T) {
	dir := t.TempDir()
	exists, _, err := AuthKeyInfo(dir)
	if err != nil || exists {
		t.Fatalf("expected missing key, got exists=%v err=%v", exists, err)
	}
	if _, err := EnsureAuthKey(dir); err != nil {
		t.Fatalf("EnsureAuthKey failed: %v", err)
	}
	exists, mode, err := AuthKeyInfo(dir)
	if err != nil || !exists {
		t.Fatalf("expected existing key, got exists=%v err=%v", exists, err)
	}
	if mode != 0600 {
		t.Errorf("expected mode 0600, got %04o", mode)
	}
	if err := os.Chmod(filepath.Join(dir, AuthKeyFileName), 0644); err != nil {
		t.Fatalf("chmod failed: %v", err)
	}
	exists, mode, _ = AuthKeyInfo(dir)
	if !exists || mode != 0644 {
		t.Errorf("expected permissive mode to be observed, got %04o", mode)
	}
}
