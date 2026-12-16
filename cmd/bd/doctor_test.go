package main

import (
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	_ "modernc.org/sqlite"
)

func withIsolatedSkills(t *testing.T) {
	t.Helper()
	t.Setenv("SBEADS_SKILLS_DIR", filepath.Join(t.TempDir(), "skills"))
}

func TestDoctorHealthyAndTamper(t *testing.T) {
	t.Run("healthy workspace passes", func(t *testing.T) {
		setupTestDB(t)
		withIsolatedSkills(t)
		if _, err := executeCmd("create", "Healthy"); err != nil {
			t.Fatalf("create failed: %v", err)
		}
		out, err := executeCmd("doctor")
		if err != nil {
			t.Fatalf("doctor failed: %v\n%s", err, out)
		}
		if !strings.Contains(out, "[OK] hmac") || !strings.Contains(out, "no failures") {
			t.Errorf("unexpected doctor output:\n%s", out)
		}
	})

	t.Run("tampered row fails", func(t *testing.T) {
		dbPath := setupTestDB(t)
		withIsolatedSkills(t)
		out, err := executeCmd("create", "Original")
		if err != nil {
			t.Fatalf("create failed: %v", err)
		}
		id := parseCreatedID(t, out)
		db, err := sql.Open("sqlite", dbPath)
		if err != nil {
			t.Fatalf("open db: %v", err)
		}
		if _, err := db.Exec("UPDATE issues SET title = 'Tampered' WHERE id = ?", id); err != nil {
			t.Fatalf("tamper: %v", err)
		}
		_ = db.Close()
		docOut, err := executeCmd("doctor")
		if err == nil {
			t.Fatalf("expected doctor failure on tampered row:\n%s", docOut)
		}
		if !strings.Contains(docOut, "[FAIL] hmac") || !strings.Contains(docOut, id) {
			t.Errorf("expected tamper report for %s:\n%s", id, docOut)
		}
	})

	t.Run("unsigned legacy row fixed with --fix", func(t *testing.T) {
		dbPath := setupTestDB(t)
		withIsolatedSkills(t)
		// Ensure schema exists through a normal command.
		if _, err := executeCmd("create", "Normal"); err != nil {
			t.Fatalf("create failed: %v", err)
		}
		db, err := sql.Open("sqlite", dbPath)
		if err != nil {
			t.Fatalf("open db: %v", err)
		}
		if _, err := db.Exec("INSERT INTO issues (id, title, issue_type, priority, description, is_blocked, is_closed, is_claimed, agent, assignee, created_at, updated_at, mutation_hash) VALUES ('legacy-1','Legacy','task',2,'',0,0,0,'','','2025-01-01T00:00:00Z','2025-01-01T00:00:00Z','')"); err != nil {
			t.Fatalf("insert legacy: %v", err)
		}
		_ = db.Close()
		if _, err := executeCmd("doctor"); err == nil {
			t.Fatalf("expected doctor failure for unsigned row")
		}
		fixOut, err := executeCmd("doctor", "--fix")
		if err != nil {
			t.Fatalf("doctor --fix failed: %v\n%s", err, fixOut)
		}
		if !strings.Contains(fixOut, "no failures") {
			t.Errorf("expected clean doctor after fix:\n%s", fixOut)
		}
	})

	t.Run("orphan dependency fails", func(t *testing.T) {
		dbPath := setupTestDB(t)
		withIsolatedSkills(t)
		out, err := executeCmd("create", "With orphan")
		if err != nil {
			t.Fatalf("create failed: %v", err)
		}
		id := parseCreatedID(t, out)
		db, err := sql.Open("sqlite", dbPath)
		if err != nil {
			t.Fatalf("open db: %v", err)
		}
		if _, err := db.Exec("INSERT INTO dependencies (child_id, parent_id) VALUES (?, 'ghost-id')", id); err != nil {
			t.Fatalf("insert orphan: %v", err)
		}
		_ = db.Close()
		docOut, err := executeCmd("doctor")
		if err == nil {
			t.Fatalf("expected orphan failure")
		}
		if !strings.Contains(docOut, "[FAIL] orphan_dependencies") || !strings.Contains(docOut, "ghost-id") {
			t.Errorf("expected orphan report:\n%s", docOut)
		}
	})

	t.Run("jsonl drift detected and fixed", func(t *testing.T) {
		dbPath := setupTestDB(t)
		withIsolatedSkills(t)
		out, err := executeCmd("create", "Drift task")
		if err != nil {
			t.Fatalf("create failed: %v", err)
		}
		id := parseCreatedID(t, out)
		exportPath := filepath.Join(filepath.Dir(dbPath), "issues.jsonl")
		if _, err := executeCmd("export", "-o", exportPath); err != nil {
			t.Fatalf("export failed: %v", err)
		}
		if _, err := executeCmd("update", id, "--title", "Drift updated"); err != nil {
			t.Fatalf("update failed: %v", err)
		}
		docOut, err := executeCmd("doctor")
		if err == nil || !strings.Contains(docOut, "[FAIL] jsonl_export") {
			t.Fatalf("expected jsonl drift failure:\n%s", docOut)
		}
		if fixOut, err := executeCmd("doctor", "--fix"); err != nil {
			t.Fatalf("doctor --fix failed: %v\n%s", err, fixOut)
		}
		if _, err := os.Stat(exportPath); err != nil {
			t.Fatalf("export file missing after fix: %v", err)
		}
	})

	t.Run("doctor json output", func(t *testing.T) {
		setupTestDB(t)
		withIsolatedSkills(t)
		jsonOut, err := executeCmd("doctor", "--json")
		if err != nil {
			t.Fatalf("doctor --json failed: %v\n%s", err, jsonOut)
		}
		var report struct {
			OK     bool `json:"ok"`
			Checks []struct {
				Name   string `json:"name"`
				Status string `json:"status"`
			} `json:"checks"`
		}
		if err := json.Unmarshal([]byte(jsonOut), &report); err != nil {
			t.Fatalf("invalid doctor JSON: %v\n%s", err, jsonOut)
		}
		if !report.OK || len(report.Checks) < 6 {
			t.Errorf("unexpected doctor JSON report: %+v", report)
		}
	})
}
