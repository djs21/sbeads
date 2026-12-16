package skills

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
)

// SkillName is the directory and skill identifier for sbeads.
const SkillName = "sbeads"

// skillFS embeds the repository skill definition (single source of truth).
//
//go:embed sbeads/SKILL.md
var skillFS embed.FS

// SkillContent returns the embedded SKILL.md bytes.
func SkillContent() []byte {
	data, err := skillFS.ReadFile("sbeads/SKILL.md")
	if err != nil {
		return nil
	}
	return data
}

// SkillHash returns the hex SHA-256 of the embedded skill content.
func SkillHash() string {
	sum := sha256.Sum256(SkillContent())
	return hex.EncodeToString(sum[:])
}
