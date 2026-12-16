package main

import (
	"strings"
	"testing"
)

func TestLabelCommandsAndFilters(t *testing.T) {
	setupTestDB(t)

	out1, err := executeCmd("create", "Bug task", "--label", "bug", "--label", "ui")
	if err != nil {
		t.Fatalf("create with labels failed: %v", err)
	}
	id1 := parseCreatedID(t, out1)
	out2, err := executeCmd("create", "Plain task")
	if err != nil {
		t.Fatalf("create plain failed: %v", err)
	}
	id2 := parseCreatedID(t, out2)

	labelsOut, err := executeCmd("label", "list", id1)
	if err != nil {
		t.Fatalf("label list failed: %v", err)
	}
	if !strings.Contains(labelsOut, "bug") || !strings.Contains(labelsOut, "ui") {
		t.Errorf("expected labels in output: %s", labelsOut)
	}

	if _, err := executeCmd("label", "add", id1, "bug"); err == nil {
		t.Fatalf("expected duplicate label error")
	}
	if _, err := executeCmd("label", "add", id1, "backend"); err != nil {
		t.Fatalf("label add failed: %v", err)
	}
	if _, err := executeCmd("label", "rm", id1, "backend"); err != nil {
		t.Fatalf("label rm failed: %v", err)
	}
	if _, err := executeCmd("label", "rm", id1, "backend"); err == nil {
		t.Fatalf("expected missing label error")
	}

	listOut, err := executeCmd("list", "--label", "bug")
	if err != nil {
		t.Fatalf("list --label failed: %v", err)
	}
	if !strings.Contains(listOut, id1) || strings.Contains(listOut, id2) {
		t.Errorf("expected only labeled issue %s, got: %s", id1, listOut)
	}

	readyOut, err := executeCmd("ready", "--label", "bug")
	if err != nil {
		t.Fatalf("ready --label failed: %v", err)
	}
	if !strings.Contains(readyOut, id1) || strings.Contains(readyOut, id2) {
		t.Errorf("expected ready filter by label, got: %s", readyOut)
	}

	showOut, err := executeCmd("show", id1)
	if err != nil {
		t.Fatalf("show failed: %v", err)
	}
	if !strings.Contains(showOut, "Labels: bug, ui") {
		t.Errorf("expected labels in show output: %s", showOut)
	}

	// update --label attaches more labels
	if _, err := executeCmd("update", id2, "--label", "bug"); err != nil {
		t.Fatalf("update --label failed: %v", err)
	}
	listOut, _ = executeCmd("list", "--label", "bug")
	if !strings.Contains(listOut, id2) {
		t.Errorf("expected id2 after update --label, got: %s", listOut)
	}
}
