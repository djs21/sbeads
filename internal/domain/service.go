package domain

import (
	"fmt"

	"sbeads/backend"
	"sbeads/internal/types"
)

// GenerateID generates a unique ID
func GenerateID() string {
	return types.GenerateID()
}

// ServiceDomain combines all domain logic
type ServiceDomain struct {
	storage    *backend.StorageImpl
	issue      *IssueDomain
	dependency *DependencyDomain
}

// NewServiceDomain creates a new service domain
func NewServiceDomain(storage *backend.StorageImpl) *ServiceDomain {
	return &ServiceDomain{
		storage:    storage,
		issue:      NewIssueDomain(storage),
		dependency: NewDependencyDomain(storage),
	}
}

// Create creates a new issue
func (s *ServiceDomain) Create(title, issueType string, priority int, description string, blocked int) (*types.Issue, error) {
	return s.CreateWithPrefix("sbeads", title, issueType, priority, description, blocked)
}

// CreateWithPrefix creates a new issue with a specified prefix
func (s *ServiceDomain) CreateWithPrefix(prefix, title, issueType string, priority int, description string, blocked int) (*types.Issue, error) {
	clean := CleanPrefix(prefix)
	count, err := s.storage.CountIssues()
	if err != nil {
		return nil, err
	}
	hashLen := types.HashLengthForCount(count)
	issue := &types.Issue{
		ID:          types.GenerateIDWithPrefixAndLength(clean, hashLen),
		Title:       title,
		IssueType:   issueType,
		Priority:    priority,
		Description: description,
		IsBlocked:   blocked,
		IsClosed:    0,
		IsClaimed:   0,
	}

	return s.issue.CreateIssue(issue)
}

// Close closes an issue
func (s *ServiceDomain) Close(id string) (*types.Issue, error) {
	return s.issue.CloseIssue(id)
}

// Reopen reopens a closed issue
func (s *ServiceDomain) Reopen(id string) (*types.Issue, error) {
	return s.issue.ReopenIssue(id)
}

// Ready returns all ready issues
func (s *ServiceDomain) Ready() ([]types.Issue, error) {
	return s.issue.ReadyIssues()
}

// Claim claims an issue
func (s *ServiceDomain) Claim(id string, assignee string, agent string) (*types.Issue, error) {
	return s.issue.ClaimIssue(id, assignee, agent)
}

// Unclaim releases a claimed issue
func (s *ServiceDomain) Unclaim(id string) (*types.Issue, error) {
	return s.issue.Unclaim(id)
}

// AddDependency adds a dependency
func (s *ServiceDomain) AddDependency(childID, parentID string) error {
	return s.dependency.AddDependency(childID, parentID)
}

// GetDependencies returns dependencies for an issue
func (s *ServiceDomain) GetDependencies(issueID string) ([]string, error) {
	return s.dependency.GetDependencies(issueID)
}

// GetDependents returns child issue IDs that depend on parentID
func (s *ServiceDomain) GetDependents(parentID string) ([]string, error) {
	return s.dependency.GetDependents(parentID)
}

// GetDependencyEdges returns blockers and dependents for an issue
func (s *ServiceDomain) GetDependencyEdges(issueID string) (*backend.DependencyEdges, error) {
	return s.dependency.GetDependencyEdges(issueID)
}

// Delete deletes an issue by ID
func (s *ServiceDomain) Delete(id string, cascade bool) error {
	return s.issue.DeleteIssue(id, cascade)
}

// RemoveDependency removes a dependency relationship
func (s *ServiceDomain) RemoveDependency(childID, parentID string) error {
	return s.dependency.RemoveDependency(childID, parentID)
}

// Update updates an issue with new field values
func (s *ServiceDomain) Update(id string, title, issueType, description *string, priority, blocked *int) (*types.Issue, error) {
	return s.issue.UpdateIssue(id, title, issueType, description, priority, blocked)
}

// CreateWithParent creates a hierarchical child under an existing parent issue.
func (s *ServiceDomain) CreateWithParent(parentID, title, issueType string, priority int, description string, blocked int) (*types.Issue, error) {
	parent, err := s.storage.GetIssue(parentID)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrParentNotFound, parentID)
	}
	if types.IsMalformedHierarchyID(parent.ID) {
		return nil, ErrMaxHierarchyDepth
	}
	if types.HierarchyDepth(parent.ID) >= types.MaxHierarchyDepth {
		return nil, ErrMaxHierarchyDepth
	}
	if title == "" {
		return nil, ErrEmptyTitle
	}
	if priority < types.PriorityMin || priority > types.PriorityMax {
		return nil, ErrInvalidPriority
	}
	issue := &types.Issue{
		Title:       title,
		IssueType:   issueType,
		Priority:    priority,
		Description: description,
		IsBlocked:   blocked,
		IsClosed:    0,
		IsClaimed:   0,
	}
	if err := s.storage.CreateChildIssue(parent.ID, issue); err != nil {
		return nil, err
	}
	return issue, nil
}
