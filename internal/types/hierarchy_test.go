package types

import "testing"

func TestHierarchyHelpers(t *testing.T) {
	if MaxHierarchyDepth != 3 {
		t.Fatalf("MaxHierarchyDepth = %d, want 3", MaxHierarchyDepth)
	}
	if got := ChildID("sbeads-abc", 2); got != "sbeads-abc.2" {
		t.Errorf("ChildID = %q", got)
	}
	p, ok := ParentID("sbeads-abc.1")
	if !ok || p != "sbeads-abc" {
		t.Errorf("ParentID(child) = %q,%v", p, ok)
	}
	p, ok = ParentID("sbeads-abc.1.2")
	if !ok || p != "sbeads-abc.1" {
		t.Errorf("ParentID(grandchild) = %q,%v", p, ok)
	}
	if _, ok := ParentID("sbeads-abc"); ok {
		t.Errorf("root should not have hierarchical parent")
	}
	for _, id := range []string{"sbeads-abc.0", "sbeads-abc.01", "sbeads-abc.x", "sbeads-abc.", ".1"} {
		if _, ok := ParentID(id); ok {
			t.Errorf("malformed %q should not have parent", id)
		}
	}

	depthCases := map[string]int{
		"sbeads-abc": 0, "sbeads-abc.1": 1, "sbeads-abc.1.1": 2, "sbeads-abc.1.1.1": 3,
	}
	for id, want := range depthCases {
		if got := HierarchyDepth(id); got != want {
			t.Errorf("HierarchyDepth(%q) = %d, want %d", id, got, want)
		}
	}

	malformed := []string{
		"sbeads-abc.0", "sbeads-abc.01", "sbeads-abc.x", "sbeads-abc..1",
		"sbeads-abc.1.1.1.1", ".1", "sbeads-abc.",
	}
	for _, id := range malformed {
		if !IsMalformedHierarchyID(id) {
			t.Errorf("expected malformed: %q", id)
		}
	}
	valid := []string{"sbeads-abc", "sbeads-abc.1", "sbeads-abc.12", "sbeads-abc.1.2.3"}
	for _, id := range valid {
		if IsMalformedHierarchyID(id) {
			t.Errorf("unexpected malformed: %q", id)
		}
	}

	ids := []string{"sbeads-abc", "sbeads-abc.1", "sbeads-abc.2", "sbeads-abc.1.1", "sbeads-abc.10", "sbeads-abcd.99"}
	if got := NextChildNumber("sbeads-abc", ids); got != 11 {
		t.Errorf("NextChildNumber = %d, want 11", got)
	}
	if got := NextChildNumber("sbeads-none", ids); got != 1 {
		t.Errorf("NextChildNumber empty = %d, want 1", got)
	}
	grandOnly := []string{"sbeads-abc", "sbeads-abc.1.1"}
	if got := NextChildNumber("sbeads-abc", grandOnly); got != 1 {
		t.Errorf("NextChildNumber grandchild-only = %d, want 1", got)
	}
}
