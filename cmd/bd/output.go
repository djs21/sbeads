package main

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/spf13/cobra"
	"sbeads/internal/domain"
	"sbeads/internal/types"
)

// issueJSON is the shared machine-readable issue representation used by all commands.
type issueJSON struct {
	ID           string       `json:"id"`
	ParentID     string       `json:"parent_id,omitempty"`
	Title        string       `json:"title"`
	IssueType    string       `json:"issue_type"`
	Priority     int          `json:"priority"`
	Description  string       `json:"description,omitempty"`
	Status       string       `json:"status"`
	IsBlocked    int          `json:"is_blocked"`
	IsClosed     int          `json:"is_closed"`
	IsClaimed    int          `json:"is_claimed"`
	Agent        string       `json:"agent,omitempty"`
	Assignee     string       `json:"assignee,omitempty"`
	Labels       []string     `json:"labels,omitempty"`
	CommentCount int          `json:"comment_count,omitempty"`
	CreatedAt    string       `json:"created_at,omitempty"`
	UpdatedAt    string       `json:"updated_at,omitempty"`
	Children     []*issueJSON `json:"children,omitempty"`
	Blockers     []*issueJSON `json:"blockers,omitempty"`
	Dependents   []*issueJSON `json:"dependents,omitempty"`
}

// writeJSON encodes v as indented JSON on one stdout block.
func writeJSON(cmd *cobra.Command, v interface{}) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling json: %w", err)
	}
	_, err = fmt.Fprintln(cmd.OutOrStdout(), string(data))
	return err
}

func formatTimestamp(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format(time.RFC3339)
}

// issueStatusSimple computes a status from issue flags without dependency lookups.
func issueStatusSimple(issue *types.Issue) domain.Status {
	if issue == nil {
		return domain.StatusOpen
	}
	if issue.IsClosed != 0 {
		return domain.StatusClosed
	}
	if issue.IsBlocked != 0 {
		return domain.StatusBlocked
	}
	if issue.IsClaimed != 0 {
		return domain.StatusClaimed
	}
	return domain.StatusOpen
}

// issueToJSON converts an issue to the shared JSON representation.
func issueToJSON(issue *types.Issue, status domain.Status) *issueJSON {
	if issue == nil {
		return nil
	}
	parentID := ""
	if p, ok := types.ParentID(issue.ID); ok {
		parentID = p
	}
	return &issueJSON{
		ID:          issue.ID,
		ParentID:    parentID,
		Title:       issue.Title,
		IssueType:   issue.IssueType,
		Priority:    issue.Priority,
		Description: issue.Description,
		Status:      string(status),
		IsBlocked:   issue.IsBlocked,
		IsClosed:    issue.IsClosed,
		IsClaimed:   issue.IsClaimed,
		Agent:       issue.Agent,
		Assignee:    issue.Assignee,
		CreatedAt:   formatTimestamp(issue.CreatedAt),
		UpdatedAt:   formatTimestamp(issue.UpdatedAt),
	}
}
