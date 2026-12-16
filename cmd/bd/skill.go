package main

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"
	"sbeads/internal/skill"
	"sbeads/skills"
)

const skillSyncMarkerKey = "skill_sync_hash"

// NewSkillCmd manages the bundled agent skill.
func NewSkillCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "skill",
		Short: "Manage the bundled sbeads agent skill",
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 {
				return fmt.Errorf("unknown command: %s", args[0])
			}
			_ = cmd.Usage()
			return errors.New("subcommand required")
		},
	}
	cmd.AddCommand(newSkillInstallCmd())
	cmd.AddCommand(newSkillStatusCmd())
	return cmd
}

func newSkillInstallCmd() *cobra.Command {
	var force, jsonFlag bool
	cmd := &cobra.Command{
		Use:   "install",
		Short: "Install or sync the bundled skill into ~/.agents/skills/sbeads",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			appCtx := GetAppContext(cmd.Context())
			res, err := skill.Sync(force)
			if err != nil {
				return fmt.Errorf("installing skill: %w", err)
			}
			if appCtx != nil && appCtx.Storage != nil {
				_ = appCtx.Storage.SetMeta(skillSyncMarkerKey, res.EmbeddedHash)
			}
			if res.Notice != "" {
				fmt.Fprintln(cmd.ErrOrStderr(), res.Notice)
			}
			if jsonFlag {
				return writeJSON(cmd, res)
			}
			switch res.Action {
			case skill.ActionCreated:
				fmt.Fprintf(cmd.OutOrStdout(), "Installed skill at %s\n", res.Path)
			case skill.ActionUnchanged:
				fmt.Fprintf(cmd.OutOrStdout(), "Skill already up to date at %s\n", res.Path)
			case skill.ActionOverwritten:
				fmt.Fprintf(cmd.OutOrStdout(), "Updated skill at %s\n", res.Path)
			case skill.ActionPreserved:
				fmt.Fprintf(cmd.OutOrStdout(), "Preserved existing skill at %s (use --force to overwrite)\n", res.Path)
			}
			return nil
		},
	}
	cmd.Flags().BoolVarP(&force, "force", "f", false, "Overwrite a modified skill file")
	cmd.Flags().BoolVar(&jsonFlag, "json", false, "Output in JSON format")
	return cmd
}

type skillStatus struct {
	Path           string `json:"path"`
	EmbeddedHash   string `json:"embedded_hash"`
	InstalledState string `json:"installed_state"`
	Marker         string `json:"marker,omitempty"`
	MarkerMatches  bool   `json:"marker_matches"`
	Notice         string `json:"notice,omitempty"`
}

func newSkillStatusCmd() *cobra.Command {
	var jsonFlag bool
	cmd := &cobra.Command{
		Use:   "status",
		Short: "Show bundled skill installation status",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			appCtx := GetAppContext(cmd.Context())
			state, _, err := skill.Inspect()
			if err != nil {
				return fmt.Errorf("inspecting skill: %w", err)
			}
			status := skillStatus{
				Path:           skill.TargetPath(),
				EmbeddedHash:   skills.SkillHash(),
				InstalledState: state,
			}
			if state == skill.StateModified {
				status.Notice = fmt.Sprintf("skill differs from bundled version; run 'sbeads skill install --force' to update")
			}
			if appCtx != nil && appCtx.Storage != nil {
				if marker, err := appCtx.Storage.GetMeta(skillSyncMarkerKey); err == nil {
					status.Marker = marker
					status.MarkerMatches = marker == status.EmbeddedHash
				}
				_ = appCtx.Storage.SetMeta(skillSyncMarkerKey, status.EmbeddedHash)
			}
			if jsonFlag {
				return writeJSON(cmd, status)
			}
			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "Skill path: %s\n", status.Path)
			fmt.Fprintf(out, "Embedded hash: %s\n", status.EmbeddedHash)
			fmt.Fprintf(out, "Installed state: %s\n", status.InstalledState)
			if status.MarkerMatches {
				fmt.Fprintln(out, "Sync marker: matches")
			} else {
				fmt.Fprintln(out, "Sync marker: stale or missing")
			}
			if status.Notice != "" {
				fmt.Fprintln(out, status.Notice)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&jsonFlag, "json", false, "Output in JSON format")
	return cmd
}

// lazySyncSkill syncs the skill only when the embedded hash differs from the stored marker.
// It returns skipped=true when the filesystem check was avoided.
func lazySyncSkill(appCtx *AppContext) (skill.Result, bool, error) {
	hash := skills.SkillHash()
	if appCtx != nil && appCtx.Storage != nil {
		if stored, err := appCtx.Storage.GetMeta(skillSyncMarkerKey); err == nil && stored == hash {
			return skill.Result{Path: skill.TargetPath(), EmbeddedHash: hash, Action: skill.ActionSkipped}, true, nil
		}
	}
	res, err := skill.Sync(false)
	if err != nil {
		return res, false, err
	}
	if appCtx != nil && appCtx.Storage != nil {
		_ = appCtx.Storage.SetMeta(skillSyncMarkerKey, hash)
	}
	return res, false, nil
}
