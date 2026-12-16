# Domain Logic

## Purpose

Business logic, issue lifecycle transitions, dependency graph resolution, and domain error definitions.

## Ownership

- `ServiceDomain`, `IssueDomain`, and `DependencyDomain` services
- Status computation rules (`CLOSED`, `BLOCKED`, `CLAIMED`, `OPEN`)
- Issue claim and unclaim validation
- Issue deletion safety validation and cascade handling (dependency edges and hierarchical descendants)
- Hierarchical child creation (`CreateWithParent`) with parent existence, max depth 3, and non-blocking semantics
- Project prefix resolution and sanitization (`DetectProjectPrefix`, `CleanPrefix`)
- Git repository root discovery (`FindGitRoot`) and main working tree resolution for worktrees (`MainWorktreeRoot`), shared by prefix resolution, `.gitignore` protection, `AGENTS.md` onboarding, and CLI database discovery
- Dependency cycle detection and blocking rules
- Issue priority validation (`0..4`, default `2`, `ErrInvalidPriority`)
- Domain errors (`ErrIssueNotFound`, `ErrInvalidPriority`, `ErrCircularDependency`, `ErrSelfDependency`, `ErrParentNotClosed`, `ErrIssueAlreadyClaimed`, `ErrIssueAlreadyClosed`, `ErrMaxHierarchyDepth`, `ErrParentNotFound`, `ErrParentPrefix`)

## Local Contracts

- Status calculation precedence:
  1. `CLOSED` when `IsClosed != 0`
  2. `BLOCKED` when `IsBlocked != 0` or any prerequisite parent issue is not closed
  3. `CLAIMED` when `IsClaimed != 0`
  4. `OPEN` when unblocked and unclaimed
- Direct circular dependencies and transitive cycles are rejected on creation
- Issues cannot depend on themselves (`ErrSelfDependency`)
- Issues must exist in storage before dependencies can be created
- Deleting an issue with active dependents requires explicit cascade; deleting an issue with hierarchical children also requires cascade, which removes all descendants
- Project prefix resolves to active git root directory name or fallback "sbeads"
- Issue creation sizes the hash length from `Storage.CountIssues()` via `types.HashLengthForCount`
- `CreateWithParent` requires an existing parent, rejects parents at depth 3 with `ErrMaxHierarchyDepth`, delegates `<parent>.<n>` allocation to storage, and never inserts a dependency edge; `--parent` with `--prefix` fails with `ErrParentPrefix`
- Priorities must be within `types.PriorityMin..PriorityMax` (`0..4`) on create and update

## Work Guidance

- Enforce all business rules within domain services before invoking backend storage
- Maintain clear domain error types for programmatic evaluation by callers

## Verification

- Run test suite: `go test ./internal/domain/...`

## Child DOX Index

(No child DOX files)
