package main

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"
	"sbeads/internal/domain"
)

func NewReadyCmd() *cobra.Command {
	var (
		jsonFlag    bool
		labelFilter string
	)
	cmd := &cobra.Command{
		Use:   "ready",
		Short: "List all ready issues",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			appCtx := GetAppContext(cmd.Context())
			if appCtx == nil || appCtx.Service == nil || appCtx.Storage == nil {
				return errors.New("service domain unavailable in context")
			}

			issues, err := appCtx.Service.Ready()
			if err != nil {
				return fmt.Errorf("listing ready issues: %w", err)
			}

			if labelFilter != "" {
				ids, err := appCtx.Storage.GetIssueIDsByLabel(labelFilter)
				if err != nil {
					return fmt.Errorf("filtering by label: %w", err)
				}
				allowed := make(map[string]bool, len(ids))
				for _, id := range ids {
					allowed[id] = true
				}
				kept := issues[:0]
				for _, iss := range issues {
					if allowed[iss.ID] {
						kept = append(kept, iss)
					}
				}
				issues = kept
			}

			if jsonFlag {
				items := make([]*issueJSON, 0, len(issues))
				for i := range issues {
					items = append(items, issueToJSON(&issues[i], domain.StatusOpen))
				}
				return writeJSON(cmd, items)
			}

			if len(issues) == 0 {
				fmt.Fprintln(cmd.OutOrStdout(), "No ready issues")
				return nil
			}
			for _, issue := range issues {
				fmt.Fprintln(cmd.OutOrStdout(), domain.FormatOneLiner(&issue, domain.StatusOpen))
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&labelFilter, "label", "", "Filter by label")
	cmd.Flags().BoolVar(&jsonFlag, "json", false, "Output in JSON format")
	return cmd
}
