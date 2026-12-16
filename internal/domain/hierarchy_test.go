package domain

import (
	"errors"
	"strings"
	"testing"
)

func TestCreateWithParent(t *testing.T) {
	storage := setupTestStorage(t)
	svc := NewServiceDomain(storage)

	root, err := svc.CreateWithPrefix("proj", "Root", "task", 2, "", 0)
	if err != nil {
		t.Fatalf("create root: %v", err)
	}
	c1, err := svc.CreateWithParent(root.ID, "Child one", "task", 2, "", 0)
	if err != nil {
		t.Fatalf("create child1: %v", err)
	}
	if c1.ID != root.ID+".1" {
		t.Errorf("child1 id = %q, want %q", c1.ID, root.ID+".1")
	}
	c2, err := svc.CreateWithParent(root.ID, "Child two", "task", 2, "", 0)
	if err != nil {
		t.Fatalf("create child2: %v", err)
	}
	if c2.ID != root.ID+".2" {
		t.Errorf("child2 id = %q, want %q", c2.ID, root.ID+".2")
	}
	gc1, err := svc.CreateWithParent(c1.ID, "Grandchild one", "task", 2, "", 0)
	if err != nil {
		t.Fatalf("create grandchild: %v", err)
	}
	if gc1.ID != root.ID+".1.1" {
		t.Errorf("grandchild id = %q, want %q", gc1.ID, root.ID+".1.1")
	}
	c3, err := svc.CreateWithParent(root.ID, "Child three", "task", 2, "", 0)
	if err != nil {
		t.Fatalf("create child3: %v", err)
	}
	if c3.ID != root.ID+".3" {
		t.Errorf("child3 id = %q, want %q", c3.ID, root.ID+".3")
	}
	deps, err := storage.GetDependencies(c1.ID)
	if err != nil {
		t.Fatalf("deps: %v", err)
	}
	if len(deps) != 0 {
		t.Errorf("hierarchy must not create deps, got %v", deps)
	}
	if _, err := svc.CreateWithParent("proj-missing", "Orphan", "task", 2, "", 0); !errors.Is(err, ErrParentNotFound) {
		t.Errorf("missing parent err = %v, want ErrParentNotFound", err)
	}
	leaf, err := svc.CreateWithParent(gc1.ID, "Great", "task", 2, "", 0)
	if err != nil {
		t.Fatalf("depth 3 child: %v", err)
	}
	if !strings.HasSuffix(leaf.ID, ".1.1.1") {
		t.Errorf("depth3 id = %q", leaf.ID)
	}
	if _, err := svc.CreateWithParent(leaf.ID, "Too deep", "task", 2, "", 0); !errors.Is(err, ErrMaxHierarchyDepth) {
		t.Errorf("depth4 err = %v, want ErrMaxHierarchyDepth", err)
	}
}
