package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestPrimeCommand(t *testing.T) {
	setupTestDB(t)

	if _, err := executeCmd("create", "Urgent ready", "-p", "0"); err != nil {
		t.Fatalf("create ready failed: %v", err)
	}
	if _, err := executeCmd("create", "Low ready", "-p", "3"); err != nil {
		t.Fatalf("create low failed: %v", err)
	}
	if _, err := executeCmd("remember", "workflow", "claim before work"); err != nil {
		t.Fatalf("remember failed: %v", err)
	}

	out, err := executeCmd("prime")
	if err != nil {
		t.Fatalf("prime failed: %v", err)
	}
	for _, want := range []string{"Ready: 2", "Top ready:", "Memories:", "workflow = claim before work", "Workflow:", "sbeads ready"} {
		if !strings.Contains(out, want) {
			t.Errorf("prime output missing %q:\n%s", want, out)
		}
	}
	if strings.Index(out, "Urgent ready") > strings.Index(out, "Low ready") {
		t.Errorf("expected P0 before P3 in prime output:\n%s", out)
	}

	jsonOut, err := executeCmd("prime", "--json")
	if err != nil {
		t.Fatalf("prime --json failed: %v", err)
	}
	var parsed struct {
		Counts   map[string]int `json:"counts"`
		Ready    []interface{}  `json:"ready"`
		Memories []struct {
			Key   string `json:"key"`
			Value string `json:"value"`
		} `json:"memories"`
		Hints []string `json:"hints"`
	}
	if err := json.Unmarshal([]byte(jsonOut), &parsed); err != nil {
		t.Fatalf("invalid prime JSON: %v\n%s", err, jsonOut)
	}
	if parsed.Counts["ready"] != 2 {
		t.Errorf("expected ready count 2, got %d", parsed.Counts["ready"])
	}
	if len(parsed.Ready) != 2 || len(parsed.Memories) != 1 || len(parsed.Hints) == 0 {
		t.Errorf("unexpected prime JSON content: %+v", parsed)
	}
}
