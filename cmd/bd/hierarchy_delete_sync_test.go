package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHierarchyDeleteCLI(t *testing.T) {
	setupTestDB(t)
	rootOut, _ := executeCmd("create", "-t", "Root")
	rootID := parseCreatedID(t, rootOut)
	childOut, _ := executeCmd("create", "-t", "Child", "--parent", rootID)
	childID := parseCreatedID(t, childOut)
	gcOut, _ := executeCmd("create", "-t", "Grandchild", "--parent", childID)
	gcID := parseCreatedID(t, gcOut)

	t.Run("delete parent without force refused", func(t *testing.T) {
		out, err := executeCmd("delete", rootID)
		if err == nil {
			t.Fatalf("expected refusal, got: %s", out)
		}
		if !strings.Contains(err.Error(), "hierarchical") {
			t.Errorf("error should mention hierarchical children: %v", err)
		}
		for _, id := range []string{rootID, childID, gcID} {
			if _, err := executeCmd("show", id); err != nil {
				t.Errorf("issue %s should still exist: %v", id, err)
			}
		}
	})

	t.Run("delete leaf unaffected", func(t *testing.T) {
		leafOut, _ := executeCmd("create", "-t", "Leaf", "--parent", rootID)
		leafID := parseCreatedID(t, leafOut)
		if _, err := executeCmd("delete", leafID); err != nil {
			t.Fatalf("delete leaf: %v", err)
		}
	})

	t.Run("force cascades descendants", func(t *testing.T) {
		if _, err := executeCmd("label", "add", childID, "keep"); err != nil {
			t.Fatal(err)
		}
		if _, err := executeCmd("comment", "add", childID, "note"); err != nil {
			t.Fatal(err)
		}
		if _, err := executeCmd("delete", rootID, "--force"); err != nil {
			t.Fatalf("force delete: %v", err)
		}
		for _, id := range []string{rootID, childID, gcID} {
			if _, err := executeCmd("show", id); err == nil {
				t.Errorf("issue %s should be gone", id)
			}
		}
	})
}

func TestHierarchyExportImportRoundTrip(t *testing.T) {
	setupTestDB(t)
	rootOut, _ := executeCmd("create", "-t", "Root")
	rootID := parseCreatedID(t, rootOut)
	childOut, _ := executeCmd("create", "-t", "Child", "--parent", rootID)
	childID := parseCreatedID(t, childOut)
	if _, err := executeCmd("create", "-t", "Grandchild", "--parent", childID); err != nil {
		t.Fatal(err)
	}
	exportPath := filepath.Join(t.TempDir(), "issues.jsonl")
	if _, err := executeCmd("export", "-o", exportPath); err != nil {
		t.Fatalf("export: %v", err)
	}

	t.Run("round trip preserves hierarchy", func(t *testing.T) {
		newDB := filepath.Join(t.TempDir(), "imported.db")
		t.Setenv("SBEADS_DB", newDB)
		if _, err := executeCmd("import", "-i", exportPath); err != nil {
			t.Fatalf("import: %v", err)
		}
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
				if len(children) != 1 || children[0].(map[string]any)["id"] != childID {
					t.Errorf("unexpected children: %v", r["children"])
				}
				found = true
			}
		}
		if !found {
			t.Errorf("root missing in imported tree: %s", out)
		}
	})

	t.Run("partial import without parent allowed and doctor reports orphan", func(t *testing.T) {
		newDB := filepath.Join(t.TempDir(), "partial.db")
		t.Setenv("SBEADS_DB", newDB)
		partial := filepath.Join(t.TempDir(), "partial.jsonl")
		line := `{"record_type":"issue","id":"sbeads-ghost.1","title":"Orphan","issue_type":"task","priority":2,"is_blocked":0,"is_closed":0,"is_claimed":0,"agent":"","assignee":""}` + "\n"
		if err := os.WriteFile(partial, []byte(line), 0644); err != nil {
			t.Fatal(err)
		}
		if _, err := executeCmd("import", "-i", partial); err != nil {
			t.Fatalf("partial import: %v", err)
		}
		docOut, err := executeCmd("doctor")
		if err == nil {
			t.Fatalf("expected doctor orphan failure:\n%s", docOut)
		}
		if !strings.Contains(docOut, "[FAIL] hierarchy") || !strings.Contains(docOut, "sbeads-ghost.1") {
			t.Errorf("expected orphan report:\n%s", docOut)
		}
	})
}
