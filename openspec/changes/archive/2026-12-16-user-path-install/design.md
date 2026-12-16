## Context

`cmd/bd/install.go` currently hard-codes `/usr/local/bin/sbeads` and rejects non-root execution before any filesystem work. Many developer setups place user binaries in `$HOME/.local/bin` or `$HOME/bin` and include them in `PATH`. The install command should take advantage of those directories while keeping the privileged system fallback available for root installs.

## Goals / Non-Goals

**Goals:**
- Automatically discover a writable `PATH` directory under `$HOME` for non-root installs and uninstalls.
- Prefer conventional user binary directories (`$HOME/.local/bin`, then `$HOME/bin`) over other `PATH` entries under `$HOME`.
- Keep `/usr/local/bin/sbeads` as the root-only fallback when no user-local candidate exists or when running as root.
- Preserve all existing safety properties: atomic temp+rename copy, same-file no-op, ELF validation on `--update`, `--json` output, no workspace side effects.
- Keep resolution testable via injectable `HOME`/`PATH` environment plus package overrides for target path and UID.

**Non-Goals:**
- No new `--dir`/`--prefix` flags for choosing an arbitrary target.
- No scanning for or editing shell rc files to add directories to `PATH`; if no writable `$HOME` `PATH` entry exists, installation falls back to the root path and reports the root requirement.
- No changes to `skill install` or workspace initialization.

## Decisions

### Decision 1: Target resolution algorithm
- **Choice**:
  1. If a test override (`installTargetPath`) is set, use it.
  2. If effective UID is 0, return `/usr/local/bin/sbeads`.
  3. Otherwise collect absolute, deduplicated `PATH` entries lexically inside `$HOME` (excluding `$HOME` itself), ordered with `$HOME/.local/bin` and `$HOME/bin` first when present, then remaining entries in `PATH` order.
  4. Pick the first directory that exists and is writable (probe with a temporary file), creating `$HOME/.local/bin` or `$HOME/bin` if listed in `PATH` and missing.
  5. If none qualifies, return `/usr/local/bin/sbeads`; the existing root check then fails for non-root with `must run as root (use sudo)`.
- **Rationale**: Avoids surprising installs into tool-specific directories such as `~/.bun/bin` or `~/.nvm/.../bin` when conventional directories are available, while still honoring any writable `$HOME` entry on `PATH` as a fallback. Lexical containment is sufficient because `PATH` is trusted user configuration; symlinked targets like `~/.local/bin -> ~/repo/...` remain valid.

### Decision 2: Root check becomes target-dependent
- **Choice**: Replace unconditional `requireRoot()` with `requireRootIfSystem(target)`: fail with `must run as root (use sudo)` only when the resolved target equals `/usr/local/bin/sbeads` and UID != 0. User-local targets require no root.
- **Rationale**: Removing root friction is the point of the change; system paths remain protected.

### Decision 3: Uninstall mirrors resolution and detects system-only installs
- **Choice**: `uninstall` resolves the same way as `install`. For non-root users, if the resolved user target is absent but `/usr/local/bin/sbeads` exists, return an error containing `must run as root (use sudo)` instead of silently reporting "not found". Absent targets remain a successful no-op when no system binary exists.
- **Rationale**: Handles both install styles predictably and points users to `sudo` when needed.

### Decision 4: Keep helpers small and testable
- **Choice**: Put resolution helpers (`resolveInstallTarget`, `userPathDir`, `isWithinHome`, `isWritableDir`) in `cmd/bd/install.go` and split new tests into `cmd/bd/install_path_test.go` to respect the 400 LOC ceiling. Make `systemInstallPath` a package variable alongside `installTargetPath` and `getuid` so tests never touch `/usr/local/bin`.
- **Rationale**: Keeps production file under the ceiling and allows full command-level testing with temporary `HOME`/`PATH`.

## Risks / Trade-offs

- [First-run PATH has no `$HOME` entry] → Fallback to `/usr/local/bin/sbeads` yields the existing root error; documentation tells users to add `~/.local/bin` to `PATH`.
- [Directory listed in `PATH` but missing] → Conventional `~/.local/bin`/`~/bin` are created; arbitrary missing entries are skipped to avoid creating tool directories.
- [Symlinked user path outside `$HOME`] → Accepted because it appears on the user's `PATH`; containment is checked lexically on the `PATH` entry.
- [Root runs install] → Always targets `/usr/local/bin/sbeads` to avoid root-owned files in a user directory.
