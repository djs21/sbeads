# bd CLI

## Purpose

Command-line interface and subcommand implementations for the `sbeads` / `bd` tool.

## Ownership

- CLI commands: `assign`, `block`/`unblock`, `claim`/`unclaim`, `close`/`reopen`, `comment`/`comments`, `context`, `create`, `delete` (aliases `del`, `rm`), `dep` (subcommands `add`, `list`, `rm`), `doctor`, `export`, `import` (alias `sync`), `init`, `install`, `label`, `list`, `prime`, `ready`, `recall`, `remember`/`forget`, `root`, `show`, `skill`, `uninstall`, `update`, and `version`
- Flag parsing and validation
- Repository-scoped database ancestor discovery for `.sbeads/sbeads.db`
- Shared JSON output layer (`output.go`: `issueJSON`, `writeJSON`, `issueToJSON`)
- Formatted console output, status badges, and CLI test helpers

## Local Contracts

- Structure follows Domain-Driven Vertical Slice Architecture (DD-VSA) where each command slice is an isolated file under cmd/bd/
- Strict source file ceiling: every source file and test file must stay under 400 LOC
- Commands initialize database and domain services via `AppContext` during `PersistentPreRunE`
- Database connections close in `PersistentPostRunE`
- Database location follows resolution precedence: explicit flag, `SBEADS_DB` / `SBEADS_DIR` environment variables, repository-scoped ancestor search for `.sbeads/` (never above the git root), falling back to `<mainRoot>/.sbeads/sbeads.db` at the main working tree root inside a repository (all git worktrees share it; a worktree-local `.sbeads/` overrides) or `<cwd>/.sbeads/sbeads.db` outside one
- Status badges follow canonical representations: `[O]` for OPEN, `[C]` for CLAIMED, `[B]` for BLOCKED, `[X]` for CLOSED
- Non-zero exit code returned on application errors
- Delete command refuses to remove an issue if active dependent issues exist or if it has hierarchical children, unless --force or --cascade is passed; cascade cleans dependency edges/labels/comments and recursively deletes all hierarchical descendants
- Create command determines issue prefix using flag --prefix, persisted `schema_meta.prefix` from `init`, environment variable SBEADS_PREFIX, or the main working tree folder name (a git worktree resolves to its main repository, so the prefix stays stable across worktrees)
- Create command accepts `--parent <issue-id>` to create a non-blocking hierarchical child with ID `<parent>.<n>` (max depth 3); it rejects `--parent` combined with `--prefix` and does not insert dependency edges
- `list --tree` nests by hierarchical parent (any issue type) first; non-hierarchical issues keep the legacy epic dependency fallback; a hierarchical child of a filtered-out parent becomes a root; children attached by hierarchy are not duplicated by the legacy fallback
- `show` prints `Parent:` and `Children:` hierarchy lines when present; shared JSON includes optional `parent_id` for hierarchical children
- Priority flags accept `0..4` (`P0` critical … `P4` backlog, default `2`); invalid values fail validation in `internal/domain`
- Every user-facing command supports `--json` with consistent fields (`create`, `update`, `list`, `ready`, `show`, `claim`, `unclaim`, `close`, `reopen`, `block`, `unblock`, `assign`, `delete`, `dep`, `export`, `import`, `init`, `install`, `uninstall`, `prime`, `remember`, `recall`, `forget`, `label`, `comment`, `comments`, `doctor`, `skill`); list/ready return arrays and single-issue commands return objects
- `install` and `uninstall` manage the binary: non-root target resolution scans absolute deduplicated `PATH` entries lexically under `$HOME` (excluding `$HOME`), preferring `~/.local/bin`, then `~/bin`, then remaining `PATH` order, first existing writable directory; missing conventional `~/.local/bin`/`~/bin` listed on `PATH` are created; root and non-root fallback target `/usr/local/bin/sbeads`. Root check (`must run as root (use sudo)`) applies only when the resolved target is `/usr/local/bin/sbeads`. Atomic temp+rename copy (0755), same-file no-op, `install --update` validates ELF candidate (regular file, ≥1024 bytes, `0x7fELF`) and rejects self-copy via `os.SameFile`; `uninstall` mirrors resolution, reports sudo requirement if only a system binary exists, removes only the binary, and preserves `.sbeads/` data and `~/.agents/skills/sbeads`. Both are exempt from `PersistentPreRunE` DB initialization (matched via `cmd.CommandPath()`, never `cmd.Name()` which collides with `skill install`). `installTargetPath`, `systemInstallPath`, and `getuid` are package variables overridable by tests
- `init` is idempotent: creates workspace/auth key, persists prefix, applies `.gitignore` + `AGENTS.md` onboarding, and triggers skill sync
- Skill sync runs lazily only on `init`, `skill install`, and `skill status` — never in `PersistentPreRunE`; user-modified copies are preserved with a one-line stderr notice unless `--force`
- `doctor` checks auth.key permissions, HMAC signatures, schema version/skew, orphan dependencies, malformed/orphaned hierarchical IDs, JSONL export drift, and skill sync status; exits non-zero on failures; `--fix` performs safe repairs (sign legacy rows, chmod auth.key, rewrite drifted export) but never invents hierarchy parents or rewrites IDs; `doctor` opens skewed databases so it can report the skew itself
- `prime` prints counts, top ready issues, project memories, and workflow hints (`--limit`, `--json`)
- `label add/rm/list`, `comment add`, and `comments` operate via backend storage; `create`/`update` accept repeatable `--label`; `list`/`ready` accept `--label`; `show` displays labels and comment count
- Mutation commands (update, reopen, block, unblock, assign) re-compute HMAC-SHA256 signatures to guarantee database integrity
- Root command invocation without arguments dynamically renders complete Cobra help with all registered subcommands

## Work Guidance

- Use Cobra command definitions with `SilenceUsage: true` and `SilenceErrors: true`
- Delegate business validation to `internal/domain` rather than handling state changes in CLI commands
- Keep output formats predictable for machine parsing by AI agents
- Keep every command slice and test file under 400 LOC; place shared helpers in small dedicated files (`output.go`, `skill.go`)

## Verification

- Run test suite: `go test ./cmd/bd/...`

## Child DOX Index

(No child DOX files)
