package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func withSystemInstallPath(t *testing.T, path string) {
	t.Helper()
	old := systemInstallPath
	systemInstallPath = path
	t.Cleanup(func() { systemInstallPath = old })
}

func setupPathEnv(t *testing.T, home, pathEnv string) {
	t.Helper()
	t.Setenv("HOME", home)
	t.Setenv("PATH", pathEnv)
}

func mkdirAll(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(path, 0755); err != nil {
		t.Fatalf("mkdir %s: %v", path, err)
	}
}

func TestResolveInstallTargetUserPath(t *testing.T) {
	t.Run("prefers ~/.local/bin", func(t *testing.T) {
		home := t.TempDir()
		localBin := filepath.Join(home, ".local", "bin")
		homeBin := filepath.Join(home, "bin")
		mkdirAll(t, localBin)
		mkdirAll(t, homeBin)
		withInstallTarget(t, "")
		withSystemInstallPath(t, filepath.Join(t.TempDir(), "sbeads"))
		withUID(t, 1000)
		setupPathEnv(t, home, "/usr/bin:"+homeBin+":"+localBin)
		if got, want := resolveInstallTarget(), filepath.Join(localBin, "sbeads"); got != want {
			t.Fatalf("target=%q want %q", got, want)
		}
	})

	t.Run("prefers ~/bin over other home entries", func(t *testing.T) {
		home := t.TempDir()
		bunBin := filepath.Join(home, ".bun", "bin")
		homeBin := filepath.Join(home, "bin")
		mkdirAll(t, bunBin)
		mkdirAll(t, homeBin)
		withInstallTarget(t, "")
		withSystemInstallPath(t, filepath.Join(t.TempDir(), "sbeads"))
		withUID(t, 1000)
		setupPathEnv(t, home, "/usr/bin:"+bunBin+":"+homeBin)
		if got, want := resolveInstallTarget(), filepath.Join(homeBin, "sbeads"); got != want {
			t.Fatalf("target=%q want %q", got, want)
		}
	})

	t.Run("falls back to other home PATH entry", func(t *testing.T) {
		home := t.TempDir()
		custom := filepath.Join(home, "custom", "bin")
		mkdirAll(t, custom)
		withInstallTarget(t, "")
		withSystemInstallPath(t, filepath.Join(t.TempDir(), "sbeads"))
		withUID(t, 1000)
		setupPathEnv(t, home, "/usr/bin:"+custom)
		if got, want := resolveInstallTarget(), filepath.Join(custom, "sbeads"); got != want {
			t.Fatalf("target=%q want %q", got, want)
		}
	})

	t.Run("ignores PATH outside home", func(t *testing.T) {
		home := t.TempDir()
		sys := filepath.Join(t.TempDir(), "sbeads")
		withInstallTarget(t, "")
		withSystemInstallPath(t, sys)
		withUID(t, 1000)
		setupPathEnv(t, home, "/usr/bin:/bin:/usr/local/bin")
		if got := resolveInstallTarget(); got != sys {
			t.Fatalf("target=%q want system %q", got, sys)
		}
	})

	t.Run("root always targets system path", func(t *testing.T) {
		home := t.TempDir()
		localBin := filepath.Join(home, ".local", "bin")
		mkdirAll(t, localBin)
		sys := filepath.Join(t.TempDir(), "sbeads")
		withInstallTarget(t, "")
		withSystemInstallPath(t, sys)
		withUID(t, 0)
		setupPathEnv(t, home, "/usr/bin:"+localBin)
		if got := resolveInstallTarget(); got != sys {
			t.Fatalf("target=%q want system %q", got, sys)
		}
	})

	t.Run("creates conventional missing dir", func(t *testing.T) {
		home := t.TempDir()
		homeBin := filepath.Join(home, "bin")
		withInstallTarget(t, "")
		withSystemInstallPath(t, filepath.Join(t.TempDir(), "sbeads"))
		withUID(t, 1000)
		setupPathEnv(t, home, "/usr/bin:"+homeBin)
		if got, want := resolveInstallTarget(), filepath.Join(homeBin, "sbeads"); got != want {
			t.Fatalf("target=%q want %q", got, want)
		}
		if info, err := os.Stat(homeBin); err != nil || !info.IsDir() {
			t.Fatalf("expected %s to be created: %v", homeBin, err)
		}
	})

	t.Run("deduplicates and ignores HOME itself", func(t *testing.T) {
		home := t.TempDir()
		homeBin := filepath.Join(home, "bin")
		mkdirAll(t, homeBin)
		withInstallTarget(t, "")
		withSystemInstallPath(t, filepath.Join(t.TempDir(), "sbeads"))
		withUID(t, 1000)
		setupPathEnv(t, home, home+":"+homeBin+":"+homeBin)
		if got, want := resolveInstallTarget(), filepath.Join(homeBin, "sbeads"); got != want {
			t.Fatalf("target=%q want %q", got, want)
		}
	})
}

func TestUserPathInstallUninstallCommand(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "home")
	localBin := filepath.Join(home, ".local", "bin")
	mkdirAll(t, localBin)
	sys := filepath.Join(root, "system", "sbeads")
	withSystemInstallPath(t, sys)
	withInstallTarget(t, "")
	setupPathEnv(t, home, "/usr/bin:"+localBin)
	withUID(t, 1000)

	out, err := executeCmd("install", "--json")
	if err != nil {
		t.Fatalf("non-root install failed: %v (%s)", err, out)
	}
	var res installResult
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("invalid install JSON: %v (%s)", err, out)
	}
	wantTarget := filepath.Join(localBin, "sbeads")
	if res.Status != "installed" || res.Target != wantTarget {
		t.Fatalf("unexpected install result: %+v (want target %s)", res, wantTarget)
	}
	info, err := os.Stat(wantTarget)
	if err != nil || info.Mode().Perm() != 0755 {
		t.Fatalf("installed user binary missing/wrong mode: %v", err)
	}
	if pathExists(sys) {
		t.Fatalf("user install must not touch system path")
	}

	out, err = executeCmd("uninstall", "--json")
	if err != nil {
		t.Fatalf("non-root uninstall failed: %v (%s)", err, out)
	}
	var unres installResult
	if err := json.Unmarshal([]byte(out), &unres); err != nil {
		t.Fatalf("invalid uninstall JSON: %v (%s)", err, out)
	}
	if unres.Status != "uninstalled" || unres.Target != wantTarget {
		t.Fatalf("unexpected uninstall result: %+v", unres)
	}
	if pathExists(wantTarget) {
		t.Fatalf("uninstall did not remove user target")
	}
}

func TestSystemFallbackSudoHintAndAbsentUninstall(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "home")
	localBin := filepath.Join(home, ".local", "bin")
	mkdirAll(t, localBin)
	sys := filepath.Join(root, "system", "sbeads")
	withSystemInstallPath(t, sys)
	withInstallTarget(t, "")
	setupPathEnv(t, home, "/usr/bin:"+localBin)

	withUID(t, 0)
	if out, err := executeCmd("install", "--json"); err != nil {
		t.Fatalf("root install failed: %v (%s)", err, out)
	}
	if !pathExists(sys) {
		t.Fatalf("root install did not create system target")
	}

	// Non-root uninstall resolves the empty user target but sees the system binary.
	withUID(t, 1000)
	if _, err := executeCmd("uninstall"); err == nil || !strings.Contains(err.Error(), "must run as root (use sudo) to uninstall "+sys) {
		t.Fatalf("expected sudo hint, got %v", err)
	}
	if !pathExists(sys) {
		t.Fatalf("non-root uninstall removed system binary")
	}

	withUID(t, 0)
	if out, err := executeCmd("uninstall"); err != nil {
		t.Fatalf("root uninstall failed: %v (%s)", err, out)
	}
	withUID(t, 1000)
	out, err := executeCmd("uninstall")
	if err != nil || !strings.Contains(out, "No installed binary found") {
		t.Fatalf("absent uninstall output=%q err=%v", out, err)
	}
}
