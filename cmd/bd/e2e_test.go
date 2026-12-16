package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEndToEndClassicBeadsWorkflow(t *testing.T) {
	dbPath := setupTestDB(t)
	withIsolatedSkills(t)
	dbDir := filepath.Dir(dbPath)
	if err := os.Mkdir(filepath.Join(dbDir, ".git"), 0755); err != nil {
		t.Fatalf("create fake git root: %v", err)
	}

	// 1. init is idempotent and reports schema/skill state
	initOut, err := executeCmd("init", "--prefix", "demo", "--json")
	if err != nil {
		t.Fatalf("init failed: %v (%s)", err, initOut)
	}
	var initRes initResult
	if err := json.Unmarshal([]byte(initOut), &initRes); err != nil {
		t.Fatalf("invalid init JSON: %v\n%s", err, initOut)
	}
	if initRes.Prefix != "demo" || initRes.SchemaVer != 2 || initRes.Skill.Action != "created" {
		t.Errorf("unexpected init result: %+v", initRes)
	}
	if _, err := os.Stat(filepath.Join(dbDir, "AGENTS.md")); err != nil {
		t.Errorf("init should create AGENTS.md: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dbDir, ".gitignore")); err != nil {
		t.Errorf("init should create .gitignore: %v", err)
	}
	secondOut, err := executeCmd("init", "--json")
	if err != nil {
		t.Fatalf("second init failed: %v (%s)", err, secondOut)
	}
	var secondRes initResult
	if err := json.Unmarshal([]byte(secondOut), &secondRes); err != nil {
		t.Fatalf("invalid second init JSON: %v\n%s", err, secondOut)
	}
	if secondRes.Skill.Action != "unchanged" && secondRes.Skill.Action != "skipped" {
		t.Errorf("second init should be a no-op for skill: %+v", secondRes.Skill)
	}

	// 2. Create labeled parent/child tasks; persisted prefix applies
	parentOut, err := executeCmd("create", "Parent milestone", "-y", "epic", "-p", "1", "--label", "phase-1", "--json")
	if err != nil {
		t.Fatalf("create parent failed: %v", err)
	}
	var parent issueJSON
	if err := json.Unmarshal([]byte(parentOut), &parent); err != nil {
		t.Fatalf("invalid create JSON: %v", err)
	}
	if !strings.HasPrefix(parent.ID, "demo-") || parent.Priority != 1 || len(parent.Labels) != 1 {
		t.Errorf("unexpected parent: %+v", parent)
	}
	childOut, err := executeCmd("create", "Child task", "-p", "2", "--label", "phase-1", "--json")
	if err != nil {
		t.Fatalf("create child failed: %v", err)
	}
	var child issueJSON
	if err := json.Unmarshal([]byte(childOut), &child); err != nil {
		t.Fatalf("invalid child JSON: %v", err)
	}
	if _, err := executeCmd("dep", "add", child.ID, parent.ID); err != nil {
		t.Fatalf("dep add failed: %v", err)
	}

	// 3. Ready queue respects dependencies and label filters
	readyOut, err := executeCmd("ready", "--label", "phase-1")
	if err != nil {
		t.Fatalf("ready failed: %v", err)
	}
	if !strings.Contains(readyOut, parent.ID) || strings.Contains(readyOut, child.ID) {
		t.Errorf("expected only parent ready, got:\n%s", readyOut)
	}

	// 4. Claim, comment, close parent; child becomes ready
	if _, err := executeCmd("claim", parent.ID, "--agent", "coder"); err != nil {
		t.Fatalf("claim failed: %v", err)
	}
	if _, err := executeCmd("comment", "add", parent.ID, "milestone started", "--author", "coder"); err != nil {
		t.Fatalf("comment failed: %v", err)
	}
	if _, err := executeCmd("close", parent.ID); err != nil {
		t.Fatalf("close failed: %v", err)
	}
	readyOut, err = executeCmd("ready")
	if err != nil {
		t.Fatalf("ready after close failed: %v", err)
	}
	if !strings.Contains(readyOut, child.ID) {
		t.Errorf("expected child ready after parent closed:\n%s", readyOut)
	}

	// 5. Show includes labels and comment count
	showOut, err := executeCmd("show", child.ID)
	if err != nil {
		t.Fatalf("show failed: %v", err)
	}
	if !strings.Contains(showOut, "Priority: 2") || !strings.Contains(showOut, "Labels: phase-1") {
		t.Errorf("unexpected show output:\n%s", showOut)
	}

	// 6. Memories feed into prime briefing
	if _, err := executeCmd("remember", "finish child task next", "--key", "next-step"); err != nil {
		t.Fatalf("remember failed: %v", err)
	}
	primeOut, err := executeCmd("prime")
	if err != nil {
		t.Fatalf("prime failed: %v", err)
	}
	if !strings.Contains(primeOut, "next-step = finish child task next") || !strings.Contains(primeOut, child.Title) {
		t.Errorf("prime missing expected content:\n%s", primeOut)
	}

	// 7. Export + doctor healthy
	exportPath := filepath.Join(dbDir, "issues.jsonl")
	if _, err := executeCmd("export", "-o", exportPath); err != nil {
		t.Fatalf("export failed: %v", err)
	}
	docOut, err := executeCmd("doctor")
	if err != nil {
		t.Fatalf("doctor should pass on healthy workspace: %v\n%s", err, docOut)
	}
	if !strings.Contains(docOut, "no failures") {
		t.Errorf("unexpected doctor output:\n%s", docOut)
	}

	// 8. Import into a fresh workspace preserves issues, deps, and memories
	freshDir := t.TempDir()
	freshDB := filepath.Join(freshDir, "fresh.db")
	t.Setenv("SBEADS_DB", freshDB)
	if _, err := executeCmd("import", "-i", exportPath); err != nil {
		t.Fatalf("import failed: %v", err)
	}
	if _, err := executeCmd("show", child.ID); err != nil {
		t.Fatalf("imported child not found: %v", err)
	}
	recallOut, err := executeCmd("recall", "next-step")
	if err != nil || strings.TrimSpace(recallOut) != "finish child task next" {
		t.Errorf("imported memory mismatch: %q (%v)", recallOut, err)
	}
	depOut, err := executeCmd("dep", "list", child.ID)
	if err != nil || !strings.Contains(depOut, parent.ID) {
		t.Errorf("imported dependency missing: %s (%v)", depOut, err)
	}
}

func TestEndToEndPriorityOrderingAndValidation(t *testing.T) {
	setupTestDB(t)
	withIsolatedSkills(t)

	for i, p := range []string{"4", "1", "3", "0", "2"} {
		if _, err := executeCmd("create", "Task "+p, "-p", p); err != nil {
			t.Fatalf("create P%s failed: %v", p, err)
		}
		_ = i
	}
	if _, err := executeCmd("create", "Bad P5", "-p", "5"); err == nil || !strings.Contains(err.Error(), "between 0 and 4") {
		t.Fatalf("expected P5 rejection, got %v", err)
	}
	out, err := executeCmd("ready")
	if err != nil {
		t.Fatalf("ready failed: %v", err)
	}
	order := []string{"(P0/", "(P1/", "(P2/", "(P3/", "(P4/"}
	last := -1
	for _, marker := range order {
		idx := strings.Index(out, marker)
		if idx <= last {
			t.Fatalf("priority ordering wrong for %s:\n%s", marker, out)
		}
		last = idx
	}
}
