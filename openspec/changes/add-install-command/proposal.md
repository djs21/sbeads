## Why

`sbeads` currently has no built-in way to install itself as a system command: users must manually copy the binary or run `go install`/`build.sh` and move it to `/usr/local/bin`. The sibling `firepro` project already offers a safe `install` / `install --update` / `uninstall` workflow with root checks, idempotent binary placement, and pre-flight ELF validation; `sbeads` should provide the same operational ergonomics for its single static binary.

## What Changes

- Add top-level `sbeads install` that atomically installs the running executable to `/usr/local/bin/sbeads` (0644 → 0755, temp file + rename), skipping when the target is already the same file.
- Add `sbeads install --update` that validates the candidate binary (regular file, minimum 1024 bytes, ELF magic bytes) and rejects replacing the active target with itself before atomically replacing the installed binary. There is no systemd restart because `sbeads` is not a daemon.
- Add `sbeads uninstall` that removes `/usr/local/bin/sbeads` while preserving all workspace data (`.sbeads/`, databases, auth keys, JSONL exports, and installed skills).
- Require root for `install` and `uninstall`, failing with `error: must run as root (use sudo)` and exit code 1 when UID != 0.
- Support `--json` output for install/uninstall results, consistent with the rest of the CLI.
- Keep install helpers testable through small package-level functions with injectable target paths so tests never touch `/usr/local/bin`.

## Capabilities

### New Capabilities

- `install-command`: `sbeads install [--update]`, `--json` output, root enforcement, atomic binary installation/replacement, candidate-binary validation, idempotent no-op, and `sbeads uninstall` removing only the installed binary.

### Modified Capabilities

### Impact

- New `cmd/bd/install.go` (and small shared helper file if needed to stay under the 400 LOC ceiling) plus `cmd/bd/install_test.go`.
- `cmd/bd/root.go`: register `install` and `uninstall` commands.
- `README.md`, `cmd/bd/AGENTS.md`, and `AGENTS.md`: document installation workflow, root requirement, and non-goals (no systemd unit, no config file, no service lifecycle).
- No storage/schema changes; no impact on existing workspace data or the bundled skill sync flow.
