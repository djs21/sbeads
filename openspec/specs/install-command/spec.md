# install-command Specification

## Purpose
TBD - created by archiving change add-install-command. Update Purpose after archive.
## Requirements
### Requirement: Root check for install and uninstall
`sbeads install` (including `--update`) and `sbeads uninstall` SHALL require root only when the resolved target is the system fallback `/usr/local/bin/sbeads`. When the effective UID is not 0 and the resolved target is `/usr/local/bin/sbeads`, the command SHALL fail before making filesystem changes with an error containing `must run as root (use sudo)` and exit code 1. When the resolved target is a writable directory under `$HOME`, non-root execution SHALL proceed without a root error.

#### Scenario: Non-root install with user PATH directory
- **WHEN** `sbeads install` runs as a non-root user and a writable `$HOME` `PATH` directory exists
- **THEN** the binary is installed there without root and no root error is shown

#### Scenario: Non-root install
- **WHEN** `sbeads install` runs as a non-root user and no writable `$HOME` `PATH` directory exists
- **THEN** it resolves to `/usr/local/bin/sbeads`, exits with code 1, reports `must run as root (use sudo)`, and does not create or modify `/usr/local/bin/sbeads`

#### Scenario: Non-root uninstall
- **WHEN** `sbeads uninstall` runs as a non-root user, no user target exists, and `/usr/local/bin/sbeads` exists
- **THEN** it exits with code 1, reports `must run as root (use sudo)`, and does not remove `/usr/local/bin/sbeads`

#### Scenario: Non-root uninstall of user binary
- **WHEN** `sbeads uninstall` runs as a non-root user and the resolved `$HOME` `PATH` target exists
- **THEN** it removes that binary without requiring root

### Requirement: Atomic binary installation
`sbeads install` SHALL copy the running executable to the resolved target path (a writable `PATH` directory under `$HOME`, or `/usr/local/bin/sbeads` for root or fallback) by writing a temporary file in the destination directory, syncing it, setting permissions to `0755`, and renaming it over the destination. The result SHALL NOT depend on the destination being unused at the time of replacement.

#### Scenario: Fresh install
- **WHEN** the resolved target does not exist
- **THEN** the running executable is installed at the resolved target with mode `0755` and the command exits successfully

#### Scenario: Atomic replacement of a running binary
- **WHEN** the resolved target exists and is currently executing or open
- **THEN** the replacement succeeds via temp file plus rename without `ETXTBSY`, and the previous open handle continues to read the old content while the path resolves to the new content

#### Scenario: Target directory created when missing
- **WHEN** the parent directory of the resolved target does not exist
- **THEN** it is created with mode `0755` before the atomic rename

### Requirement: Idempotent install and same-file skip
`sbeads install` SHALL treat an already-installed identical file as a successful no-op, detected via `os.SameFile` on source and destination, and SHALL report the outcome (`installed`, `updated`, or `unchanged`) in both text and JSON modes.

#### Scenario: Reinstall from the installed binary
- **WHEN** `sbeads install` is invoked from the same file that already exists at `/usr/local/bin/sbeads`
- **THEN** no copy occurs, the file is unchanged, the command exits 0, and the reported status is `unchanged`

#### Scenario: Double install is idempotent
- **WHEN** `sbeads install` runs twice consecutively from the same source
- **THEN** the second run leaves `/usr/local/bin/sbeads` identical to the first result and exits 0

#### Scenario: Failure cleanup
- **WHEN** copying fails partway through (for example, unreadable source)
- **THEN** no temporary file is left behind in the destination directory and the command exits non-zero

### Requirement: Update validation
`sbeads install --update` SHALL validate the candidate executable before replacing the resolved target: it MUST be a regular file, at least 1024 bytes, and start with ELF magic bytes `0x7f 0x45 0x4c 0x46`. It SHALL also reject a candidate that resolves to the same file as the installed target (`os.SameFile`) with `error: new binary cannot be the same as the active target binary`.

#### Scenario: Valid candidate accepted
- **WHEN** `sbeads install --update` runs from a regular ELF executable of at least 1024 bytes that differs from the installed target
- **THEN** validation passes and the binary is atomically replaced with status `updated`

#### Scenario: Non-ELF candidate rejected
- **WHEN** the candidate executable is not a regular file, is smaller than 1024 bytes, or does not begin with `0x7fELF`
- **THEN** the command exits non-zero with an error beginning `invalid candidate binary:`, and the installed binary is left untouched

#### Scenario: Same-file candidate rejected
- **WHEN** the candidate resolves to the same device and inode as the resolved installed target
- **THEN** the command exits non-zero with `new binary cannot be the same as the active target binary` and does not replace the installed binary

#### Scenario: Single validation implementation
- **WHEN** candidate validation is needed by install-time update logic
- **THEN** it SHALL go through one shared `validateELFBinary` helper in package `main` rather than duplicated inline checks

### Requirement: Uninstall removes only the installed binary
`sbeads uninstall` SHALL remove the resolved target binary and SHALL NOT remove or modify workspace data (`.sbeads/` directories, databases, `auth.key`, JSONL exports) or the installed agent skill at `~/.agents/skills/sbeads`. Removing an already-absent target SHALL succeed as a no-op when no system-wide binary requires root.

#### Scenario: Successful uninstall
- **WHEN** the resolved target exists and is writable by the effective user
- **THEN** it is removed, the command exits 0, and reported status is `uninstalled`

#### Scenario: Data preserved
- **WHEN** uninstall completes in a workspace containing `.sbeads/sbeads.db`, `.sbeads/auth.key`, and `~/.agents/skills/sbeads/SKILL.md`
- **THEN** all of those paths still exist and are unchanged

#### Scenario: Already absent
- **WHEN** the resolved target does not exist and no root-only system binary exists
- **THEN** the command exits 0 and reports no error

### Requirement: Install commands have no workspace side effects
`sbeads install`, `sbeads install --update`, and `sbeads uninstall` SHALL NOT open or create a database, run schema migrations, modify `.gitignore`, modify `AGENTS.md`, or trigger bundled skill sync.

#### Scenario: Install outside a repository
- **WHEN** `sbeads install` or `sbeads uninstall` runs from a directory that is not a git repository and has no `.sbeads/`
- **THEN** the command completes without creating `.sbeads/`, `sbeads.db`, `.gitignore`, or `AGENTS.md`

### Requirement: JSON output for install commands
`install` and `uninstall` SHALL support `--json`, emitting a single JSON object containing at least `status`, `target`, and `version` fields, and SHALL NOT emit human-readable progress lines to stdout in JSON mode.

#### Scenario: JSON install result
- **WHEN** `sbeads install --json` succeeds
- **THEN** stdout is valid JSON with `status` (`installed`, `updated`, or `unchanged`), `target` equal to the resolved install target, and the current binary version

#### Scenario: JSON uninstall result
- **WHEN** `sbeads uninstall --json` succeeds
- **THEN** stdout is valid JSON with `status: "uninstalled"` and `target` equal to the resolved install target

### Requirement: Error reporting
All install/uninstall failures SHALL return a non-zero exit code and print an actionable error message to stderr; no partially written binary or orphaned temporary file SHALL remain after a failure.

#### Scenario: Copy failure
- **WHEN** the executable cannot be read or the destination cannot be written
- **THEN** the command exits non-zero, prints the failure reason, and leaves any pre-existing installed binary intact

### Requirement: User PATH target resolution
For non-root invocations, `install` and `uninstall` SHALL resolve the target binary by scanning `PATH` for absolute, deduplicated entries lexically inside `$HOME` (excluding `$HOME` itself), preferring `$HOME/.local/bin` then `$HOME/bin` when present, then remaining entries in `PATH` order, and selecting the first existing writable directory. Conventional `$HOME/.local/bin` or `$HOME/bin` entries listed on `PATH` MAY be created if missing. If no writable directory under `$HOME` is found, the target SHALL fall back to `/usr/local/bin/sbeads`. Root invocations SHALL always resolve to `/usr/local/bin/sbeads`.

#### Scenario: Prefer ~/.local/bin
- **GIVEN** `PATH` contains `$HOME/bin` and `$HOME/.local/bin`, both writable
- **WHEN** a non-root user runs `sbeads install`
- **THEN** the target is `$HOME/.local/bin/sbeads`

#### Scenario: Prefer ~/bin over other home PATH entries
- **GIVEN** `PATH` contains `$HOME/.bun/bin` then `$HOME/bin`, but not `$HOME/.local/bin`
- **WHEN** a non-root user runs `sbeads install`
- **THEN** the target is `$HOME/bin/sbeads`

#### Scenario: Fall back to other writable home PATH entry
- **GIVEN** `PATH` contains only `$HOME/custom/bin` under `$HOME` and it is writable
- **WHEN** a non-root user runs `sbeads install`
- **THEN** the target is `$HOME/custom/bin/sbeads`

#### Scenario: Entries outside HOME are ignored
- **GIVEN** `PATH` contains only `/usr/bin` and `/usr/local/bin`, which are not under `$HOME`
- **WHEN** a non-root user runs `sbeads install`
- **THEN** the resolved target falls back to `/usr/local/bin/sbeads`

#### Scenario: Root always targets the system path
- **GIVEN** `PATH` contains writable `$HOME/.local/bin`
- **WHEN** a root user runs `sbeads install`
- **THEN** the target is `/usr/local/bin/sbeads`

