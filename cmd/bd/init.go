package main

import (
	"errors"
	"fmt"
	"path/filepath"

	"github.com/spf13/cobra"
	"sbeads/internal/domain"
	"sbeads/internal/skill"
)

type initResult struct {
	DBPath      string       `json:"db_path"`
	Prefix      string       `json:"prefix"`
	AuthKeyPath string       `json:"auth_key_path"`
	SchemaVer   int          `json:"schema_version"`
	Skill       skill.Result `json:"skill"`
}

// NewInitCmd initializes the sbeads workspace idempotently.
func NewInitCmd() *cobra.Command {
	var (
		prefix   string
		quiet    bool
		jsonFlag bool
	)
	cmd := &cobra.Command{
		Use:   "init",
		Short: "Initialize the sbeads workspace in this repository",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			appCtx := GetAppContext(cmd.Context())
			if appCtx == nil || appCtx.Storage == nil {
				return errors.New("storage unavailable in context")
			}

			resolved := prefix
			if resolved != "" {
				resolved = domain.CleanPrefix(resolved)
				if err := appCtx.Storage.SetMeta("prefix", resolved); err != nil {
					return fmt.Errorf("saving prefix: %w", err)
				}
			} else if stored, err := appCtx.Storage.GetMeta("prefix"); err == nil && stored != "" {
				resolved = stored
			} else {
				resolved = domain.DetectProjectPrefix("")
			}

			dbDir := filepath.Dir(appCtx.DBPath)
			_, _ = domain.EnsureGitignoreProtection(dbDir)
			_, _ = domain.EnsureAgentsOnboarding(dbDir)

			skillRes, skipped, err := lazySyncSkill(appCtx)
			if err != nil {
				return fmt.Errorf("syncing skill: %w", err)
			}
			if skillRes.Notice != "" {
				fmt.Fprintln(cmd.ErrOrStderr(), skillRes.Notice)
			}
			if skipped {
				skillRes.Action = skill.ActionSkipped
			}

			schemaVer, _ := appCtx.Storage.SchemaVersion()
			res := initResult{
				DBPath:      appCtx.DBPath,
				Prefix:      resolved,
				AuthKeyPath: filepath.Join(dbDir, "auth.key"),
				SchemaVer:   schemaVer,
				Skill:       skillRes,
			}

			if jsonFlag {
				return writeJSON(cmd, res)
			}
			if quiet {
				return nil
			}
			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "Initialized sbeads workspace\n")
			fmt.Fprintf(out, "  Database: %s (schema v%d)\n", res.DBPath, res.SchemaVer)
			fmt.Fprintf(out, "  Prefix: %s\n", res.Prefix)
			fmt.Fprintf(out, "  Auth key: %s (0600)\n", res.AuthKeyPath)
			fmt.Fprintf(out, "Next steps:\n")
			fmt.Fprintf(out, "  sbeads create \"My first task\" --priority 1\n")
			fmt.Fprintf(out, "  sbeads ready\n")
			fmt.Fprintf(out, "  sbeads prime\n")
			return nil
		},
	}
	cmd.Flags().StringVar(&prefix, "prefix", "", "Persist the project issue ID prefix")
	cmd.Flags().BoolVarP(&quiet, "quiet", "q", false, "Suppress human-oriented output")
	cmd.Flags().BoolVar(&jsonFlag, "json", false, "Output in JSON format")
	return cmd
}
