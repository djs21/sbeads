package domain

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"sbeads/backend"
	"sbeads/internal/types"
)

func TestAdaptiveIDLengthOnCreate(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "adaptive.db")
	storage, err := backend.NewStorage(dbPath)
	if err != nil {
		t.Fatalf("NewStorage failed: %v", err)
	}
	defer storage.Close()

	svc := NewServiceDomain(storage)
	first, err := svc.CreateWithPrefix("proj", "First", "task", 2, "", 0)
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}
	hashFirst := strings.TrimPrefix(first.ID, "proj-")
	if len(hashFirst) != 3 {
		t.Fatalf("expected 3-char hash in small DB, got %q", first.ID)
	}

	// Seed enough issues to cross the 499 threshold.
	for i := 0; i < 500; i++ {
		iss := &types.Issue{
			ID:        fmt.Sprintf("seed-%03d", i),
			Title:     "seed",
			IssueType: "task",
			Priority:  2,
		}
		if err := storage.CreateIssue(iss); err != nil {
			t.Fatalf("seed create %d failed: %v", i, err)
		}
	}
	grown, err := svc.CreateWithPrefix("proj", "Grown", "task", 2, "", 0)
	if err != nil {
		t.Fatalf("create after growth failed: %v", err)
	}
	hashGrown := strings.TrimPrefix(grown.ID, "proj-")
	if len(hashGrown) != 4 {
		t.Fatalf("expected 4-char hash at 501 issues, got %q", grown.ID)
	}

	// Legacy short IDs still resolve.
	legacy, err := storage.GetIssue(first.ID)
	if err != nil || legacy.Title != "First" {
		t.Fatalf("legacy short ID lookup failed: %v", err)
	}
}
