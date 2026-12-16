## 1. Core Implementation (Epic: `sbeads-52v`, Bead: `sbeads-a1t`)

- [x] 1.1 Add `cmd/bd/install.go` (<400 LOC) with `copyFileAtomic` (temp file in destination dir + `Sync` + `Chmod 0755` + `Rename`, same-file no-op via `os.SameFile`, temp cleanup on failure) mirroring `../firepro/cmd/firepro/install.go`. (Bead: `sbeads-a1t`)
- [x] 1.2 Add shared `validateELFBinary(path)` (regular file, ≥1024 bytes, `0x7fELF` magic) and the same-file rejection guard for candidates. (Bead: `sbeads-a1t`)
- [x] 1.3 Implement `NewInstallCmd()` with `--update` and `--json` flags: injectable UID check (`must run as root (use sudo)`), injectable target path defaulting to `/usr/local/bin/sbeads`, statuses `installed`/`updated`/`unchanged`, atomic placement. (Bead: `sbeads-a1t`)
- [x] 1.4 Implement `NewUninstallCmd()` with `--json`: root check, remove target idempotently (absent target succeeds), preserve workspace `.sbeads/` data and `~/.agents/skills/sbeads`. (Bead: `sbeads-a1t`)
- [x] 1.5 Register `install` and `uninstall` in `cmd/bd/root.go` and exempt both from `PersistentPreRunE` DB initialization so they never create `.sbeads/`, migrate schemas, touch `.gitignore`/`AGENTS.md`, or sync skills. (Bead: `sbeads-a1t`)

## 2. Tests (Bead: `sbeads-evu`)

- [x] 2.1 Add `cmd/bd/install_test.go` (<400 LOC) covering `copyFileAtomic`: fresh copy with mode 0755, same-file skip, atomic replacement while target is open (inode change, old handle intact), failure cleanup with no orphan temp files. (Bead: `sbeads-evu`)
- [x] 2.2 Test `validateELFBinary` cases (valid ELF accepted; non-regular, sub-1024-byte, non-ELF rejected) and install `--update` same-file rejection leaving target untouched. (Bead: `sbeads-evu`)
- [x] 2.3 Test root check for install/uninstall with injected UID (non-root error, no filesystem change) and success paths with target in `t.TempDir()` verifying outcomes `installed`, `updated`, `unchanged`, `uninstalled`. (Bead: `sbeads-evu`)
- [x] 2.4 Test uninstall preserves `.sbeads/sbeads.db`, `.sbeads/auth.key`, and `~/.agents/skills/sbeads/SKILL.md`; test `--json` output shape and that install/uninstall create no workspace files in a non-git directory. (Bead: `sbeads-evu`)

## 3. Documentation & DOX (Bead: `sbeads-ycj`)

- [x] 3.1 Update `README.md` Installation section with `sudo sbeads install`, `sudo sbeads install --update`, `sudo sbeads uninstall`, root requirement, and non-goals (no systemd/config/service). (Bead: `sbeads-ycj`)
- [x] 3.2 Update `AGENTS.md` User Preferences, `cmd/bd/AGENTS.md` command list + contracts, and `skills/sbeads/SKILL.md` if command surface notes require it. (Bead: `sbeads-ycj`)

## 4. Closeout & Verification (Bead: `sbeads-n8o`)

- [x] 4.1 Audit all source/test files < 400 LOC and run `go test -race ./...`. (Bead: `sbeads-n8o`)
- [x] 4.2 Run `./build.sh --dev` and `openspec validate add-install-command`; close beads `sbeads-a1t`, `sbeads-evu`, `sbeads-ycj`, `sbeads-n8o`, and epic `sbeads-52v`. (Bead: `sbeads-n8o`)
