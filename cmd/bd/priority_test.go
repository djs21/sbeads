package main

import (
	"strings"
	"testing"

	"sbeads/backend"
	"sbeads/internal/types"
)

func TestPriorityOrderingAndBadges(t *testing.T) {
	dbPath := setupTestDB(t)

	outLow, err := executeCmd("create", "Low Priority", "-p", "3")
	if err != nil {
		t.Fatalf("create p3 failed: %v", err)
	}
	idLow := parseCreatedID(t, outLow)
	outHigh, err := executeCmd("create", "High Priority", "-p", "0")
	if err != nil {
		t.Fatalf("create p0 failed: %v", err)
	}
	idHigh := parseCreatedID(t, outHigh)

	readyOut, err := executeCmd("ready")
	if err != nil {
		t.Fatalf("ready failed: %v", err)
	}
	if strings.Index(readyOut, idHigh) > strings.Index(readyOut, idLow) {
		t.Errorf("expected P0 before P3 in ready output:\n%s", readyOut)
	}
	if !strings.Contains(readyOut, "(P0/task)") || !strings.Contains(readyOut, "(P3/task)") {
		t.Errorf("expected priority badges in ready output:\n%s", readyOut)
	}

	listOut, err := executeCmd("list")
	if err != nil {
		t.Fatalf("list failed: %v", err)
	}
	if strings.Index(listOut, idHigh) > strings.Index(listOut, idLow) {
		t.Errorf("expected P0 before P3 in list output:\n%s", listOut)
	}

	if _, err := executeCmd("update", idLow, "-p", "7"); err == nil {
		t.Fatalf("expected update with priority 7 to fail")
	}
	if _, err := executeCmd("update", idLow, "-p", "1"); err != nil {
		t.Fatalf("expected update with priority 1 to succeed: %v", err)
	}

	// Legacy row with priority > 4 stays readable via the CLI.
	storage, err := backend.NewStorage(dbPath)
	if err != nil {
		t.Fatalf("open storage: %v", err)
	}
	legacy := &types.Issue{ID: "legacy-high", Title: "Legacy High", IssueType: "task", Priority: 9}
	if err := storage.CreateIssue(legacy); err != nil {
		t.Fatalf("create legacy row: %v", err)
	}
	_ = storage.Close()

	showOut, err := executeCmd("show", "legacy-high")
	if err != nil {
		t.Fatalf("show legacy row failed: %v", err)
	}
	if !strings.Contains(showOut, "Priority: 9") {
		t.Errorf("expected stored legacy priority to render, got:\n%s", showOut)
	}
	listOut, err = executeCmd("list")
	if err != nil {
		t.Fatalf("list with legacy row failed: %v", err)
	}
	if !strings.Contains(listOut, "(P9/task)") {
		t.Errorf("expected legacy badge (P9/task), got:\n%s", listOut)
	}
	if _, err := executeCmd("update", "legacy-high", "-p", "7"); err == nil {
		t.Fatalf("expected update of legacy row to out-of-range priority to fail")
	}
}
