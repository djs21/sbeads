package backend

import (
	"fmt"
	"strings"
	"time"

	"sbeads/internal/types"
)

// AddComment appends a comment to an issue and returns the stored record.
func (s *StorageImpl) AddComment(issueID, author, body string) (*types.Comment, error) {
	body = strings.TrimSpace(body)
	if body == "" {
		return nil, fmt.Errorf("comment body cannot be empty")
	}
	var exists int
	if err := s.db.QueryRow("SELECT COUNT(1) FROM issues WHERE id = ?", issueID).Scan(&exists); err != nil {
		return nil, err
	}
	if exists == 0 {
		return nil, fmt.Errorf("issue not found: %s", issueID)
	}
	if strings.TrimSpace(author) == "" {
		author = "me"
	}
	created := time.Now()

	const maxRetries = 5
	var lastErr error
	for attempt := 0; attempt < maxRetries; attempt++ {
		c := &types.Comment{
			ID:        "c-" + types.GenerateShortHashWithLength(8),
			IssueID:   issueID,
			Author:    strings.TrimSpace(author),
			Body:      body,
			CreatedAt: created,
		}
		_, err := s.db.Exec("INSERT INTO comments (id, issue_id, author, body, created_at) VALUES (?, ?, ?, ?, ?)",
			c.ID, c.IssueID, c.Author, c.Body, c.CreatedAt.Format(time.RFC3339))
		if err == nil {
			return c, nil
		}
		lastErr = err
		if !strings.Contains(err.Error(), "UNIQUE constraint failed") {
			break
		}
	}
	return nil, fmt.Errorf("adding comment: %w", lastErr)
}

// ListComments returns comments for an issue in chronological order.
func (s *StorageImpl) ListComments(issueID string) ([]types.Comment, error) {
	rows, err := s.db.Query("SELECT id, issue_id, author, body, created_at FROM comments WHERE issue_id = ? ORDER BY created_at ASC, id ASC", issueID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var comments []types.Comment
	for rows.Next() {
		var c types.Comment
		var created string
		if err := rows.Scan(&c.ID, &c.IssueID, &c.Author, &c.Body, &created); err != nil {
			return nil, err
		}
		if t, err := time.Parse(time.RFC3339, created); err == nil {
			c.CreatedAt = t
		}
		comments = append(comments, c)
	}
	return comments, rows.Err()
}

// CountComments returns the number of comments on an issue.
func (s *StorageImpl) CountComments(issueID string) (int, error) {
	var count int
	if err := s.db.QueryRow("SELECT COUNT(1) FROM comments WHERE issue_id = ?", issueID).Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}
