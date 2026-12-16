package backend

import (
	"fmt"
	"strings"

	"sbeads/internal/types"
)

// CreateChildIssue allocates the next direct-child ID under parentID and
// inserts issue, retrying with the next suffix on unique-ID collision.
func (s *StorageImpl) CreateChildIssue(parentID string, issue *types.Issue) error {
	const maxRetries = 5
	var lastErr error
	for attempt := 0; attempt < maxRetries; attempt++ {
		ids, err := s.issueIDs()
		if err != nil {
			return fmt.Errorf("listing issue ids: %w", err)
		}
		n := types.NextChildNumber(parentID, ids)
		issue.ID = types.ChildID(parentID, n)
		if err := s.CreateIssue(issue); err == nil {
			return nil
		} else {
			lastErr = err
			if !strings.Contains(err.Error(), "UNIQUE constraint failed") {
				return err
			}
		}
	}
	return lastErr
}

func (s *StorageImpl) issueIDs() ([]string, error) {
	rows, err := s.db.Query("SELECT id FROM issues ORDER BY id ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// DirectChildIDs returns the direct hierarchical child IDs of parentID sorted
// by ID. Grandchildren are excluded.
func (s *StorageImpl) DirectChildIDs(parentID string) ([]string, error) {
	ids, err := s.issueIDs()
	if err != nil {
		return nil, err
	}
	var children []string
	for _, id := range ids {
		if p, ok := types.ParentID(id); ok && p == parentID {
			children = append(children, id)
		}
	}
	return children, nil
}

// HierarchyAudit reports malformed hierarchical IDs and orphaned children.
type HierarchyAudit struct {
	Malformed []string
	Orphans   []string
}

// HierarchyIssues audits all issue IDs for malformed hierarchy segments and
// children whose immediate parent issue is missing.
func (s *StorageImpl) HierarchyIssues() (*HierarchyAudit, error) {
	ids, err := s.issueIDs()
	if err != nil {
		return nil, err
	}
	existing := make(map[string]bool, len(ids))
	for _, id := range ids {
		existing[id] = true
	}
	audit := &HierarchyAudit{}
	for _, id := range ids {
		if types.IsMalformedHierarchyID(id) {
			audit.Malformed = append(audit.Malformed, id)
			continue
		}
		if parent, ok := types.ParentID(id); ok && !existing[parent] {
			audit.Orphans = append(audit.Orphans, id)
		}
	}
	return audit, nil
}

// hierarchyDeleteTargets validates hierarchy delete safety and returns the IDs
// to delete (root plus descendants when cascade is true).
func (s *StorageImpl) hierarchyDeleteTargets(id string, cascade bool) ([]string, error) {
	ids, err := s.issueIDs()
	if err != nil {
		return nil, fmt.Errorf("listing issue ids: %w", err)
	}
	directCount := 0
	for _, candidate := range ids {
		if p, ok := types.ParentID(candidate); ok && p == id {
			directCount++
		}
	}
	if !cascade {
		if directCount > 0 {
			return nil, fmt.Errorf("cannot delete issue %s: %d hierarchical children exist (use --force to cascade)", id, directCount)
		}
		return []string{id}, nil
	}
	targets := []string{id}
	for _, candidate := range ids {
		if candidate == id {
			continue
		}
		if isHierarchyDescendant(candidate, id) {
			targets = append(targets, candidate)
		}
	}
	return targets, nil
}

func isHierarchyDescendant(candidate, ancestor string) bool {
	current := candidate
	for {
		parent, ok := types.ParentID(current)
		if !ok {
			return false
		}
		if parent == ancestor {
			return true
		}
		current = parent
	}
}
