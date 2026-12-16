package backend

import (
	"os"
	"path/filepath"

	"sbeads/internal/types"
)

// SignatureAudit summarizes HMAC verification across all issue rows.
type SignatureAudit struct {
	Valid    int
	Invalid  []string
	Unsigned []string
}

// VerifyAllIssueSignatures checks every issue row's stored HMAC against its contents.
func (s *StorageImpl) VerifyAllIssueSignatures() (*SignatureAudit, error) {
	audit := &SignatureAudit{}
	rows, err := s.db.Query("SELECT id, title, issue_type, priority, description, is_blocked, is_closed, is_claimed, agent, assignee, COALESCE(mutation_hash, '') FROM issues ORDER BY id ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var iss types.Issue
		var hash string
		if err := rows.Scan(&iss.ID, &iss.Title, &iss.IssueType, &iss.Priority, &iss.Description, &iss.IsBlocked, &iss.IsClosed, &iss.IsClaimed, &iss.Agent, &iss.Assignee, &hash); err != nil {
			return nil, err
		}
		if hash == "" {
			audit.Unsigned = append(audit.Unsigned, iss.ID)
			continue
		}
		if len(s.authKey) > 0 && !VerifyIssueHMAC(s.authKey, &iss, hash) {
			audit.Invalid = append(audit.Invalid, iss.ID)
			continue
		}
		audit.Valid++
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return audit, nil
}

// FixSignatures signs legacy issue rows that have no mutation_hash and returns how many were updated.
func (s *StorageImpl) FixSignatures() (int, error) {
	if len(s.authKey) == 0 {
		return 0, nil
	}
	rows, err := s.db.Query("SELECT id, title, issue_type, priority, description, is_blocked, is_closed, is_claimed, agent, assignee FROM issues WHERE COALESCE(mutation_hash, '') = ''")
	if err != nil {
		return 0, err
	}
	var pending []types.Issue
	for rows.Next() {
		var iss types.Issue
		if err := rows.Scan(&iss.ID, &iss.Title, &iss.IssueType, &iss.Priority, &iss.Description, &iss.IsBlocked, &iss.IsClosed, &iss.IsClaimed, &iss.Agent, &iss.Assignee); err != nil {
			_ = rows.Close()
			return 0, err
		}
		pending = append(pending, iss)
	}
	if err := rows.Close(); err != nil {
		return 0, err
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}
	fixed := 0
	for i := range pending {
		hash := ComputeIssueHMAC(s.authKey, &pending[i])
		if _, err := s.db.Exec("UPDATE issues SET mutation_hash = ? WHERE id = ?", hash, pending[i].ID); err != nil {
			return fixed, err
		}
		fixed++
	}
	return fixed, nil
}

// OrphanDependencies returns dependency edges referencing nonexistent issues.
func (s *StorageImpl) OrphanDependencies() ([]types.Dependency, error) {
	rows, err := s.db.Query(`SELECT child_id, parent_id FROM dependencies
		WHERE child_id NOT IN (SELECT id FROM issues) OR parent_id NOT IN (SELECT id FROM issues)
		ORDER BY child_id, parent_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var orphans []types.Dependency
	for rows.Next() {
		var d types.Dependency
		if err := rows.Scan(&d.ChildID, &d.ParentID); err != nil {
			return nil, err
		}
		orphans = append(orphans, d)
	}
	return orphans, rows.Err()
}

// AuthKeyInfo reports auth key existence and permission mode for diagnostics.
func AuthKeyInfo(keyDir string) (exists bool, mode uint32, err error) {
	info, statErr := os.Stat(filepath.Join(keyDir, AuthKeyFileName))
	if os.IsNotExist(statErr) {
		return false, 0, nil
	}
	if statErr != nil {
		return false, 0, statErr
	}
	return true, uint32(info.Mode().Perm()), nil
}
