package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"sbeads/internal/domain"
	"sbeads/internal/types"
)

func NewCreateCmd() *cobra.Command {
	var (
		title       string
		issueType   string
		priority    int
		description string
		blocked     int
		prefix      string
		parentID    string
		labels      []string
		jsonFlag    bool
	)

	cmd := &cobra.Command{
		Use:   "create [title]",
		Short: "Create a new issue",
		RunE: func(cmd *cobra.Command, args []string) error {
			if title == "" && len(args) > 0 {
				title = args[0]
			}
			if title == "" {
				return errors.New("--title is required")
			}
			if priority < types.PriorityMin || priority > types.PriorityMax {
				return errors.New("priority must be between 0 and 4")
			}

			appCtx := GetAppContext(cmd.Context())
			if appCtx == nil || appCtx.Service == nil {
				return errors.New("service domain unavailable in context")
			}

			if parentID != "" && prefix != "" {
				return domain.ErrParentPrefix
			}
			if parentID != "" {
				issue, err := appCtx.Service.CreateWithParent(parentID, title, issueType, priority, description, blocked)
				if err != nil {
					return fmt.Errorf("creating issue: %w", err)
				}
				for _, label := range labels {
					if err := appCtx.Storage.AddLabel(issue.ID, label); err != nil {
						return fmt.Errorf("adding label: %w", err)
					}
				}
				if jsonFlag {
					item := issueToJSON(issue, domain.StatusOpen)
					if len(labels) > 0 {
						item.Labels = labels
					}
					return writeJSON(cmd, item)
				}
				fmt.Fprintf(cmd.OutOrStdout(), "Created issue: %s (%s)\n", issue.ID, issue.Title)
				return nil
			}

			// Prefix resolution order:
			// 1. Explicit --prefix flag
			// 2. SBEADS_PREFIX environment variable
			// 3. Persisted prefix from `sbeads init --prefix`
			// 4. Auto-detected project prefix from active git root / directory
			// 5. Default fallback ("sbeads")
			resolvedPrefix := prefix
			if resolvedPrefix == "" {
				resolvedPrefix = os.Getenv("SBEADS_PREFIX")
			}
			if resolvedPrefix == "" {
				if stored, err := appCtx.Storage.GetMeta("prefix"); err == nil {
					resolvedPrefix = stored
				}
			}
			if resolvedPrefix == "" {
				resolvedPrefix = domain.DetectProjectPrefix("")
			}

			issue, err := appCtx.Service.CreateWithPrefix(resolvedPrefix, title, issueType, priority, description, blocked)
			if err != nil {
				return fmt.Errorf("creating issue: %w", err)
			}
			for _, label := range labels {
				if err := appCtx.Storage.AddLabel(issue.ID, label); err != nil {
					return fmt.Errorf("adding label: %w", err)
				}
			}

			if jsonFlag {
				item := issueToJSON(issue, domain.StatusOpen)
				if len(labels) > 0 {
					item.Labels = labels
				}
				return writeJSON(cmd, item)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Created issue: %s (%s)\n", issue.ID, issue.Title)
			return nil
		},
	}

	flags := cmd.Flags()
	flags.StringVarP(&title, "title", "t", "", "Issue title")
	flags.IntVarP(&priority, "priority", "p", types.PriorityDefault, "Priority 0..4 (P0 most urgent, default P2)")
	flags.StringVarP(&description, "description", "d", "", "Description")
	flags.StringVar(&issueType, "issue-type", "task", "Issue type")
	flags.StringVarP(&issueType, "type", "y", "task", "Issue type (alias)")
	flags.IntVarP(&blocked, "blocked", "b", 0, "Is blocked (0 or 1)")
	flags.StringVar(&prefix, "prefix", "", "Custom issue ID prefix (defaults to active project name)")
	flags.StringVar(&parentID, "parent", "", "Create a hierarchical child under this parent issue ID")
	flags.StringArrayVar(&labels, "label", nil, "Label to attach (repeatable)")
	flags.BoolVar(&jsonFlag, "json", false, "Output in JSON format")

	return cmd
}
