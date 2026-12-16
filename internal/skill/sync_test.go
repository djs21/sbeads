package skill

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"sbeads/skills"
)

func TestSkillSyncPaths(t *testing.T) {
	root := t.TempDir()
	t.Setenv("SBEADS_SKILLS_DIR", root)

	// 1. Missing -> created
	res, err := Sync(false)
	if err != nil {
		t.Fatalf("sync missing failed: %v", err)
	}
	if res.State != StateMissing || res.Action != ActionCreated {
		t.Fatalf("expected missing/created, got %s/%s", res.State, res.Action)
	}
	data, err := os.ReadFile(TargetPath())
	if err != nil || string(data) != string(skills.SkillContent()) {
		t.Fatalf("target skill not written correctly: %v", err)
	}

	// 2. Identical -> unchanged, no notice
	res, err = Sync(false)
	if err != nil {
		t.Fatalf("sync identical failed: %v", err)
	}
	if res.State != StateIdentical || res.Action != ActionUnchanged || res.Notice != "" {
		t.Fatalf("expected identical/unchanged/no notice, got %+v", res)
	}

	// 3. Empty file -> filled
	if err := os.WriteFile(TargetPath(), []byte("   \n"), 0644); err != nil {
		t.Fatalf("writing empty skill: %v", err)
	}
	res, err = Sync(false)
	if err != nil {
		t.Fatalf("sync empty failed: %v", err)
	}
	if res.State != StateEmpty || res.Action != ActionCreated {
		t.Fatalf("expected empty/created, got %s/%s", res.State, res.Action)
	}

	// 4. Modified -> preserved + one-line notice
	custom := []byte("custom user skill")
	if err := os.WriteFile(TargetPath(), custom, 0644); err != nil {
		t.Fatalf("writing custom skill: %v", err)
	}
	res, err = Sync(false)
	if err != nil {
		t.Fatalf("sync modified failed: %v", err)
	}
	if res.State != StateModified || res.Action != ActionPreserved {
		t.Fatalf("expected modified/preserved, got %s/%s", res.State, res.Action)
	}
	if res.Notice == "" || strings.Contains(res.Notice, "\n") || !strings.Contains(res.Notice, "--force") {
		t.Fatalf("expected single-line --force notice, got %q", res.Notice)
	}
	after, _ := os.ReadFile(TargetPath())
	if string(after) != string(custom) {
		t.Fatalf("modified skill was overwritten without --force")
	}

	// 5. Force overwrites
	res, err = Sync(true)
	if err != nil {
		t.Fatalf("forced sync failed: %v", err)
	}
	if res.Action != ActionOverwritten {
		t.Fatalf("expected overwritten, got %s", res.Action)
	}
	after, _ = os.ReadFile(TargetPath())
	if string(after) != string(skills.SkillContent()) {
		t.Fatalf("forced sync did not restore bundled content")
	}

	// 6. Inspect reports state and does not write
	state, _, err := Inspect()
	if err != nil || state != StateIdentical {
		t.Fatalf("expected identical inspect, got %s (%v)", state, err)
	}
	if _, err := os.Stat(filepath.Join(root, "sbeads", "SKILL.md")); err != nil {
		t.Fatalf("expected skill file to exist: %v", err)
	}
}
