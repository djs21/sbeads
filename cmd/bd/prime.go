package main

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"
	"sbeads/internal/domain"
	"sbeads/internal/types"
)

type primeContext struct {
	Counts   map[string]int `json:"counts"`
	Ready    []*issueJSON   `json:"ready"`
	Memories []memoryJSON   `json:"memories"`
	Hints    []string       `json:"hints"`
}

type memoryJSON struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// NewPrimeCmd prints workflow context for agents.
func NewPrimeCmd() *cobra.Command {
	var (
		jsonFlag bool
		limit    int
	)
	cmd := &cobra.Command{
		Use:   "prime",
		Short: "Print agent workflow context (counts, ready tasks, memories)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			appCtx := GetAppContext(cmd.Context())
			if appCtx == nil || appCtx.Storage == nil {
				return errors.New("storage unavailable in context")
			}
			all, err := appCtx.Storage.ListIssues()
			if err != nil {
				return fmt.Errorf("listing issues: %w", err)
			}
			issueByID := make(map[string]*types.Issue, len(all))
			for i := range all {
				issueByID[all[i].ID] = &all[i]
			}

			counts := map[string]int{"open": 0, "ready": 0, "claimed": 0, "blocked": 0, "closed": 0}
			var ready []types.Issue
			claimed, blocked, closedCount := 0, 0, 0
			for i := range all {
				iss := &all[i]
				if iss.IsClosed != 0 {
					closedCount++
					continue
				}
				deps, err := appCtx.Storage.GetDependencies(iss.ID)
				if err != nil {
					return fmt.Errorf("getting dependencies: %w", err)
				}
				hasUnclosed := false
				for _, pid := range deps {
					if p, ok := issueByID[pid]; ok && p.IsClosed == 0 {
						hasUnclosed = true
						break
					}
				}
				st := domain.ComputeStatus(iss, hasUnclosed)
				switch st {
				case domain.StatusClaimed:
					claimed++
				case domain.StatusBlocked:
					blocked++
				case domain.StatusOpen:
					ready = append(ready, *iss)
				}
			}
			// Sort ready by priority ASC then created_at ASC then id ASC.
			for i := 1; i < len(ready); i++ {
				for j := i; j > 0 && lessIssue(&ready[j], &ready[j-1]); j-- {
					ready[j], ready[j-1] = ready[j-1], ready[j]
				}
			}
			counts["open"] = len(all) - closedCount
			counts["ready"] = len(ready)
			counts["claimed"] = claimed
			counts["blocked"] = blocked
			counts["closed"] = closedCount

			if limit > 0 && len(ready) > limit {
				ready = ready[:limit]
			}
			readyJSON := make([]*issueJSON, 0, len(ready))
			for i := range ready {
				readyJSON = append(readyJSON, issueToJSON(&ready[i], domain.StatusOpen))
			}

			memories, err := appCtx.Storage.ListMemories()
			if err != nil {
				return fmt.Errorf("listing memories: %w", err)
			}
			memJSON := make([]memoryJSON, 0, len(memories))
			for _, m := range memories {
				memJSON = append(memJSON, memoryJSON{Key: m.Key, Value: m.Value})
			}

			ctx := primeContext{
				Counts:   counts,
				Ready:    readyJSON,
				Memories: memJSON,
				Hints: []string{
					"sbeads ready  # find unblocked work",
					"sbeads show <id>  # inspect details",
					"sbeads claim <id> --agent <name>  # take a task",
					"sbeads close <id>  # finish after tests pass",
				},
			}
			if jsonFlag {
				return writeJSON(cmd, ctx)
			}
			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "Ready: %d | Claimed: %d | Blocked: %d | Closed: %d\n",
				counts["ready"], counts["claimed"], counts["blocked"], counts["closed"])
			if len(ready) > 0 {
				fmt.Fprintln(out, "Top ready:")
				for i := range ready {
					fmt.Fprintf(out, "  %s\n", domain.FormatOneLiner(&ready[i], domain.StatusOpen))
				}
			}
			if len(memories) > 0 {
				fmt.Fprintln(out, "Memories:")
				for _, m := range memories {
					fmt.Fprintf(out, "  %s = %s\n", m.Key, m.Value)
				}
			}
			fmt.Fprintln(out, "Workflow:")
			for _, h := range ctx.Hints {
				fmt.Fprintf(out, "  %s\n", h)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&jsonFlag, "json", false, "Output in JSON format")
	cmd.Flags().IntVar(&limit, "limit", 5, "Maximum ready issues to show (0 = all)")
	return cmd
}

func lessIssue(a, b *types.Issue) bool {
	if a.Priority != b.Priority {
		return a.Priority < b.Priority
	}
	if !a.CreatedAt.Equal(b.CreatedAt) {
		return a.CreatedAt.Before(b.CreatedAt)
	}
	return a.ID < b.ID
}
