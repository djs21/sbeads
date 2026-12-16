# Domain Logic

## Purpose

Business logic, issue lifecycle transitions, dependency graph resolution, and domain error definitions.

## Ownership

- `ServiceDomain`, `IssueDomain`, and `DependencyDomain` services
- Status computation rules (`CLOSED`, `BLOCKED`, `CLAIMED`, `OPEN`)
- Issue claim and unclaim validation
- Issue deletion safety validation and cascade handling
- Project prefix resolution and sanitization (`DetectProjectPrefix`, `CleanPrefix`)
- Git repository root discovery (`FindGitRoot`) and main working tree resolution for worktrees (`MainWorktreeRoot`), shared by prefix resolution, `.gitignore` protection, `AGENTS.md` onboarding, and CLI database discovery
- Dependency cycle detection and blocking rules
- Issue priority validation (`0..4`, default `2`, `ErrInvalidPriority`)
- Domain errors (`ErrIssueNotFound`, `ErrInvalidPriority`, `ErrCircularDependency`, `ErrSelfDependency`, `ErrParentNotClosed`, `ErrIssueAlreadyClaimed`, `ErrIssueAlreadyClosed`)

## Local Contracts

- Status calculation precedence:
  1. `CLOSED` when `IsClosed != 0`
  2. `BLOCKED` when `IsBlocked != 0` or any prerequisite parent issue is not closed
  3. `CLAIMED` when `IsClaimed != 0`
  4. `OPEN` when unblocked and unclaimed
- Direct circular dependencies and transitive cycles are rejected on creation
- Issues cannot depend on themselves (`ErrSelfDependency`)
- Issues must exist in storage before dependencies can be created
- Deleting an issue with active dependents requires explicit cascade
- Project prefix resolves to active git root directory name or fallback "sbeads"
- Issue creation sizes the hash length from `Storage.CountIssues()` via `types.HashLengthForCount`
- Priorities must be within `types.PriorityMin..PriorityMax` (`0..4`) on create and update

## Work Guidance

- Enforce all business rules within domain services before invoking backend storage
- Maintain clear domain error types for programmatic evaluation by callers

## Verification

- Run test suite: `go test ./internal/domain/...`

## Child DOX Index

(No child DOX files)
