package main

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"
)

// NewLabelCmd manages issue labels.
func NewLabelCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "label",
		Short: "Manage issue labels",
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 {
				return fmt.Errorf("unknown command: %s", args[0])
			}
			_ = cmd.Usage()
			return errors.New("subcommand required")
		},
	}
	cmd.AddCommand(newLabelAddCmd())
	cmd.AddCommand(newLabelRemoveCmd())
	cmd.AddCommand(newLabelListCmd())
	return cmd
}

func resolveIssueID(appCtx *AppContext, id string) (string, error) {
	issue, err := appCtx.Storage.GetIssue(id)
	if err != nil {
		return "", fmt.Errorf("issue not found: %s", id)
	}
	return issue.ID, nil
}

func newLabelAddCmd() *cobra.Command {
	var jsonFlag bool
	cmd := &cobra.Command{
		Use:   "add [issue-id] [label]",
		Short: "Add a label to an issue",
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) < 2 {
				return errors.New("usage: sbeads label add <issue-id> <label>")
			}
			appCtx := GetAppContext(cmd.Context())
			if appCtx == nil || appCtx.Storage == nil {
				return errors.New("storage unavailable in context")
			}
			issueID, err := resolveIssueID(appCtx, args[0])
			if err != nil {
				return err
			}
			label := args[1]
			if err := appCtx.Storage.AddLabel(issueID, label); err != nil {
				return fmt.Errorf("adding label: %w", err)
			}
			if jsonFlag {
				return writeJSON(cmd, map[string]string{"issue_id": issueID, "label": label, "status": "added"})
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Added label %s to %s\n", label, issueID)
			return nil
		},
	}
	cmd.Flags().BoolVar(&jsonFlag, "json", false, "Output in JSON format")
	return cmd
}

func newLabelRemoveCmd() *cobra.Command {
	var jsonFlag bool
	cmd := &cobra.Command{
		Use:     "rm [issue-id] [label]",
		Aliases: []string{"remove", "del"},
		Short:   "Remove a label from an issue",
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) < 2 {
				return errors.New("usage: sbeads label rm <issue-id> <label>")
			}
			appCtx := GetAppContext(cmd.Context())
			if appCtx == nil || appCtx.Storage == nil {
				return errors.New("storage unavailable in context")
			}
			issueID, err := resolveIssueID(appCtx, args[0])
			if err != nil {
				return err
			}
			label := args[1]
			if err := appCtx.Storage.RemoveLabel(issueID, label); err != nil {
				return fmt.Errorf("removing label: %w", err)
			}
			if jsonFlag {
				return writeJSON(cmd, map[string]string{"issue_id": issueID, "label": label, "status": "removed"})
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Removed label %s from %s\n", label, issueID)
			return nil
		},
	}
	cmd.Flags().BoolVar(&jsonFlag, "json", false, "Output in JSON format")
	return cmd
}

func newLabelListCmd() *cobra.Command {
	var jsonFlag bool
	cmd := &cobra.Command{
		Use:   "list [issue-id]",
		Short: "List labels for an issue or all labels",
		RunE: func(cmd *cobra.Command, args []string) error {
			appCtx := GetAppContext(cmd.Context())
			if appCtx == nil || appCtx.Storage == nil {
				return errors.New("storage unavailable in context")
			}
			if len(args) > 0 {
				issueID, err := resolveIssueID(appCtx, args[0])
				if err != nil {
					return err
				}
				labels, err := appCtx.Storage.GetLabels(issueID)
				if err != nil {
					return fmt.Errorf("listing labels: %w", err)
				}
				if jsonFlag {
					if labels == nil {
						labels = []string{}
					}
					return writeJSON(cmd, map[string]interface{}{"issue_id": issueID, "labels": labels})
				}
				if len(labels) == 0 {
					fmt.Fprintln(cmd.OutOrStdout(), "No labels")
					return nil
				}
				for _, l := range labels {
					fmt.Fprintln(cmd.OutOrStdout(), l)
				}
				return nil
			}
			all, err := appCtx.Storage.GetAllLabels()
			if err != nil {
				return fmt.Errorf("listing labels: %w", err)
			}
			if jsonFlag {
				return writeJSON(cmd, all)
			}
			if len(all) == 0 {
				fmt.Fprintln(cmd.OutOrStdout(), "No labels")
				return nil
			}
			for label, count := range all {
				fmt.Fprintf(cmd.OutOrStdout(), "%s (%d)\n", label, count)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&jsonFlag, "json", false, "Output in JSON format")
	return cmd
}
