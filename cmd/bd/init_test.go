package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInitCommand(t *testing.T) {
	dbPath := setupTestDB(t)
	skillsRoot := filepath.Join(t.TempDir(), "skills")
	t.Setenv("SBEADS_SKILLS_DIR", skillsRoot)

	out, err := executeCmd("init", "--prefix", "proj")
	if err != nil {
		t.Fatalf("init failed: %v", err)
	}
	if !strings.Contains(out, "Initialized sbeads workspace") || !strings.Contains(out, "proj") {
		t.Errorf("unexpected init output: %s", out)
	}
	authPath := filepath.Join(filepath.Dir(dbPath), "auth.key")
	info, err := os.Stat(authPath)
	if err != nil {
		t.Fatalf("auth.key missing: %v", err)
	}
	if info.Mode().Perm() != 0600 {
		t.Errorf("expected auth.key mode 0600, got %04o", info.Mode().Perm())
	}
	skillPath := filepath.Join(skillsRoot, "sbeads", "SKILL.md")
	if data, err := os.ReadFile(skillPath); err != nil || len(data) == 0 {
		t.Fatalf("init did not sync skill: %v", err)
	}

	// Idempotent second run
	if _, err := executeCmd("init"); err != nil {
		t.Fatalf("second init failed: %v", err)
	}

	// Prefix persisted for subsequent creates
	createOut, err := executeCmd("create", "Persisted Prefix Task")
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}
	if !strings.Contains(createOut, "Created issue: proj-") {
		t.Errorf("expected persisted prefix, got: %s", createOut)
	}

	// Quiet init produces no stdout
	quietOut, err := executeCmd("init", "--quiet")
	if err != nil {
		t.Fatalf("quiet init failed: %v", err)
	}
	if strings.TrimSpace(quietOut) != "" {
		t.Errorf("expected quiet init to print nothing, got: %q", quietOut)
	}

	// JSON init
	jsonOut, err := executeCmd("init", "--json")
	if err != nil {
		t.Fatalf("json init failed: %v", err)
	}
	var parsed map[string]interface{}
	if err := json.Unmarshal([]byte(jsonOut), &parsed); err != nil {
		t.Fatalf("expected valid JSON, got error %v: %s", err, jsonOut)
	}
	if parsed["prefix"] != "proj" {
		t.Errorf("expected prefix proj in JSON, got %v", parsed["prefix"])
	}
}
