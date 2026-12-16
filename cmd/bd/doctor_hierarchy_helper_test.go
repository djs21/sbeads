package main

import (
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"sbeads/backend"
	"sbeads/internal/types"
)

func insertSignedIssue(t *testing.T, dbPath, id, title string) {
	t.Helper()
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()
	key, err := backend.EnsureAuthKey(filepath.Dir(dbPath))
	if err != nil {
		t.Fatalf("auth key: %v", err)
	}
	now := time.Now().Format(time.RFC3339)
	iss := &types.Issue{ID: id, Title: title, IssueType: "task", Priority: 2, CreatedAt: time.Now(), UpdatedAt: time.Now()}
	hash := backend.ComputeIssueHMAC(key, iss)
	if _, err := db.Exec("INSERT INTO issues (id, title, issue_type, priority, description, is_blocked, is_closed, is_claimed, agent, assignee, created_at, updated_at, mutation_hash) VALUES (?,?,'task',2,'',0,0,0,'','',?,?,?)", id, title, now, now, hash); err != nil {
		t.Fatalf("insert %s: %v", id, err)
	}
}
