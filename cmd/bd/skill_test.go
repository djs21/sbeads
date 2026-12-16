package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"sbeads/skills"
)

func parseSkillStatus(t *testing.T, output string) map[string]interface{} {
	t.Helper()
	var parsed map[string]interface{}
	if err := json.Unmarshal([]byte(output), &parsed); err != nil {
		t.Fatalf("expected valid JSON, got %v: %s", err, output)
	}
	return parsed
}

func TestSkillCommandAndLazySync(t *testing.T) {
	setupTestDB(t)
	skillsRoot := filepath.Join(t.TempDir(), "skills")
	t.Setenv("SBEADS_SKILLS_DIR", skillsRoot)
	target := filepath.Join(skillsRoot, "sbeads", "SKILL.md")

	// Regular commands must not touch the skills folder.
	if _, err := executeCmd("ready"); err != nil {
		t.Fatalf("ready failed: %v", err)
	}
	if _, err := os.Stat(target); !os.IsNotExist(err) {
		t.Fatalf("regular command should not create skill file")
	}

	// Status reports missing and writes the marker.
	statusOut, err := executeCmd("skill", "status", "--json")
	if err != nil {
		t.Fatalf("skill status failed: %v", err)
	}
	parsed := parseSkillStatus(t, statusOut)
	if parsed["installed_state"] != "missing" {
		t.Errorf("expected missing, got %v", parsed["installed_state"])
	}

	// Install creates the file.
	installOut, err := executeCmd("skill", "install")
	if err != nil {
		t.Fatalf("skill install failed: %v", err)
	}
	if !strings.Contains(installOut, "Installed skill") {
		t.Errorf("unexpected install output: %s", installOut)
	}
	data, err := os.ReadFile(target)
	if err != nil || string(data) != string(skills.SkillContent()) {
		t.Fatalf("skill not installed correctly: %v", err)
	}

	// Install again is a no-op.
	againOut, err := executeCmd("skill", "install")
	if err != nil {
		t.Fatalf("second install failed: %v", err)
	}
	if !strings.Contains(againOut, "already up to date") {
		t.Errorf("expected up to date output, got: %s", againOut)
	}

	// Modified file is preserved + notice emitted, then --force overwrites.
	custom := []byte("my custom skill")
	if err := os.WriteFile(target, custom, 0644); err != nil {
		t.Fatalf("write custom skill: %v", err)
	}
	preserveOut, err := executeCmd("skill", "install")
	if err != nil {
		t.Fatalf("install on modified failed: %v", err)
	}
	if !strings.Contains(preserveOut, "--force") {
		t.Errorf("expected --force notice, got: %s", preserveOut)
	}
	after, _ := os.ReadFile(target)
	if string(after) != string(custom) {
		t.Fatalf("modified skill overwritten without --force")
	}

	statusOut, _ = executeCmd("skill", "status", "--json")
	parsed = parseSkillStatus(t, statusOut)
	if parsed["installed_state"] != "modified" {
		t.Errorf("expected modified state, got %v", parsed["installed_state"])
	}

	if _, err := executeCmd("skill", "install", "--force"); err != nil {
		t.Fatalf("forced install failed: %v", err)
	}
	after, _ = os.ReadFile(target)
	if string(after) != string(skills.SkillContent()) {
		t.Fatalf("forced install did not overwrite")
	}
}

func TestInitSkillSkipMarker(t *testing.T) {
	setupTestDB(t)
	skillsRoot := filepath.Join(t.TempDir(), "skills")
	t.Setenv("SBEADS_SKILLS_DIR", skillsRoot)

	if _, err := executeCmd("init"); err != nil {
		t.Fatalf("init failed: %v", err)
	}
	target := filepath.Join(skillsRoot, "sbeads", "SKILL.md")
	if _, err := os.Stat(target); err != nil {
		t.Fatalf("init did not create skill: %v", err)
	}

	// Make the skills root unreadable so any filesystem probe would fail;
	// init must skip it because the marker matches the embedded hash.
	if err := os.RemoveAll(skillsRoot); err != nil {
		t.Fatalf("remove skills root: %v", err)
	}
	if err := os.WriteFile(skillsRoot, []byte("blocking-file"), 0644); err != nil {
		t.Fatalf("create blocking file: %v", err)
	}
	out, err := executeCmd("init", "--json")
	if err != nil {
		t.Fatalf("init with matching marker should skip skill check, got: %v", err)
	}
	var parsed map[string]interface{}
	if err := json.Unmarshal([]byte(out), &parsed); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	skillObj, _ := parsed["skill"].(map[string]interface{})
	if skillObj["action"] != "skipped" {
		t.Errorf("expected skill action skipped, got %v", skillObj["action"])
	}
}
