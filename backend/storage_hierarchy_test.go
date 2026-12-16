package backend

import (
	"strings"
	"testing"

	"sbeads/internal/types"
)

func setupHierarchyStorage(t *testing.T) *StorageImpl {
	t.Helper()
	st, err := NewStorage(t.TempDir() + "/h.db")
	if err != nil {
		t.Fatalf("NewStorage: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

func TestCreateChildIssueAndAudit(t *testing.T) {
	st := setupHierarchyStorage(t)
	root := &types.Issue{ID: "proj-root", Title: "Root", IssueType: "task", Priority: 2}
	if err := st.CreateIssue(root); err != nil {
		t.Fatalf("create root: %v", err)
	}
	c1 := &types.Issue{Title: "C1", IssueType: "task", Priority: 2}
	if err := st.CreateChildIssue(root.ID, c1); err != nil {
		t.Fatalf("create child1: %v", err)
	}
	if c1.ID != "proj-root.1" {
		t.Errorf("child1 = %q", c1.ID)
	}
	c2 := &types.Issue{Title: "C2", IssueType: "task", Priority: 2}
	if err := st.CreateChildIssue(root.ID, c2); err != nil {
		t.Fatalf("create child2: %v", err)
	}
	if c2.ID != "proj-root.2" {
		t.Errorf("child2 = %q", c2.ID)
	}
	children, err := st.DirectChildIDs(root.ID)
	if err != nil {
		t.Fatalf("DirectChildIDs: %v", err)
	}
	if len(children) != 2 || children[0] != "proj-root.1" || children[1] != "proj-root.2" {
		t.Errorf("children = %v", children)
	}
	audit, err := st.HierarchyIssues()
	if err != nil {
		t.Fatalf("HierarchyIssues: %v", err)
	}
	if len(audit.Malformed) != 0 || len(audit.Orphans) != 0 {
		t.Errorf("unexpected audit: %+v", audit)
	}

	if err := st.CreateIssue(&types.Issue{ID: "proj-root.01", Title: "Bad", IssueType: "task", Priority: 2}); err != nil {
		t.Fatalf("insert malformed: %v", err)
	}
	if err := st.CreateIssue(&types.Issue{ID: "proj-ghost.1", Title: "Orphan", IssueType: "task", Priority: 2}); err != nil {
		t.Fatalf("insert orphan: %v", err)
	}
	audit, err = st.HierarchyIssues()
	if err != nil {
		t.Fatalf("HierarchyIssues: %v", err)
	}
	if len(audit.Malformed) != 1 || audit.Malformed[0] != "proj-root.01" {
		t.Errorf("malformed = %v", audit.Malformed)
	}
	if len(audit.Orphans) != 1 || audit.Orphans[0] != "proj-ghost.1" {
		t.Errorf("orphans = %v", audit.Orphans)
	}
}

func TestDeleteHierarchyGuardAndCascade(t *testing.T) {
	st := setupHierarchyStorage(t)
	root := &types.Issue{ID: "proj-root", Title: "Root", IssueType: "task", Priority: 2}
	if err := st.CreateIssue(root); err != nil {
		t.Fatal(err)
	}
	child := &types.Issue{Title: "Child", IssueType: "task", Priority: 2}
	if err := st.CreateChildIssue(root.ID, child); err != nil {
		t.Fatal(err)
	}
	if err := st.AddLabel(child.ID, "x"); err != nil {
		t.Fatal(err)
	}
	_, err := st.AddComment(child.ID, "a", "body")
	if err != nil {
		t.Fatal(err)
	}
	err = st.DeleteIssue(root.ID, false)
	if err == nil || !strings.Contains(err.Error(), "hierarchical") {
		t.Fatalf("expected hierarchy guard error, got %v", err)
	}
	if _, err := st.GetIssue(root.ID); err != nil {
		t.Fatalf("root should remain: %v", err)
	}
	if err := st.DeleteIssue(root.ID, true); err != nil {
		t.Fatalf("cascade delete: %v", err)
	}
	if _, err := st.GetIssue(root.ID); err == nil {
		t.Error("root should be gone")
	}
	if _, err := st.GetIssue(child.ID); err == nil {
		t.Error("child should be gone")
	}
	if ids, _ := st.GetIssueIDsByLabel("x"); len(ids) != 0 {
		t.Errorf("labels not cleaned: %v", ids)
	}
	if n, _ := st.CountComments(child.ID); n != 0 {
		t.Errorf("comments not cleaned: %d", n)
	}
}
