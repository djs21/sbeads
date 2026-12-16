package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestHierarchyCreateCLI(t *testing.T) {
	setupTestDB(t)
	rootOut, err := executeCmd("create", "-t", "Root Epic", "--type", "epic")
	if err != nil {
		t.Fatalf("create root: %v", err)
	}
	rootID := parseCreatedID(t, rootOut)

	childOut, err := executeCmd("create", "-t", "Child One", "--parent", rootID)
	if err != nil {
		t.Fatalf("create child: %v", err)
	}
	if !strings.Contains(childOut, rootID+".1") {
		t.Fatalf("expected child id %s.1 in output: %s", rootID, childOut)
	}
	childID := rootID + ".1"

	t.Run("second child and grandchild allocation", func(t *testing.T) {
		out2, err := executeCmd("create", "-t", "Child Two", "--parent", rootID)
		if err != nil {
			t.Fatalf("create child2: %v", err)
		}
		if !strings.Contains(out2, rootID+".2") {
			t.Errorf("expected .2: %s", out2)
		}
		gcOut, err := executeCmd("create", "-t", "Grandchild", "--parent", childID)
		if err != nil {
			t.Fatalf("create grandchild: %v", err)
		}
		if !strings.Contains(gcOut, childID+".1") {
			t.Errorf("expected .1.1: %s", gcOut)
		}
	})

	t.Run("parent plus prefix rejected", func(t *testing.T) {
		out, err := executeCmd("create", "-t", "Bad", "--parent", rootID, "--prefix", "other")
		if err == nil {
			t.Fatalf("expected error, got: %s", out)
		}
		if !strings.Contains(err.Error(), "cannot combine") {
			t.Errorf("unexpected error: %v", err)
		}
	})

	t.Run("missing parent rejected", func(t *testing.T) {
		if out, err := executeCmd("create", "-t", "Bad", "--parent", "nope-missing"); err == nil {
			t.Fatalf("expected error, got: %s", out)
		}
	})

	t.Run("child is non-blocking and ready", func(t *testing.T) {
		ready, err := executeCmd("ready", "--json")
		if err != nil {
			t.Fatalf("ready: %v", err)
		}
		var items []map[string]any
		if err := json.Unmarshal([]byte(ready), &items); err != nil {
			t.Fatalf("ready json: %v", err)
		}
		found := false
		for _, it := range items {
			if it["id"] == childID {
				found = true
				if it["status"] != "OPEN" {
					t.Errorf("child status = %v, want OPEN", it["status"])
				}
			}
		}
		if !found {
			t.Errorf("expected child %s in ready list: %s", childID, ready)
		}
	})

	t.Run("depth limit rejects fourth level", func(t *testing.T) {
		d1Out, _ := executeCmd("create", "-t", "D1", "--parent", rootID)
		d1 := parseCreatedID(t, d1Out)
		d2Out, _ := executeCmd("create", "-t", "D2", "--parent", d1)
		d2 := parseCreatedID(t, d2Out)
		d3Out, _ := executeCmd("create", "-t", "D3", "--parent", d2)
		d3 := parseCreatedID(t, d3Out)
		if _, err := executeCmd("create", "-t", "D4", "--parent", d3); err == nil {
			t.Fatal("expected depth limit error")
		}
	})

	t.Run("json create includes parent_id", func(t *testing.T) {
		out, err := executeCmd("create", "-t", "Json Child", "--parent", rootID, "--json")
		if err != nil {
			t.Fatalf("create json: %v", err)
		}
		var item map[string]any
		if err := json.Unmarshal([]byte(out), &item); err != nil {
			t.Fatalf("json: %v", err)
		}
		if item["parent_id"] != rootID {
			t.Errorf("parent_id = %v, want %s", item["parent_id"], rootID)
		}
	})
}
