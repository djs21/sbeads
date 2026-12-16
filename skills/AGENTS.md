# Agent Skills

## Purpose

Autonomous AI agent skill definitions and instructions for operating sbeads.

## Ownership

- Agent skill definitions under `skills/` (such as `skills/sbeads/SKILL.md`)
- Embedded skill assets and accessors (`skills/embed.go`: `SkillContent`, `SkillHash`)
- Workflow protocols, instructions, and coordination guidelines for autonomous agents

## Local Contracts

- Skill definitions must provide valid YAML frontmatter containing `name` and `description`
- Skill documentation describes concrete commands, CLI flags, output formats, and concurrency rules
- Guidance must specify the state machine and claim protocols for multi-agent workflows
- `skills/sbeads/SKILL.md` is embedded into the binary via `//go:embed` and is the single source for the installed `~/.agents/skills/sbeads/SKILL.md`
- Skill content must reflect current CLI contracts: priority `P0`–`P4`, adaptive IDs, `init`/`prime`/memories/labels/comments/`doctor`/`skill`, `--json` output, and schema skew handling

## Work Guidance

- Keep skill instructions synchronized with CLI capabilities and flags
- Provide explicit operational examples for task creation, claiming, and completion

## Verification

- Run test suite: `go test ./skills/...` (validates embedded content and hash)

## Child DOX Index

(No child DOX files)
