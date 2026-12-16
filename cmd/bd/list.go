package main

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/spf13/cobra"
	"sbeads/internal/domain"
	"sbeads/internal/types"
)

// NewListCmd creates the list command with filtering and tree view support.
func NewListCmd() *cobra.Command {
	var (
		allFlag     bool
		closedFlag  bool
		blockedFlag bool
		treeFlag    bool
		jsonFlag    bool
		labelFilter string
	)

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List issues with optional filtering and tree hierarchy",
		RunE: func(cmd *cobra.Command, args []string) error {
			appCtx := GetAppContext(cmd.Context())
			if appCtx == nil || appCtx.Storage == nil {
				return errors.New("storage unavailable in context")
			}

			allIssues, err := appCtx.Storage.ListIssues()
			if err != nil {
				return fmt.Errorf("listing issues: %w", err)
			}
			if len(allIssues) == 0 {
				if jsonFlag {
					return writeJSON(cmd, []issueJSON{})
				}
				fmt.Fprintln(cmd.OutOrStdout(), "No issues found")
				return nil
			}

			issueMap := make(map[string]*types.Issue, len(allIssues))
			for i := range allIssues {
				issueMap[allIssues[i].ID] = &allIssues[i]
			}

			parentsMap := make(map[string][]string, len(allIssues))
			statusMap := make(map[string]domain.Status, len(allIssues))
			for _, iss := range allIssues {
				deps, err := appCtx.Storage.GetDependencies(iss.ID)
				if err != nil {
					return fmt.Errorf("getting dependencies for %s: %w", iss.ID, err)
				}
				parentsMap[iss.ID] = deps
				hasUnclosedDeps := false
				for _, pID := range deps {
					if p, ok := issueMap[pID]; ok && p.IsClosed == 0 {
						hasUnclosedDeps = true
						break
					}
				}
				statusMap[iss.ID] = domain.ComputeStatus(&iss, hasUnclosedDeps)
			}

			allowedByLabel := map[string]bool(nil)
			if labelFilter != "" {
				ids, err := appCtx.Storage.GetIssueIDsByLabel(labelFilter)
				if err != nil {
					return fmt.Errorf("filtering by label: %w", err)
				}
				allowedByLabel = make(map[string]bool, len(ids))
				for _, id := range ids {
					allowedByLabel[id] = true
				}
			}

			filteredMap := make(map[string]*types.Issue)
			var filteredList []*types.Issue
			for i := range allIssues {
				iss := &allIssues[i]
				status := statusMap[iss.ID]
				match := false
				if allFlag {
					match = true
				} else if closedFlag || blockedFlag {
					if closedFlag && (status == domain.StatusClosed || iss.IsClosed != 0) {
						match = true
					}
					if blockedFlag && status == domain.StatusBlocked {
						match = true
					}
				} else {
					match = (iss.IsClosed == 0)
				}
				if match && allowedByLabel != nil && !allowedByLabel[iss.ID] {
					match = false
				}
				if match {
					filteredMap[iss.ID] = iss
					filteredList = append(filteredList, iss)
				}
			}

			if len(filteredList) == 0 {
				if jsonFlag {
					return writeJSON(cmd, []issueJSON{})
				}
				fmt.Fprintln(cmd.OutOrStdout(), "No issues found")
				return nil
			}

			sortIssues := func(issues []*types.Issue) {
				sort.Slice(issues, func(i, j int) bool {
					if issues[i].Priority != issues[j].Priority {
						return issues[i].Priority < issues[j].Priority
					}
					if !issues[i].CreatedAt.Equal(issues[j].CreatedAt) {
						return issues[i].CreatedAt.Before(issues[j].CreatedAt)
					}
					return issues[i].ID < issues[j].ID
				})
			}

			toJSON := func(iss *types.Issue) *issueJSON {
				item := issueToJSON(iss, statusMap[iss.ID])
				if labels, err := appCtx.Storage.GetLabels(iss.ID); err == nil && len(labels) > 0 {
					item.Labels = labels
				}
				return item
			}

			if !treeFlag {
				sortIssues(filteredList)
				if jsonFlag {
					items := make([]*issueJSON, 0, len(filteredList))
					for _, iss := range filteredList {
						items = append(items, toJSON(iss))
					}
					return writeJSON(cmd, items)
				}
				for _, iss := range filteredList {
					fmt.Fprintln(cmd.OutOrStdout(), domain.FormatOneLiner(iss, statusMap[iss.ID]))
				}
				return nil
			}

			childrenMap := make(map[string][]*types.Issue)
			hasParentInTree := make(map[string]bool)
			for _, iss := range filteredList {
				if pID, ok := types.ParentID(iss.ID); ok {
					if _, exists := filteredMap[pID]; exists {
						childrenMap[pID] = append(childrenMap[pID], iss)
						hasParentInTree[iss.ID] = true
					}
					continue
				}
				for _, pID := range parentsMap[iss.ID] {
					p, ok := filteredMap[pID]
					if ok && strings.EqualFold(p.IssueType, "epic") {
						childrenMap[pID] = append(childrenMap[pID], iss)
						hasParentInTree[iss.ID] = true
						break
					}
				}
			}
			for pID := range childrenMap {
				sortIssues(childrenMap[pID])
			}
			var roots []*types.Issue
			for _, iss := range filteredList {
				if !hasParentInTree[iss.ID] {
					roots = append(roots, iss)
				}
			}
			sortIssues(roots)

			if jsonFlag {
				visited := make(map[string]bool)
				var buildNode func(iss *types.Issue) *issueJSON
				buildNode = func(iss *types.Issue) *issueJSON {
					node := toJSON(iss)
					visited[iss.ID] = true
					for _, child := range childrenMap[iss.ID] {
						if !visited[child.ID] {
							node.Children = append(node.Children, buildNode(child))
						}
					}
					return node
				}
				rootNodes := make([]*issueJSON, 0, len(roots))
				for _, root := range roots {
					rootNodes = append(rootNodes, buildNode(root))
				}
				return writeJSON(cmd, rootNodes)
			}

			visited := make(map[string]bool)
			var renderNode func(node *types.Issue, prefix string, depth int)
			renderNode = func(node *types.Issue, prefix string, depth int) {
				visited[node.ID] = true
				children := childrenMap[node.ID]
				for i, child := range children {
					if visited[child.ID] || depth >= 10 {
						continue
					}
					isLast := (i == len(children)-1)
					branch := "├── "
					nextPrefix := prefix + "│   "
					if isLast {
						branch = "└── "
						nextPrefix = prefix + "    "
					}
					fmt.Fprintf(cmd.OutOrStdout(), "%s%s%s\n", prefix, branch, domain.FormatOneLiner(child, statusMap[child.ID]))
					renderNode(child, nextPrefix, depth+1)
				}
			}
			for _, root := range roots {
				fmt.Fprintln(cmd.OutOrStdout(), domain.FormatOneLiner(root, statusMap[root.ID]))
				renderNode(root, "  ", 1)
			}
			return nil
		},
	}

	cmd.Flags().BoolVarP(&allFlag, "all", "a", false, "Show all issues (including closed)")
	cmd.Flags().BoolVarP(&closedFlag, "closed", "c", false, "Show only closed issues")
	cmd.Flags().BoolVarP(&blockedFlag, "blocked", "b", false, "Show only blocked issues")
	cmd.Flags().BoolVarP(&treeFlag, "tree", "t", false, "Show hierarchical tree view")
	cmd.Flags().StringVar(&labelFilter, "label", "", "Filter by label")
	cmd.Flags().BoolVar(&jsonFlag, "json", false, "Output in JSON format")

	return cmd
}
