package backend

import (
	"fmt"
	"strings"
)

// AddLabel attaches a label to an issue.
func (s *StorageImpl) AddLabel(issueID, label string) error {
	label = strings.TrimSpace(label)
	if label == "" {
		return fmt.Errorf("label cannot be empty")
	}
	var exists int
	if err := s.db.QueryRow("SELECT COUNT(1) FROM issues WHERE id = ?", issueID).Scan(&exists); err != nil {
		return err
	}
	if exists == 0 {
		return fmt.Errorf("issue not found: %s", issueID)
	}
	var dup int
	if err := s.db.QueryRow("SELECT COUNT(1) FROM issue_labels WHERE issue_id = ? AND label = ?", issueID, label).Scan(&dup); err != nil {
		return err
	}
	if dup > 0 {
		return fmt.Errorf("label already exists: %s on %s", label, issueID)
	}
	_, err := s.db.Exec("INSERT INTO issue_labels (issue_id, label) VALUES (?, ?)", issueID, label)
	return err
}

// RemoveLabel detaches a label from an issue.
func (s *StorageImpl) RemoveLabel(issueID, label string) error {
	res, err := s.db.Exec("DELETE FROM issue_labels WHERE issue_id = ? AND label = ?", issueID, label)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("label not found: %s on %s", label, issueID)
	}
	return nil
}

// GetLabels lists labels attached to an issue ordered alphabetically.
func (s *StorageImpl) GetLabels(issueID string) ([]string, error) {
	rows, err := s.db.Query("SELECT label FROM issue_labels WHERE issue_id = ? ORDER BY label ASC", issueID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var labels []string
	for rows.Next() {
		var label string
		if err := rows.Scan(&label); err != nil {
			return nil, err
		}
		labels = append(labels, label)
	}
	return labels, rows.Err()
}

// GetAllLabels returns every label with its usage count, ordered by label.
func (s *StorageImpl) GetAllLabels() (map[string]int, error) {
	rows, err := s.db.Query("SELECT label, COUNT(1) FROM issue_labels GROUP BY label ORDER BY label ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make(map[string]int)
	for rows.Next() {
		var label string
		var count int
		if err := rows.Scan(&label, &count); err != nil {
			return nil, err
		}
		result[label] = count
	}
	return result, rows.Err()
}

// GetIssueIDsByLabel returns issue IDs carrying the given label, ordered by ID.
func (s *StorageImpl) GetIssueIDsByLabel(label string) ([]string, error) {
	rows, err := s.db.Query("SELECT issue_id FROM issue_labels WHERE label = ? ORDER BY issue_id ASC", label)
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
