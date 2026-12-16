package skills

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

func TestEmbeddedSkillMatchesDisk(t *testing.T) {
	content := SkillContent()
	if len(content) == 0 {
		t.Fatalf("embedded skill content is empty")
	}
	disk, err := os.ReadFile(filepath.Join("sbeads", "SKILL.md"))
	if err != nil {
		t.Fatalf("reading disk skill: %v", err)
	}
	if string(disk) != string(content) {
		t.Fatalf("embedded skill differs from skills/sbeads/SKILL.md")
	}
	sum := sha256.Sum256(disk)
	if SkillHash() != hex.EncodeToString(sum[:]) {
		t.Fatalf("SkillHash mismatch: %s", SkillHash())
	}
	if SkillName != "sbeads" {
		t.Fatalf("unexpected skill name: %s", SkillName)
	}
}
