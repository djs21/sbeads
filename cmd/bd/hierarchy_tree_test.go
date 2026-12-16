package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestHierarchyShowAndTree(t *testing.T) {
	setupTestDB(t)
	rootOut, err := executeCmd("create", "-t", "Root Task", "--type", "task")
	if err != nil {
		t.Fatal(err)
	}
	rootID := parseCreatedID(t, rootOut)
	c1Out, err := executeCmd("create", "-t", "Child One", "--parent", rootID)
	if err != nil {
		t.Fatal(err)
	}
	c1ID := parseCreatedID(t, c1Out)
	_, err = executeCmd("create", "-t", "Child Two", "--parent", rootID)
	if err != nil {
		t.Fatal(err)
	}

	t.Run("show child text prints parent", func(t *testing.T) {
		out, err := executeCmd("show", c1ID)
		if err != nil {
			t.Fatalf("show: %v", err)
		}
		if !strings.Contains(out, "Parent: "+rootID) {
			t.Errorf("expected parent line:\n%s", out)
		}
	})

	t.Run("show parent text prints children", func(t *testing.T) {
		out, err := executeCmd("show", rootID)
		if err != nil {
			t.Fatalf("show: %v", err)
		}
		if !strings.Contains(out, "Children:") || !strings.Contains(out, rootID+".1") || !strings.Contains(out, rootID+".2") {
			t.Errorf("expected children list:\n%s", out)
		}
	})

	t.Run("show json includes parent_id", func(t *testing.T) {
		out, err := executeCmd("show", c1ID, "--json")
		if err != nil {
			t.Fatalf("show json: %v", err)
		}
		var item map[string]any
		if err := json.Unmarshal([]byte(out), &item); err != nil {
			t.Fatalf("json: %v\n%s", err, out)
		}
		if item["parent_id"] != rootID {
			t.Errorf("parent_id = %v, want %s", item["parent_id"], rootID)
		}
	})

	t.Run("list tree nests non-epic parent in text", func(t *testing.T) {
		out, err := executeCmd("list", "--tree")
		if err != nil {
			t.Fatalf("list tree: %v", err)
		}
		lines := strings.Split(out, "\n")
		var childLines int
		for _, line := range lines {
			if strings.Contains(line, c1ID) && (strings.HasPrefix(line, "  ├── ") || strings.HasPrefix(line, "  └── ")) {
				childLines++
			}
		}
		if childLines == 0 {
			t.Errorf("expected indented child under non-epic root:\n%s", out)
		}
	})

	t.Run("list tree json mirrors hierarchy", func(t *testing.T) {
		out, err := executeCmd("list", "--tree", "--json")
		if err != nil {
			t.Fatalf("list tree json: %v", err)
		}
		var roots []map[string]any
		if err := json.Unmarshal([]byte(out), &roots); err != nil {
			t.Fatalf("json: %v\n%s", err, out)
		}
		found := false
		for _, r := range roots {
			if r["id"] == rootID {
				children, _ := r["children"].([]any)
				if len(children) != 2 {
					t.Errorf("expected 2 children, got %v", r["children"])
				}
				found = true
			}
		}
		if !found {
			t.Errorf("root %s not found in json roots: %s", rootID, out)
		}
	})

	t.Run("filtered-out parent promotes child to root", func(t *testing.T) {
		// Close the root and list open issues only: children should appear as roots.
		if _, err := executeCmd("close", rootID); err != nil {
			t.Fatalf("close root: %v", err)
		}
		out, err := executeCmd("list")
		if err != nil {
			t.Fatalf("list: %v", err)
		}
		for _, line := range strings.Split(out, "\n") {
			if strings.Contains(line, c1ID) && (strings.HasPrefix(line, " ") || strings.HasPrefix(line, "├") || strings.HasPrefix(line, "└")) {
				t.Errorf("child should be root: %q", line)
			}
		}
	})

	t.Run("legacy epic dependency tree preserved", func(t *testing.T) {
		// Create fresh epic and non-hierarchical child linked by dep.
		epicOut, _ := executeCmd("create", "-t", "Legacy Epic", "--type", "epic")
		epicID := parseCreatedID(t, epicOut)
		legacyOut, _ := executeCmd("create", "-t", "Legacy Child")
		legacyID := parseCreatedID(t, legacyOut)
		if _, err := executeCmd("dep", "add", legacyID, epicID); err != nil {
			t.Fatal(err)
		}
		out, err := executeCmd("list", "--tree")
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, line := range strings.Split(out, "\n") {
			if strings.Contains(line, legacyID) && (strings.HasPrefix(line, "  ├── ") || strings.HasPrefix(line, "  └── ")) {
				found = true
			}
		}
		if !found {
			t.Errorf("legacy epic child not nested:\n%s", out)
		}
	})

	t.Run("hierarchy wins over legacy epic fallback without duplication", func(t *testing.T) {
		epicOut, _ := executeCmd("create", "-t", "Other Epic", "--type", "epic")
		epicID := parseCreatedID(t, epicOut)
		childOut, _ := executeCmd("create", "-t", "Both Child", "--parent", rootID)
		bothID := parseCreatedID(t, childOut)
		if _, err := executeCmd("dep", "add", bothID, epicID); err != nil {
			t.Fatal(err)
		}
		out, err := executeCmd("list", "--tree")
		if err != nil {
			t.Fatal(err)
		}
		count := 0
		for _, line := range strings.Split(out, "\n") {
			if strings.Contains(line, bothID) {
				count++
			}
		}
		if count != 1 {
			t.Errorf("expected both child once, got %d:\n%s", count, out)
		}
	})
}
