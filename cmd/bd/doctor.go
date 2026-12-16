package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"sbeads/backend"
	"sbeads/internal/skill"
)

type doctorCheck struct {
	Name    string   `json:"name"`
	Status  string   `json:"status"`
	Details string   `json:"details"`
	Items   []string `json:"items,omitempty"`
	Fixed   bool     `json:"fixed,omitempty"`
}

type doctorReport struct {
	OK       bool          `json:"ok"`
	Failures int           `json:"failures"`
	Warnings int           `json:"warnings"`
	Checks   []doctorCheck `json:"checks"`
}

// NewDoctorCmd runs integrity and workspace health checks.
func NewDoctorCmd() *cobra.Command {
	var (
		fix      bool
		jsonFlag bool
	)
	cmd := &cobra.Command{
		Use:   "doctor",
		Short: "Check database integrity and workspace health",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			appCtx := GetAppContext(cmd.Context())
			if appCtx == nil || appCtx.Storage == nil {
				return errors.New("storage unavailable in context")
			}
			dbDir := filepath.Dir(appCtx.DBPath)
			var checks []doctorCheck

			// 1. auth.key existence and permissions
			authCheck := doctorCheck{Name: "auth_key", Status: "ok"}
			exists, mode, err := backend.AuthKeyInfo(dbDir)
			switch {
			case err != nil:
				authCheck.Status, authCheck.Details = "fail", err.Error()
			case !exists:
				if fix {
					if _, ferr := backend.EnsureAuthKey(dbDir); ferr != nil {
						authCheck.Status, authCheck.Details = "fail", ferr.Error()
					} else {
						authCheck.Status, authCheck.Details, authCheck.Fixed = "ok", "created auth.key (0600)", true
					}
				} else {
					authCheck.Status, authCheck.Details = "fail", "auth.key missing"
				}
			case mode != 0600:
				if fix {
					if cerr := os.Chmod(filepath.Join(dbDir, backend.AuthKeyFileName), 0600); cerr != nil {
						authCheck.Status, authCheck.Details = "fail", cerr.Error()
					} else {
						authCheck.Status, authCheck.Details, authCheck.Fixed = "ok", "enforced 0600 permissions", true
					}
				} else {
					authCheck.Status, authCheck.Details = "fail", fmt.Sprintf("auth.key permissions %04o (want 0600)", mode)
				}
			default:
				authCheck.Details = "auth.key present with 0600 permissions"
			}
			checks = append(checks, authCheck)

			// 2. HMAC verification
			hmacCheck := doctorCheck{Name: "hmac", Status: "ok"}
			audit, err := appCtx.Storage.VerifyAllIssueSignatures()
			if err != nil {
				hmacCheck.Status, hmacCheck.Details = "fail", err.Error()
			} else {
				if fix && len(audit.Unsigned) > 0 {
					fixed, ferr := appCtx.Storage.FixSignatures()
					if ferr != nil {
						hmacCheck.Status, hmacCheck.Details = "fail", ferr.Error()
					} else {
						hmacCheck.Fixed = fixed > 0
						audit, _ = appCtx.Storage.VerifyAllIssueSignatures()
					}
				}
				hmacCheck.Details = fmt.Sprintf("%d valid signatures", audit.Valid)
				if len(audit.Unsigned) > 0 {
					hmacCheck.Status = "fail"
					hmacCheck.Details += fmt.Sprintf(", %d unsigned", len(audit.Unsigned))
					hmacCheck.Items = append(hmacCheck.Items, audit.Unsigned...)
				}
				if len(audit.Invalid) > 0 {
					hmacCheck.Status = "fail"
					hmacCheck.Details += fmt.Sprintf(", %d invalid", len(audit.Invalid))
					hmacCheck.Items = append(hmacCheck.Items, audit.Invalid...)
				}
			}
			checks = append(checks, hmacCheck)

			// 3. Schema version
			schemaCheck := doctorCheck{Name: "schema", Status: "ok"}
			dbVer, verr := appCtx.Storage.SchemaVersion()
			if verr != nil {
				schemaCheck.Status, schemaCheck.Details = "fail", verr.Error()
			} else {
				schemaCheck.Details = fmt.Sprintf("database v%d, binary knows up to v%d", dbVer, backend.KnownVersion())
				if dbVer > backend.KnownVersion() {
					schemaCheck.Status = "fail"
					schemaCheck.Details += " (skew)"
				}
			}
			checks = append(checks, schemaCheck)

			// 4. Orphan dependencies
			orphanCheck := doctorCheck{Name: "orphan_dependencies", Status: "ok", Details: "no orphan edges"}
			orphans, err := appCtx.Storage.OrphanDependencies()
			if err != nil {
				orphanCheck.Status, orphanCheck.Details = "fail", err.Error()
			} else if len(orphans) > 0 {
				orphanCheck.Status = "fail"
				orphanCheck.Details = fmt.Sprintf("%d orphan edge(s)", len(orphans))
				for _, o := range orphans {
					orphanCheck.Items = append(orphanCheck.Items, o.ChildID+" -> "+o.ParentID)
				}
			}
			checks = append(checks, orphanCheck)

			// 5. Hierarchy integrity
			hierarchyCheck := doctorCheck{Name: "hierarchy", Status: "ok", Details: "hierarchy intact"}
			hAudit, herr := appCtx.Storage.HierarchyIssues()
			if herr != nil {
				hierarchyCheck.Status, hierarchyCheck.Details = "fail", herr.Error()
			} else if len(hAudit.Malformed) > 0 || len(hAudit.Orphans) > 0 {
				hierarchyCheck.Status = "fail"
				hierarchyCheck.Details = fmt.Sprintf("%d malformed, %d orphan(s)", len(hAudit.Malformed), len(hAudit.Orphans))
				for _, id := range hAudit.Malformed {
					hierarchyCheck.Items = append(hierarchyCheck.Items, id+" (malformed)")
				}
				for _, id := range hAudit.Orphans {
					hierarchyCheck.Items = append(hierarchyCheck.Items, id+" (orphan)")
				}
			}
			checks = append(checks, hierarchyCheck)

			// 6. JSONL export drift
			jsonlCheck := doctorCheck{Name: "jsonl_export", Status: "ok"}
			jsonlPath := filepath.Join(dbDir, "issues.jsonl")
			if _, statErr := os.Stat(jsonlPath); os.IsNotExist(statErr) {
				jsonlCheck.Details = "no export file present"
			} else {
				disk, rerr := os.ReadFile(jsonlPath)
				var buf bytes.Buffer
				eerr := appCtx.Storage.ExportJSONL(&buf)
				switch {
				case rerr != nil:
					jsonlCheck.Status, jsonlCheck.Details = "fail", rerr.Error()
				case eerr != nil:
					jsonlCheck.Status, jsonlCheck.Details = "fail", eerr.Error()
				case bytes.Equal(disk, buf.Bytes()):
					jsonlCheck.Details = "export matches database"
				default:
					if fix {
						if werr := os.WriteFile(jsonlPath, buf.Bytes(), 0644); werr != nil {
							jsonlCheck.Status, jsonlCheck.Details = "fail", werr.Error()
						} else {
							jsonlCheck.Fixed = true
							jsonlCheck.Details = "export drift detected and rewritten"
						}
					} else {
						jsonlCheck.Status, jsonlCheck.Details = "fail", "export drift detected (run --fix to rewrite)"
					}
				}
			}
			checks = append(checks, jsonlCheck)

			// 7. Skill sync status
			skillCheck := doctorCheck{Name: "skill_sync", Status: "ok"}
			state, _, ierr := skill.Inspect()
			if ierr != nil {
				skillCheck.Status, skillCheck.Details = "warn", ierr.Error()
			} else {
				skillCheck.Details = fmt.Sprintf("installed state: %s", state)
				if state == skill.StateModified {
					skillCheck.Status = "warn"
					skillCheck.Details += " (user copy preserved; use 'sbeads skill install --force')"
				}
			}
			checks = append(checks, skillCheck)

			report := doctorReport{OK: true, Checks: checks}
			for _, c := range checks {
				switch c.Status {
				case "fail":
					report.Failures++
				case "warn":
					report.Warnings++
				}
			}
			report.OK = report.Failures == 0

			if jsonFlag {
				if err := writeJSON(cmd, report); err != nil {
					return err
				}
			} else {
				out := cmd.OutOrStdout()
				for _, c := range checks {
					label := "[OK]"
					switch c.Status {
					case "fail":
						label = "[FAIL]"
					case "warn":
						label = "[WARN]"
					}
					fmt.Fprintf(out, "%s %s: %s\n", label, c.Name, c.Details)
					for _, item := range c.Items {
						fmt.Fprintf(out, "    - %s\n", item)
					}
				}
				if report.OK {
					fmt.Fprintf(out, "Doctor found no failures (%d warning(s))\n", report.Warnings)
				} else {
					fmt.Fprintf(out, "Doctor found %d failure(s) (%d warning(s))\n", report.Failures, report.Warnings)
				}
			}
			if report.Failures > 0 {
				return fmt.Errorf("doctor found %d failure(s)", report.Failures)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&fix, "fix", false, "Repair safe issues (sign legacy rows, fix auth.key perms, rewrite drifted export; never invents parents)")
	cmd.Flags().BoolVar(&jsonFlag, "json", false, "Output in JSON format")
	return cmd
}
