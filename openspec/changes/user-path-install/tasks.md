## 1. Target Resolution Implementation (Epic: `sbeads-fff`, Bead: `sbeads-mcy`)

- [x] 1.1 Update `cmd/bd/install.go` with target resolution: `installTargetPath` override, `systemInstallPath` default `/usr/local/bin/sbeads`, root always system path, non-root scans absolute deduped `PATH` entries under `$HOME` preferring `$HOME/.local/bin` then `$HOME/bin` then first existing writable entry; create conventional dirs if listed on PATH and missing. (Bead: `sbeads-mcy`)
- [x] 1.2 Replace unconditional root check with target-dependent check (`must run as root (use sudo)` only for system fallback); wire resolved target into `install` and `install --update` while preserving ELF validation, same-file no-op, atomic copy, and `--json` output. (Bead: `sbeads-mcy`)
- [x] 1.3 Make `uninstall` resolve the same target without root for user paths; if non-root resolved user target is absent but system binary exists, return a root-required error; absent target with no system binary remains a successful no-op. (Bead: `sbeads-mcy`)

## 2. Tests (Bead: `sbeads-77e`)

- [x] 2.1 Add `cmd/bd/install_path_test.go` (<400 LOC) covering resolution order: `~/.local/bin` > `~/bin` > other home PATH entry > system fallback; entries outside `$HOME` ignored; root always system path; path containment and deduplication. (Bead: `sbeads-77e`)
- [x] 2.2 Test non-root `install --json` and `uninstall --json` using temporary `HOME`/`PATH` without root, verifying target path, mode 0755, and removal; verify system fallback non-root error and root success with temporary `systemInstallPath`. (Bead: `sbeads-77e`)
- [x] 2.3 Test non-root uninstall when only system binary exists returns `must run as root (use sudo)` and leaves it intact; keep existing atomic copy/ELF/update/no-side-effect tests passing. (Bead: `sbeads-77e`)

## 3. Docs & Closeout (Bead: `sbeads-ykf`)

- [x] 3.1 Update `README.md`, `AGENTS.md`, `cmd/bd/AGENTS.md`, and `skills/sbeads/SKILL.md` to document `$HOME` PATH resolution, no-root user install, and root-only `/usr/local/bin` fallback. (Bead: `sbeads-ykf`)
- [x] 3.2 Verify all source/test files < 400 LOC, run `go test -race ./...`, `./build.sh --dev`, `openspec validate user-path-install`; close beads `sbeads-mcy`, `sbeads-77e`, `sbeads-ykf`, and epic `sbeads-fff`. (Bead: `sbeads-ykf`)
