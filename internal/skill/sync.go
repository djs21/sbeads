package skill

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"sbeads/skills"
)

// Installed states reported by Inspect.
const (
	StateMissing   = "missing"
	StateEmpty     = "empty"
	StateIdentical = "identical"
	StateModified  = "modified"
)

// Actions reported by Sync.
const (
	ActionCreated     = "created"
	ActionUnchanged   = "unchanged"
	ActionPreserved   = "preserved"
	ActionOverwritten = "overwritten"
	ActionSkipped     = "skipped"
)

// Result describes the outcome of a skill inspection or sync.
type Result struct {
	Path         string `json:"path"`
	State        string `json:"state,omitempty"`
	Action       string `json:"action,omitempty"`
	Notice       string `json:"notice,omitempty"`
	EmbeddedHash string `json:"embedded_hash"`
}

// SkillsRoot resolves the skills root directory (SBEADS_SKILLS_DIR overrides ~/.agents/skills).
func SkillsRoot() string {
	if dir := strings.TrimSpace(os.Getenv("SBEADS_SKILLS_DIR")); dir != "" {
		return dir
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return filepath.Join(".agents", "skills")
	}
	return filepath.Join(home, ".agents", "skills")
}

// TargetDir returns the directory where the sbeads skill lives.
func TargetDir() string {
	return filepath.Join(SkillsRoot(), skills.SkillName)
}

// TargetPath returns the SKILL.md path under the skills root.
func TargetPath() string {
	return filepath.Join(TargetDir(), "SKILL.md")
}

// Inspect reports the installed state of the bundled skill without writing anything.
func Inspect() (string, []byte, error) {
	data, err := os.ReadFile(TargetPath())
	if os.IsNotExist(err) {
		return StateMissing, nil, nil
	}
	if err != nil {
		return "", nil, err
	}
	if len(strings.TrimSpace(string(data))) == 0 {
		return StateEmpty, data, nil
	}
	if bytes.Equal(data, skills.SkillContent()) {
		return StateIdentical, data, nil
	}
	return StateModified, data, nil
}

// Sync ensures the bundled skill exists at the target path following the
// missing/empty -> write, identical -> no-op, modified -> preserve (unless force) rules.
func Sync(force bool) (Result, error) {
	res := Result{Path: TargetPath(), EmbeddedHash: skills.SkillHash()}
	state, _, err := Inspect()
	if err != nil {
		return res, err
	}
	res.State = state
	content := skills.SkillContent()

	switch state {
	case StateMissing, StateEmpty:
		if err := os.MkdirAll(TargetDir(), 0755); err != nil {
			return res, fmt.Errorf("creating skill directory: %w", err)
		}
		if err := os.WriteFile(TargetPath(), content, 0644); err != nil {
			return res, fmt.Errorf("writing skill: %w", err)
		}
		res.Action = ActionCreated
	case StateIdentical:
		res.Action = ActionUnchanged
	case StateModified:
		if force {
			if err := os.WriteFile(TargetPath(), content, 0644); err != nil {
				return res, fmt.Errorf("overwriting skill: %w", err)
			}
			res.Action = ActionOverwritten
		} else {
			res.Action = ActionPreserved
			res.Notice = fmt.Sprintf("skill differs: %s preserved; run 'sbeads skill install --force' to update", res.Path)
		}
	}
	return res, nil
}
