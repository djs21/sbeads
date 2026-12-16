package main

import (
	"strings"
	"testing"
)

func TestDoctorHierarchyCheck(t *testing.T) {
	t.Run("healthy hierarchy passes", func(t *testing.T) {
		setupTestDB(t)
		withIsolatedSkills(t)
		rootOut, err := executeCmd("create", "Root")
		if err != nil {
			t.Fatalf("create root: %v", err)
		}
		rootID := parseCreatedID(t, rootOut)
		if _, err := executeCmd("create", "Child", "--parent", rootID); err != nil {
			t.Fatalf("create child: %v", err)
		}
		out, err := executeCmd("doctor")
		if err != nil {
			t.Fatalf("doctor: %v\n%s", err, out)
		}
		if !strings.Contains(out, "[OK] hierarchy") {
			t.Errorf("expected hierarchy OK:\n%s", out)
		}
	})

	t.Run("orphan child fails", func(t *testing.T) {
		dbPath := setupTestDB(t)
		withIsolatedSkills(t)
		out, err := executeCmd("create", "Root")
		if err != nil {
			t.Fatal(err)
		}
		_ = parseCreatedID(t, out)
		orphan := "sbeads-missing-parent.1"
		insertSignedIssue(t, dbPath, orphan, "Orphan")
		docOut, err := executeCmd("doctor")
		if err == nil {
			t.Fatalf("expected failure:\n%s", docOut)
		}
		if !strings.Contains(docOut, "[FAIL] hierarchy") || !strings.Contains(docOut, orphan) {
			t.Errorf("expected orphan report:\n%s", docOut)
		}
		fixOut, err := executeCmd("doctor", "--fix")
		if err == nil {
			t.Fatalf("doctor --fix must not invent parent:\n%s", fixOut)
		}
		if !strings.Contains(fixOut, "[FAIL] hierarchy") || !strings.Contains(fixOut, orphan) {
			t.Errorf("expected hierarchy still failing after fix:\n%s", fixOut)
		}
	})

	t.Run("malformed hierarchy id fails", func(t *testing.T) {
		dbPath := setupTestDB(t)
		withIsolatedSkills(t)
		if _, err := executeCmd("create", "Root"); err != nil {
			t.Fatal(err)
		}
		insertSignedIssue(t, dbPath, "sbeads-bad.01", "Bad")
		out, err := executeCmd("doctor", "--json")
		if err == nil {
			t.Fatalf("expected failure:\n%s", out)
		}
		if !strings.Contains(out, `"hierarchy"`) || !strings.Contains(out, "sbeads-bad.01") {
			t.Errorf("expected malformed report:\n%s", out)
		}
	})
}
