package domain

import "errors"

var (
	// Issue errors
	ErrEmptyTitle      = errors.New("empty title")
	ErrInvalidPriority = errors.New("priority must be between 0 and 4")
	ErrClosedBlocked   = errors.New("cannot create closed issue as blocked")
	ErrAlreadyClosed   = errors.New("issue already closed")
	ErrAlreadyClaimed  = errors.New("issue already claimed")
	ErrEmptyID         = errors.New("id cannot be empty")
	ErrNotClaimed      = errors.New("issue is not claimed")
	ErrInvalidBlocked  = errors.New("blocked state must be 0 or 1")
	ErrNotClosed       = errors.New("issue is not closed")

	// Dependency errors
	ErrSelfDependency     = errors.New("cannot depend on self")
	ErrDependencyExists   = errors.New("dependency already exists")
	ErrDependencyNotFound = errors.New("dependency not found")
)

var (
	// Hierarchy errors
	ErrMaxHierarchyDepth = errors.New("maximum hierarchy depth exceeded")
	ErrParentNotFound    = errors.New("parent issue not found")
	ErrParentPrefix      = errors.New("cannot combine --parent with --prefix")
)
