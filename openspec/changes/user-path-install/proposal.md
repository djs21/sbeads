## Why

The initial `sbeads install` command always writes to `/usr/local/bin/sbeads`, forcing root even for developers who keep user-local binaries on `PATH` (for example `~/.local/bin` or `~/bin`). Users already have writable directories on `PATH` under their home directory; install and uninstall should use them automatically and reserve root for the system-wide fallback.

## What Changes

- Resolve the install target dynamically:
  - Non-root users: scan `PATH` for entries located under `$HOME` and pick a writable directory, preferring `$HOME/.local/bin`, then `$HOME/bin`, then the first writable `PATH` entry under `$HOME`.
  - Root users: always target `/usr/local/bin/sbeads`.
  - Non-root with no usable `$HOME` `PATH` directory: fall back to `/usr/local/bin/sbeads`, which then fails with `must run as root (use sudo)`.
- `install` no longer requires root when the resolved target is a user-local `PATH` directory; root is required only for the system fallback `/usr/local/bin/sbeads`.
- `uninstall` uses the same target resolution so a non-root install can be uninstalled without root; if only a system binary exists while running non-root, uninstall reports that root (`sudo`) is required.
- Keep atomic copy, same-file no-op, ELF validation on `--update`, `--json` output, and no workspace side effects unchanged.
- Update README, AGENTS docs, bundled skill, and tests for target resolution.

## Capabilities

### New Capabilities

### Modified Capabilities

- `install-command`: target resolution now prefers writable `PATH` directories under `$HOME`, root check applies only to the `/usr/local/bin/sbeads` fallback, and uninstall mirrors resolution with a root hint when only the system binary exists.

## Impact

- `cmd/bd/install.go`: target resolution helpers and conditional root enforcement.
- `cmd/bd/install_test.go` and new `cmd/bd/install_path_test.go`: coverage for precedence, fallback, no-root user install/uninstall, and system root checks.
- `README.md`, `AGENTS.md`, `cmd/bd/AGENTS.md`, `skills/sbeads/SKILL.md`: document resolution rules.
- No storage/schema/sync changes.
