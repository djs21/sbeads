package main

import (
	"errors"
	"fmt"
	"path/filepath"

	"github.com/spf13/cobra"
	"sbeads/backend"
	"sbeads/internal/domain"
)

func NewRootCmd() *cobra.Command {
	var dbPathFlag string
	var ignoreSchemaSkew bool

	rootCmd := &cobra.Command{
		Use:           "sbeads",
		Short:         "Classic Beads in Go: lightweight SQLite issue tracker for agents",
		Long:          "Classic Beads in Go: a lightweight, SQLite WAL + JSONL + HMAC issue tracker and dependency graph for AI agents and developers.",
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			if cmd.Name() == "sbeads" || cmd.Name() == "version" || cmd.Name() == "help" {
				return nil
			}
			// System binary install/uninstall must not touch workspace data.
			switch cmd.CommandPath() {
			case "sbeads install", "sbeads uninstall":
				return nil
			}

			dbPath := dbPathFlag
			if dbPath == "" {
				dbPath = getDBPath()
			}

			// doctor must open skewed databases so it can report the skew itself
			isDoctor := cmd.Name() == "doctor"
			opts := backend.Options{IgnoreSchemaSkew: ignoreSchemaSkew || isDoctor || backend.EnvIgnoreSchemaSkew()}
			if err := backend.CreateTablesWithOptions(dbPath, opts); err != nil {
				return fmt.Errorf("creating tables: %w", err)
			}

			// Automatically ensure local database and secret keys are protected in .gitignore
			_, _ = domain.EnsureGitignoreProtection(filepath.Dir(dbPath))

			// Automatically inject sbeads protocol guide into AGENTS.md on first use
			_, _ = domain.EnsureAgentsOnboarding(filepath.Dir(dbPath))

			storage, err := backend.NewStorageWithOptions(dbPath, opts)
			if err != nil {
				return fmt.Errorf("creating storage: %w", err)
			}

			service := domain.NewServiceDomain(storage)
			appCtx := &AppContext{
				DBPath:  dbPath,
				Storage: storage,
				Service: service,
			}

			cmd.SetContext(WithAppContext(cmd.Context(), appCtx))
			return nil
		},
		PersistentPostRunE: func(cmd *cobra.Command, args []string) error {
			appCtx := GetAppContext(cmd.Context())
			if appCtx != nil && appCtx.Storage != nil {
				return appCtx.Storage.Close()
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			_ = cmd.Help()
			return errors.New("command required")
		},
	}

	rootCmd.PersistentFlags().StringVar(&dbPathFlag, "db", "", "Database path")
	rootCmd.PersistentFlags().BoolVar(&ignoreSchemaSkew, "ignore-schema-skew", false, "Proceed despite a newer database schema version")

	rootCmd.AddCommand(NewCreateCmd())
	rootCmd.AddCommand(NewReadyCmd())
	rootCmd.AddCommand(NewClaimCmd())
	rootCmd.AddCommand(NewUnclaimCmd())
	rootCmd.AddCommand(NewCloseCmd())
	rootCmd.AddCommand(NewReopenCmd())
	rootCmd.AddCommand(NewShowCmd())
	rootCmd.AddCommand(NewDepCmd())
	rootCmd.AddCommand(NewListCmd())
	rootCmd.AddCommand(NewVersionCmd())
	rootCmd.AddCommand(NewDeleteCmd())
	rootCmd.AddCommand(NewUpdateCmd())
	rootCmd.AddCommand(NewExportCmd())
	rootCmd.AddCommand(NewImportCmd())
	rootCmd.AddCommand(NewBlockCmd())
	rootCmd.AddCommand(NewUnblockCmd())
	rootCmd.AddCommand(NewAssignCmd())
	rootCmd.AddCommand(NewInitCmd())
	rootCmd.AddCommand(NewSkillCmd())
	rootCmd.AddCommand(NewPrimeCmd())
	rootCmd.AddCommand(NewRememberCmd())
	rootCmd.AddCommand(NewRecallCmd())
	rootCmd.AddCommand(NewForgetCmd())
	rootCmd.AddCommand(NewLabelCmd())
	rootCmd.AddCommand(NewCommentCmd())
	rootCmd.AddCommand(NewCommentsCmd())
	rootCmd.AddCommand(NewDoctorCmd())
	rootCmd.AddCommand(NewInstallCmd())
	rootCmd.AddCommand(NewUninstallCmd())

	return rootCmd
}
