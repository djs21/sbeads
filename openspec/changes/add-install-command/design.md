## Context

`sbeads` is a single static Go binary with no daemon, config file, or service. Users currently install it by building with `./build.sh` or `go install ./cmd/bd` and manually moving the binary to a directory on `PATH`. The sibling project `firepro` provides a proven operator UX: `install`, `install --update`, and `uninstall`, with a root check, same-file detection, atomic temp-file-plus-rename replacement (safe while the installed binary is executing), and pre-flight ELF validation for updates.

`sbeads` already has a `skill install` subcommand for syncing the bundled agent skill. The new top-level `install` command is reserved for system binary deployment and must not be confused with, or invoke, skill installation.

## Goals / Non-Goals

**Goals:**
- Provide `sbeads install [--update]` and `sbeads uninstall` with the same safety properties as `firepro` where they apply: root enforcement, atomic binary placement to `/usr/local/bin/sbeads` with mode `0755`, skip when the target is already the same file, and ELF validation plus same-file rejection for `--update`.
- Keep install/uninstall free of workspace side effects: they must not open/create the database, touch `.sbeads/`, inject `AGENTS.md`, modify `.gitignore`, or sync the bundled skill.
- Support `--json` output consistent with the shared CLI JSON layer.
- Keep the implementation testable without root or `/usr/local/bin` writes by isolating copy/validation helpers and making the install target and UID check injectable within package `main`.
- Stay under the 400 LOC ceiling per source/test file.

**Non-Goals:**
- No systemd unit, no config file scaffolding, no `systemctl` calls, and no service start/stop/restart (there is no daemon to manage).
- No `update [path]` command separate from `install --update`; the candidate is always the invoked executable.
- No remote fetch, version check, signature verification, or rollback beyond atomic replace.
- No `/usr/local/bin/bd` alias or shell completion installation.
- No changes to workspace data, database schema, HMAC keys, JSONL exports, or `sbeads skill install`.

## Decisions

### Decision 1: Mirror firepro's command surface minus systemd
- **Choice**: Add `sbeads install [--update]` and `sbeads uninstall`, installing/removing `/usr/local/bin/sbeads`.
- **Rationale**: Matches the operator-facing contract users already know from `firepro`. Firepro's install also writes `/etc/firepro/firepro.conf` and `/etc/systemd/system/firepro.service`; `sbeads` has neither a config file nor a service, so those steps are intentionally omitted rather than invented.
- **Alternative**: Only `install`, without `uninstall`. Rejected because leaving no cleanup path is worse and firepro exposes the pair.

### Decision 2: `uninstall` removes the installed binary only
- **Choice**: `sbeads uninstall` checks root, removes `/usr/local/bin/sbeads`, and preserves workspace `.sbeads/` data and `~/.agents/skills/sbeads`.
- **Rationale**: Firepro's `uninstall` removes the service registration while preserving config and binary; the sbeads analogue of "what install created" is the binary. Workspace databases and keys are user data and must never be deleted by an installer.
- **Alternative**: Remove `/usr/local/bin/bd` too or delete `.sbeads/`. Rejected as surprising and destructive.

### Decision 3: Atomic copy and same-file skip
- **Choice**: Copy via `os.CreateTemp` in the destination directory, `Sync`, `Chmod(0755)`, `Close`, then `os.Rename`; if source and destination are already `os.SameFile`, return success without writing. Return a typed outcome (`installed`, `updated`, `unchanged`, `uninstalled`) for text/JSON reporting.
- **Rationale**: Mirrors `firepro`'s `copyFileAtomic`, avoids `ETXTBSY` when the installed binary is running, and keeps repeated installs idempotent.

### Decision 4: ELF validation only on `--update`
- **Choice**: Add `validateELFBinary(path)` checking regular file, minimum 1024 bytes, and `0x7fELF` magic; call it in the `--update` path before copying, and reject when the candidate resolves to the same file as the installed target. Fresh `install` does not validate.
- **Rationale**: Same contract as `firepro install --update`. Fresh install places the just-built executable; `--update` is where a mis-staged candidate could corrupt a working install.
- **Alternative**: Always validate. Rejected to preserve parity with firepro and keep first-install behavior permissive for local builds/scripts.

### Decision 5: Root check and testability
- **Choice**: Check UID with an injectable package variable (`getuid = os.Getuid`) and injectable target path (`installTarget`, `uninstallTarget` or shared `installPath = "/usr/local/bin/sbeads"`). Non-root exits with error message `must run as root (use sudo)`.
- **Rationale**: Mirrors firepro's UX while allowing unit tests to drive the full flow against `t.TempDir()` without root or touching system paths.

### Decision 6: Exempt install commands from database initialization
- **Choice**: In `NewRootCmd`'s `PersistentPreRunE`, return early for `install` and `uninstall` (alongside `version`/`help`), so they never resolve a DB path, run schema migrations, or trigger `.gitignore`/`AGENTS.md` onboarding.
- **Rationale**: A machine-wide binary install must work from any directory (including one without a git repo) and must not create stray `.sbeads/` state. `PersistentPostRunE` already tolerates a nil context.

### Decision 7: JSON output
- **Choice**: Commands accept `--json` and emit through the existing `writeJSON` helper with fields such as `status`, `target`, and `version`.
- **Rationale**: Consistent with `init`, `doctor`, and every other command; scripts can parse install results without scraping text.

## Risks / Trade-offs

- [Installing over a running binary] → Temp-file-plus-rename replaces the directory entry atomically, so running processes keep the old inode and no `ETXTBSY` occurs.
- [Target directory missing or unwritable] → `MkdirAll` creates `/usr/local/bin` if missing; permission failures return an error and exit non-zero without leaving temp files.
- [Non-root execution in containers or CI] → Root check blocks; tests inject the UID getter and target path, and `go install`/manual copy remain available for non-root setups.
- [Uninstall removing a binary that users expected to keep] → Documented explicitly; workspace data and skills remain untouched.
- [Future `update` command divergence] → Keep `validateELFBinary` as one shared helper in package `main` so any later `update` slice reuses it.

## Migration Plan

No data migration. Existing installations using manual copies can switch to `sudo sbeads install` or `sudo sbeads install --update`. Rollback is simply running `sudo sbeads uninstall` and restoring the previous binary; workspace data is unaffected.
