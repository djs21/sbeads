# bundled-skill-sync Specification

## Purpose
TBD - created by archiving change classic-beads-alignment. Update Purpose after archive.
## Requirements
### Requirement: Skill embedded in binary
`skills/sbeads/SKILL.md` SHALL be embedded into the compiled binary via `go:embed` from a Go package adjacent to the asset (`skills/embed.go`), exposing the content and its SHA-256 hash. The repository file remains the single source of truth.

#### Scenario: Binary contains embedded skill
- **WHEN** the binary is built
- **THEN** the embedded skill content is non-empty and its hash equals the hash of `skills/sbeads/SKILL.md`

### Requirement: Lazy sync trigger scope
Skill synchronization to `~/.agents/skills/sbeads` SHALL run only during `sbeads init` and explicit `sbeads skill install` / `sbeads skill status` invocations. Other commands SHALL NOT read or write the skills directory.

#### Scenario: Regular command does not touch skills folder
- **GIVEN** `~/.agents/skills/sbeads` absent
- **WHEN** user runs `sbeads ready` or `sbeads list`
- **THEN** no skill directory is created or checked

#### Scenario: Init triggers sync
- **GIVEN** `~/.agents/skills/sbeads` absent
- **WHEN** user runs `sbeads init`
- **THEN** the embedded skill is written to `~/.agents/skills/sbeads/SKILL.md`

### Requirement: Sync rules for missing, identical, and modified skills
Sync SHALL:
1. create the directory and write the embedded skill when the target is missing or empty;
2. leave the file untouched with no write and no notice when existing content is byte-identical;
3. preserve the existing file when content differs and print a single-line notice to stderr suggesting `sbeads skill install --force`.

#### Scenario: Missing target is created
- **GIVEN** `~/.agents/skills/sbeads` does not exist
- **WHEN** sync runs
- **THEN** `~/.agents/skills/sbeads/SKILL.md` is created with embedded content

#### Scenario: Empty directory is filled
- **GIVEN** `~/.agents/skills/sbeads` exists but `SKILL.md` is absent or empty
- **WHEN** sync runs
- **THEN** `SKILL.md` is written with embedded content

#### Scenario: Identical file is untouched
- **GIVEN** target `SKILL.md` equals the embedded content
- **WHEN** sync runs
- **THEN** no write occurs and no notice is printed

#### Scenario: Modified file is preserved
- **GIVEN** target `SKILL.md` differs from embedded content
- **WHEN** sync runs without `--force`
- **THEN** the existing file is unchanged and a one-line stderr notice suggests `--force`

#### Scenario: Force overwrites
- **GIVEN** target `SKILL.md` differs from embedded content
- **WHEN** user runs `sbeads skill install --force`
- **THEN** the target is overwritten with embedded content

### Requirement: Sync skip marker
After a successful sync/verification, the embedded skill hash SHALL be recorded in `schema_meta` under `skill_sync_hash`. Subsequent `sbeads init` runs SHALL skip reading/hashing the target when the recorded hash matches the embedded hash, re-checking only when the embedded hash changes or an explicit skill command runs.

#### Scenario: Init skips unchanged check
- **GIVEN** `schema_meta.skill_sync_hash` equals the embedded skill hash
- **WHEN** `sbeads init` runs again
- **THEN** the skills directory is not read or written

#### Scenario: Hash change triggers re-check
- **GIVEN** `schema_meta.skill_sync_hash` differs from the embedded skill hash
- **WHEN** `sbeads init` runs
- **THEN** the sync comparison runs and updates the marker on success

### Requirement: Skill command and status
`sbeads skill install [--force]` SHALL perform sync; `sbeads skill status [--json]` SHALL report target path, embedded hash, installed state (`missing`, `identical`, `modified`, `empty`), and marker status. `SBEADS_SKILLS_DIR` SHALL override the skills root for tests.

#### Scenario: Skill status reports modified
- **GIVEN** target `SKILL.md` differs from embedded content
- **WHEN** user runs `sbeads skill status --json`
- **THEN** the JSON report marks the installed state as `modified`

