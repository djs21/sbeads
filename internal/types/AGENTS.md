# Core Types

## Purpose

Data models, constants, and ID generation utilities for sbeads.

## Ownership

- Data structures: `Issue`, `Dependency`, `Memory`, and `Comment`
- Priority constants (`PriorityMin = 0`, `PriorityMax = 4`, `PriorityDefault = 2`)
- Adaptive Base36 identifier generation (`GenerateID`, `GenerateIDWithPrefix`, `GenerateShortHashWithLength`, `HashLengthForCount`, `NextRetryLength`, `ClampHashLength`)
- Hierarchical ID helpers (`hierarchy.go`: `MaxHierarchyDepth=3`, `ChildID`, `ParentID`, `HierarchyDepth`, `IsMalformedHierarchyID`, `NextChildNumber`)
- Shared character sets and formatting constants

## Local Contracts

- Root identifiers follow the format `<prefix>-<hash>`, where `<prefix>` defaults to `sbeads` and `<hash>` is a Base36 string from `0123456789abcdefghijklmnopqrstuvwxyz` whose length adapts to issue count (3 chars <500 issues, then 4/5/6/7/8 at 500/10k/200k/4M/80M; bounded by `MinHashLength=3` and `MaxHashLength=8`)
- Hierarchical child identifiers follow `<parent-id>.<n>` with positive decimal `n` without leading zeros, max 3 segments below root; root IDs never contain dots; grandchild suffixes do not affect direct-child allocation
- `Issue`, `Dependency`, `Memory`, and `Comment` structs remain plain Go structures with standard types and `time.Time`
- Status fields use integer flags (`IsBlocked`, `IsClosed`, `IsClaimed`)

## Work Guidance

- Keep types minimal and free from external dependencies outside standard library
- Maintain compatibility with database columns in `backend`

## Verification

- Run test suite: `go test ./internal/types/...`

## Child DOX Index

(No child DOX files)
