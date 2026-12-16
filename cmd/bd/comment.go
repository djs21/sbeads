package main

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

func defaultCommentAuthor() string {
	for _, env := range []string{"SBEADS_AUTHOR", "USER"} {
		if v := strings.TrimSpace(os.Getenv(env)); v != "" {
			return v
		}
	}
	return "me"
}

// NewCommentCmd adds comments to issues.
func NewCommentCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "comment",
		Short: "Manage issue comments",
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 {
				return fmt.Errorf("unknown command: %s", args[0])
			}
			_ = cmd.Usage()
			return errors.New("subcommand required")
		},
	}
	cmd.AddCommand(newCommentAddCmd())
	return cmd
}

func newCommentAddCmd() *cobra.Command {
	var (
		author   string
		jsonFlag bool
	)
	cmd := &cobra.Command{
		Use:   "add [issue-id] [text]",
		Short: "Add a comment to an issue",
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) < 2 {
				return errors.New("usage: sbeads comment add <issue-id> <text>")
			}
			appCtx := GetAppContext(cmd.Context())
			if appCtx == nil || appCtx.Storage == nil {
				return errors.New("storage unavailable in context")
			}
			issueID, err := resolveIssueID(appCtx, args[0])
			if err != nil {
				return err
			}
			body := strings.Join(args[1:], " ")
			if strings.TrimSpace(author) == "" {
				author = defaultCommentAuthor()
			}
			comment, err := appCtx.Storage.AddComment(issueID, author, body)
			if err != nil {
				return fmt.Errorf("adding comment: %w", err)
			}
			if jsonFlag {
				return writeJSON(cmd, map[string]interface{}{
					"id":         comment.ID,
					"issue_id":   comment.IssueID,
					"author":     comment.Author,
					"body":       comment.Body,
					"created_at": comment.CreatedAt.Format(time.RFC3339),
				})
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Added comment %s to %s\n", comment.ID, comment.IssueID)
			return nil
		},
	}
	cmd.Flags().StringVarP(&author, "author", "a", "", "Comment author (defaults to SBEADS_AUTHOR or USER)")
	cmd.Flags().BoolVar(&jsonFlag, "json", false, "Output in JSON format")
	return cmd
}

// NewCommentsCmd lists comments for an issue.
func NewCommentsCmd() *cobra.Command {
	var jsonFlag bool
	cmd := &cobra.Command{
		Use:   "comments [issue-id]",
		Short: "List comments for an issue",
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) < 1 {
				return errors.New("issue ID is required")
			}
			appCtx := GetAppContext(cmd.Context())
			if appCtx == nil || appCtx.Storage == nil {
				return errors.New("storage unavailable in context")
			}
			issueID, err := resolveIssueID(appCtx, args[0])
			if err != nil {
				return err
			}
			comments, err := appCtx.Storage.ListComments(issueID)
			if err != nil {
				return fmt.Errorf("listing comments: %w", err)
			}
			if jsonFlag {
				items := make([]map[string]interface{}, 0, len(comments))
				for _, c := range comments {
					items = append(items, map[string]interface{}{
						"id":         c.ID,
						"issue_id":   c.IssueID,
						"author":     c.Author,
						"body":       c.Body,
						"created_at": c.CreatedAt.Format(time.RFC3339),
					})
				}
				return writeJSON(cmd, items)
			}
			if len(comments) == 0 {
				fmt.Fprintln(cmd.OutOrStdout(), "No comments")
				return nil
			}
			for _, c := range comments {
				fmt.Fprintf(cmd.OutOrStdout(), "%s [@%s] %s\n", c.CreatedAt.Format(time.RFC3339), strings.TrimPrefix(c.Author, "@"), c.Body)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&jsonFlag, "json", false, "Output in JSON format")
	return cmd
}
