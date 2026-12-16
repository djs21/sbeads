package main

import (
	"strings"
	"testing"
)

func TestCommentCommands(t *testing.T) {
	setupTestDB(t)

	createOut, err := executeCmd("create", "Commented task")
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}
	id := parseCreatedID(t, createOut)

	if out, err := executeCmd("comment", "add", id, "blocked on", "schema", "--author", "alice"); err != nil || !strings.Contains(out, "Added comment") {
		t.Fatalf("comment add failed: %v (%s)", err, out)
	}
	if _, err := executeCmd("comment", "add", id, "second note"); err != nil {
		t.Fatalf("second comment failed: %v", err)
	}
	if _, err := executeCmd("comment", "add", "missing-id", "nope"); err == nil {
		t.Fatalf("expected comment on missing issue to fail")
	}

	commentsOut, err := executeCmd("comments", id)
	if err != nil {
		t.Fatalf("comments failed: %v", err)
	}
	if !strings.Contains(commentsOut, "blocked on schema") || !strings.Contains(commentsOut, "@alice") {
		t.Errorf("unexpected comments output: %s", commentsOut)
	}

	showOut, err := executeCmd("show", id)
	if err != nil {
		t.Fatalf("show failed: %v", err)
	}
	if !strings.Contains(showOut, "Comments: 2") {
		t.Errorf("expected comment count 2, got: %s", showOut)
	}
}
