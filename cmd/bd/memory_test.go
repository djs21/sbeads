package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMemoryCommands(t *testing.T) {
	setupTestDB(t)

	if out, err := executeCmd("remember", "stack", "Go", "+", "SQLite"); err != nil || !strings.Contains(out, "Remembered: stack") {
		t.Fatalf("remember failed: %v (%s)", err, out)
	}
	out, err := executeCmd("recall", "stack")
	if err != nil {
		t.Fatalf("recall failed: %v", err)
	}
	if strings.TrimSpace(out) != "Go + SQLite" {
		t.Errorf("expected value only, got %q", out)
	}

	// --key supports single-word content as value.
	if _, err := executeCmd("remember", "singlefact", "--key", "fact"); err != nil {
		t.Fatalf("remember --key failed: %v", err)
	}
	out, err = executeCmd("recall", "fact")
	if err != nil {
		t.Fatalf("recall fact failed: %v", err)
	}
	if strings.TrimSpace(out) != "singlefact" {
		t.Errorf("expected singlefact, got %q", out)
	}

	listOut, err := executeCmd("recall")
	if err != nil {
		t.Fatalf("recall list failed: %v", err)
	}
	if !strings.Contains(listOut, "stack = Go + SQLite") || !strings.Contains(listOut, "fact = singlefact") {
		t.Errorf("unexpected list output: %s", listOut)
	}

	if _, err := executeCmd("recall", "missing"); err == nil {
		t.Fatalf("expected missing key error")
	}
	if _, err := executeCmd("forget", "stack"); err != nil {
		t.Fatalf("forget failed: %v", err)
	}
	if _, err := executeCmd("recall", "stack"); err == nil {
		t.Fatalf("expected recall after forget to fail")
	}
	if _, err := executeCmd("forget", "stack"); err == nil {
		t.Fatalf("expected forget missing key to fail")
	}
}

func TestMemoryJSONLRoundTrip(t *testing.T) {
	dbPath := setupTestDB(t)
	if _, err := executeCmd("remember", "workflow", "use sbeads ready"); err != nil {
		t.Fatalf("remember failed: %v", err)
	}
	exportPath := filepath.Join(filepath.Dir(dbPath), "issues.jsonl")
	if _, err := executeCmd("export", "-o", exportPath); err != nil {
		t.Fatalf("export failed: %v", err)
	}
	data, err := os.ReadFile(exportPath)
	if err != nil {
		t.Fatalf("read export: %v", err)
	}
	if !strings.Contains(string(data), `"record_type":"memory"`) {
		t.Fatalf("export missing memory record: %s", string(data))
	}

	// Import into a fresh database.
	newDB := filepath.Join(t.TempDir(), "fresh.db")
	t.Setenv("SBEADS_DB", newDB)
	if _, err := executeCmd("import", "-i", exportPath); err != nil {
		t.Fatalf("import failed: %v", err)
	}
	out, err := executeCmd("recall", "workflow")
	if err != nil {
		t.Fatalf("recall imported memory failed: %v", err)
	}
	if strings.TrimSpace(out) != "use sbeads ready" {
		t.Errorf("unexpected imported value: %q", out)
	}
}
