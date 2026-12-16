package main

import (
	"encoding/json"
	"path/filepath"
	"testing"
)

func TestJSONOutputConsistency(t *testing.T) {
	dbPath := setupTestDB(t)
	withIsolatedSkills(t)

	jsonCmds := [][]string{
		{"init", "--json"},
		{"create", "JSON Task", "--json"},
		{"list", "--json"},
		{"ready", "--json"},
		{"prime", "--json"},
		{"remember", "k", "v", "--json"},
		{"recall", "--json"},
		{"recall", "k", "--json"},
		{"forget", "k", "--json"},
		{"label", "list", "--json"},
		{"doctor", "--json"},
		{"skill", "status", "--json"},
		{"version"},
	}
	for _, args := range jsonCmds {
		if len(args) == 0 || args[len(args)-1] != "--json" {
			continue
		}
		out, err := executeCmd(args...)
		if err != nil {
			t.Fatalf("%v failed: %v (%s)", args, err, out)
		}
		var anyVal interface{}
		if err := json.Unmarshal([]byte(out), &anyVal); err != nil {
			t.Errorf("%v produced invalid JSON: %v\n%s", args, err, out)
		}
	}

	// Stateful command sequence with JSON verification.
	createOut, err := executeCmd("create", "JSON State", "--json")
	if err != nil {
		t.Fatalf("create --json failed: %v", err)
	}
	var created issueJSON
	if err := json.Unmarshal([]byte(createOut), &created); err != nil || created.ID == "" {
		t.Fatalf("create JSON invalid: %v (%s)", err, createOut)
	}
	id := created.ID

	seq := [][]string{
		{"update", id, "--title", "Renamed", "--json"},
		{"label", "add", id, "json", "--json"},
		{"label", "list", id, "--json"},
		{"comment", "add", id, "hello", "--json"},
		{"comments", id, "--json"},
		{"show", id, "--json"},
		{"claim", id, "--json"},
		{"unclaim", id, "--json"},
		{"block", id, "--json"},
		{"unblock", id, "--json"},
		{"assign", id, "--assignee", "alice", "--json"},
		{"close", id, "--json"},
		{"reopen", id, "--json"},
		{"dep", "add", id, id, "--json"},
		{"dep", "list", id, "--json"},
		{"label", "rm", id, "json", "--json"},
		{"export", "-o", filepath.Join(filepath.Dir(dbPath), "out.jsonl"), "--json"},
		{"import", "-i", filepath.Join(filepath.Dir(dbPath), "out.jsonl"), "--json"},
		{"delete", id, "--force", "--json"},
	}
	for _, args := range seq {
		out, err := executeCmd(args...)
		if args[0] == "dep" && args[1] == "add" {
			// self dependency is rejected before output; verify error only
			if err == nil {
				t.Errorf("expected self dependency error")
			}
			continue
		}
		if err != nil {
			t.Fatalf("%v failed: %v (%s)", args, err, out)
		}
		var anyVal interface{}
		if err := json.Unmarshal([]byte(out), &anyVal); err != nil {
			t.Errorf("%v produced invalid JSON: %v\n%s", args, err, out)
		}
	}
}
