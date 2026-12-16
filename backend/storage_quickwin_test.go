package backend

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"sbeads/internal/types"
)

func newTestStorage(t *testing.T) *StorageImpl {
	t.Helper()
	st, err := NewStorage(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("NewStorage failed: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

func createTestIssue(t *testing.T, st *StorageImpl, id, title string) {
	t.Helper()
	if err := st.CreateIssue(&types.Issue{ID: id, Title: title, IssueType: "task", Priority: 2}); err != nil {
		t.Fatalf("CreateIssue %s failed: %v", id, err)
	}
}

func TestStorageMemories(t *testing.T) {
	st := newTestStorage(t)
	if err := st.SetMemory("stack", "Go + SQLite"); err != nil {
		t.Fatalf("SetMemory failed: %v", err)
	}
	mem, err := st.GetMemory("stack")
	if err != nil || mem == nil || mem.Value != "Go + SQLite" {
		t.Fatalf("GetMemory returned %v, %v", mem, err)
	}
	if err := st.SetMemory("stack", "Go only"); err != nil {
		t.Fatalf("update memory failed: %v", err)
	}
	mem, _ = st.GetMemory("stack")
	if mem.Value != "Go only" || mem.CreatedAt.IsZero() || mem.UpdatedAt.IsZero() {
		t.Fatalf("unexpected updated memory: %+v", mem)
	}
	if err := st.SetMemory("a.first", "one"); err != nil {
		t.Fatalf("set second memory failed: %v", err)
	}
	all, err := st.ListMemories()
	if err != nil || len(all) != 2 || all[0].Key != "a.first" {
		t.Fatalf("ListMemories unexpected: %v, %v", all, err)
	}
	missing, err := st.GetMemory("nope")
	if err != nil || missing != nil {
		t.Fatalf("expected nil for missing memory, got %v, %v", missing, err)
	}
	if err := st.DeleteMemory("stack"); err != nil {
		t.Fatalf("DeleteMemory failed: %v", err)
	}
	if err := st.DeleteMemory("stack"); err == nil {
		t.Fatalf("expected error deleting missing memory")
	}
}

func TestStorageLabelsAndComments(t *testing.T) {
	st := newTestStorage(t)
	createTestIssue(t, st, "t-abc", "Task")

	if err := st.AddLabel("t-abc", "bug"); err != nil {
		t.Fatalf("AddLabel failed: %v", err)
	}
	if err := st.AddLabel("t-abc", "bug"); err == nil {
		t.Fatalf("expected duplicate label error")
	}
	if err := st.AddLabel("t-abc", "ui"); err != nil {
		t.Fatalf("AddLabel ui failed: %v", err)
	}
	labels, err := st.GetLabels("t-abc")
	if err != nil || strings.Join(labels, ",") != "bug,ui" {
		t.Fatalf("unexpected labels: %v, %v", labels, err)
	}
	all, err := st.GetAllLabels()
	if err != nil || all["bug"] != 1 || all["ui"] != 1 {
		t.Fatalf("unexpected all labels: %v, %v", all, err)
	}
	ids, err := st.GetIssueIDsByLabel("bug")
	if err != nil || len(ids) != 1 || ids[0] != "t-abc" {
		t.Fatalf("unexpected label ids: %v, %v", ids, err)
	}
	if err := st.RemoveLabel("t-abc", "ui"); err != nil {
		t.Fatalf("RemoveLabel failed: %v", err)
	}
	if err := st.RemoveLabel("t-abc", "ui"); err == nil {
		t.Fatalf("expected error removing missing label")
	}

	if _, err := st.AddComment("t-abc", "alice", "first comment"); err != nil {
		t.Fatalf("AddComment failed: %v", err)
	}
	if _, err := st.AddComment("t-abc", "bob", "second comment"); err != nil {
		t.Fatalf("AddComment second failed: %v", err)
	}
	comments, err := st.ListComments("t-abc")
	if err != nil || len(comments) != 2 {
		t.Fatalf("unexpected comments: %v, %v", comments, err)
	}
	count, err := st.CountComments("t-abc")
	if err != nil || count != 2 {
		t.Fatalf("unexpected comment count: %d, %v", count, err)
	}
	if _, err := st.AddComment("t-abc", "alice", "   "); err == nil {
		t.Fatalf("expected empty body error")
	}

	// Cascade delete cleans labels and comments.
	if err := st.DeleteIssue("t-abc", true); err != nil {
		t.Fatalf("DeleteIssue failed: %v", err)
	}
	comments, _ = st.ListComments("t-abc")
	if len(comments) != 0 {
		t.Fatalf("expected comments removed on delete, got %d", len(comments))
	}
	labels, _ = st.GetLabels("t-abc")
	if len(labels) != 0 {
		t.Fatalf("expected labels removed on delete, got %d", len(labels))
	}
}

func TestStorageJSONLMemoriesRoundTrip(t *testing.T) {
	src := newTestStorage(t)
	createTestIssue(t, src, "t-one", "One")
	if err := src.SetMemory("fact", "value with spaces"); err != nil {
		t.Fatalf("SetMemory failed: %v", err)
	}
	var buf bytes.Buffer
	if err := src.ExportJSONL(&buf); err != nil {
		t.Fatalf("ExportJSONL failed: %v", err)
	}
	if !strings.Contains(buf.String(), `"record_type":"memory"`) {
		t.Fatalf("export missing memory record: %s", buf.String())
	}

	dst := newTestStorage(t)
	if _, _, err := dst.ImportJSONL(bytes.NewReader(buf.Bytes())); err != nil {
		t.Fatalf("ImportJSONL failed: %v", err)
	}
	mem, err := dst.GetMemory("fact")
	if err != nil || mem == nil || mem.Value != "value with spaces" {
		t.Fatalf("memory not restored: %v, %v", mem, err)
	}

	// Unknown record types are ignored safely.
	unknown := strings.NewReader(`{"record_type":"future","foo":"bar"}` + "\n")
	if _, _, err := dst.ImportJSONL(unknown); err != nil {
		t.Fatalf("unknown record type should be ignored: %v", err)
	}
}

func TestStorageAudit(t *testing.T) {
	st := newTestStorage(t)
	createTestIssue(t, st, "t-signed", "Signed")
	// Create a legacy unsigned row directly.
	if _, err := st.db.Exec("INSERT INTO issues (id, title, issue_type, priority, description, created_at, updated_at, mutation_hash) VALUES ('t-legacy','Legacy','task',2,'','2025-01-01T00:00:00Z','2025-01-01T00:00:00Z','')"); err != nil {
		t.Fatalf("insert legacy row: %v", err)
	}
	audit, err := st.VerifyAllIssueSignatures()
	if err != nil {
		t.Fatalf("VerifyAllIssueSignatures failed: %v", err)
	}
	if audit.Valid != 1 || len(audit.Unsigned) != 1 || len(audit.Invalid) != 0 {
		t.Fatalf("unexpected audit: %+v", audit)
	}
	fixed, err := st.FixSignatures()
	if err != nil || fixed != 1 {
		t.Fatalf("FixSignatures fixed=%d err=%v", fixed, err)
	}
	audit, _ = st.VerifyAllIssueSignatures()
	if audit.Valid != 2 || len(audit.Unsigned) != 0 {
		t.Fatalf("expected all signed after fix: %+v", audit)
	}

	// Orphan dependency detection.
	if _, err := st.db.Exec("INSERT INTO dependencies (child_id, parent_id) VALUES ('t-signed', 'ghost-xyz')"); err != nil {
		t.Fatalf("insert orphan dep: %v", err)
	}
	orphans, err := st.OrphanDependencies()
	if err != nil || len(orphans) != 1 || orphans[0].ParentID != "ghost-xyz" {
		t.Fatalf("unexpected orphans: %v, %v", orphans, err)
	}
}
