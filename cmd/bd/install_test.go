package main

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func withUID(t *testing.T, uid int) {
	t.Helper()
	old := getuid
	getuid = func() int { return uid }
	t.Cleanup(func() { getuid = old })
}

func withInstallTarget(t *testing.T, path string) {
	t.Helper()
	old := installTargetPath
	installTargetPath = path
	t.Cleanup(func() { installTargetPath = old })
}

func writeTestFile(t *testing.T, path string, data []byte, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(path, data, mode); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func validELFPayload(size int) []byte {
	data := append([]byte{0x7f, 'E', 'L', 'F'}, bytes.Repeat([]byte{0x00}, size-4)...)
	return data
}

func TestCopyFileAtomicBehavior(t *testing.T) {
	t.Run("fresh copy sets 0755", func(t *testing.T) {
		dir := t.TempDir()
		src := filepath.Join(dir, "src")
		dst := filepath.Join(dir, "bin", "sbeads")
		content := []byte("#!/bin/sh\necho sbeads\n")
		writeTestFile(t, src, content, 0755)

		if err := copyFileAtomic(src, dst); err != nil {
			t.Fatalf("copyFileAtomic: %v", err)
		}
		got, err := os.ReadFile(dst)
		if err != nil || !bytes.Equal(got, content) {
			t.Fatalf("content mismatch: %q (%v)", got, err)
		}
		info, err := os.Stat(dst)
		if err != nil {
			t.Fatalf("stat: %v", err)
		}
		if perm := info.Mode().Perm(); perm != 0755 {
			t.Fatalf("expected 0755, got %#o", perm)
		}
	})

	t.Run("same file is a no-op", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "binary")
		content := []byte("binary-payload")
		writeTestFile(t, path, content, 0755)
		if err := copyFileAtomic(path, path); err != nil {
			t.Fatalf("same-file copy failed: %v", err)
		}
		got, _ := os.ReadFile(path)
		if !bytes.Equal(got, content) {
			t.Fatalf("file modified on same-file copy")
		}
	})

	t.Run("atomic replacement of active file", func(t *testing.T) {
		dir := t.TempDir()
		v1 := []byte("version-1")
		v2 := []byte("version-2")
		src1 := filepath.Join(dir, "v1")
		src2 := filepath.Join(dir, "v2")
		dst := filepath.Join(dir, "active")
		writeTestFile(t, src1, v1, 0755)
		writeTestFile(t, src2, v2, 0755)
		if err := copyFileAtomic(src1, dst); err != nil {
			t.Fatalf("initial copy: %v", err)
		}
		open, err := os.Open(dst)
		if err != nil {
			t.Fatalf("open active: %v", err)
		}
		defer open.Close()
		oldStat, _ := open.Stat()
		if err := copyFileAtomic(src2, dst); err != nil {
			t.Fatalf("replacement copy: %v", err)
		}
		newStat, _ := os.Stat(dst)
		if os.SameFile(oldStat, newStat) {
			t.Fatalf("expected inode change after rename")
		}
		buf := make([]byte, len(v1))
		n, readErr := open.ReadAt(buf, 0)
		if readErr != nil && readErr != io.EOF {
			t.Fatalf("read old handle: %v", readErr)
		}
		if string(buf[:n]) != string(v1) {
			t.Fatalf("old handle changed: got %q", string(buf[:n]))
		}
		got, _ := os.ReadFile(dst)
		if string(got) != string(v2) {
			t.Fatalf("path did not update: got %q", string(got))
		}
	})

	t.Run("failure cleanup leaves no temp files", func(t *testing.T) {
		dir := t.TempDir()
		if err := copyFileAtomic(filepath.Join(dir, "missing"), filepath.Join(dir, "dst")); err == nil {
			t.Fatalf("expected error for missing source")
		}
		entries, _ := os.ReadDir(dir)
		for _, e := range entries {
			if strings.HasSuffix(e.Name(), ".tmp") {
				t.Fatalf("leftover temp file: %s", e.Name())
			}
		}
	})
}

func TestValidateELFBinaryAndInstallBinary(t *testing.T) {
	dir := t.TempDir()
	valid := filepath.Join(dir, "valid-elf")
	writeTestFile(t, valid, validELFPayload(2048), 0755)
	if err := validateELFBinary(valid); err != nil {
		t.Fatalf("valid ELF rejected: %v", err)
	}

	nonELF := filepath.Join(dir, "script")
	writeTestFile(t, nonELF, append([]byte("#!/bin/sh\n"), bytes.Repeat([]byte{'x'}, 1200)...), 0755)
	if err := validateELFBinary(nonELF); err == nil {
		t.Fatalf("non-ELF candidate accepted")
	}
	tiny := filepath.Join(dir, "tiny")
	writeTestFile(t, tiny, []byte{0x7f, 'E', 'L', 'F'}, 0755)
	if err := validateELFBinary(tiny); err == nil {
		t.Fatalf("tiny candidate accepted")
	}
	if err := validateELFBinary(dir); err == nil {
		t.Fatalf("directory candidate accepted")
	}

	target := filepath.Join(dir, "installed")
	status, err := installBinary(valid, target, false)
	if err != nil || status != "installed" {
		t.Fatalf("fresh install status=%q err=%v", status, err)
	}
	status, err = installBinary(target, target, false)
	if err != nil || status != "unchanged" {
		t.Fatalf("same-file install status=%q err=%v", status, err)
	}
	if _, err := installBinary(valid, valid, true); err == nil || !strings.Contains(err.Error(), "same as the active target binary") {
		t.Fatalf("expected same-file update rejection, got %v", err)
	}
	writeTestFile(t, target, []byte("keep-me"), 0755)
	if _, err := installBinary(nonELF, target, true); err == nil || !strings.HasPrefix(err.Error(), "invalid candidate binary:") {
		t.Fatalf("expected invalid candidate error, got %v", err)
	}
	kept, _ := os.ReadFile(target)
	if string(kept) != "keep-me" {
		t.Fatalf("target modified by failed update: %q", kept)
	}
	status, err = installBinary(valid, target, true)
	if err != nil || status != "updated" {
		t.Fatalf("update status=%q err=%v", status, err)
	}
}

func TestInstallCommandRootCheck(t *testing.T) {
	dir := t.TempDir()
	home := filepath.Join(dir, "home")
	if err := os.MkdirAll(home, 0755); err != nil {
		t.Fatalf("mkdir home: %v", err)
	}
	systemTarget := filepath.Join(dir, "system", "sbeads")
	withSystemInstallPath(t, systemTarget)
	withInstallTarget(t, "")
	setupPathEnv(t, home, "/usr/bin:/bin")

	withUID(t, 1000)
	if _, err := executeCmd("install"); err == nil || !strings.Contains(err.Error(), "must run as root (use sudo)") {
		t.Fatalf("expected non-root system install error, got %v", err)
	}
	if pathExists(systemTarget) {
		t.Fatalf("non-root install must not create system target")
	}

	withUID(t, 0)
	if out, err := executeCmd("install", "--json"); err != nil {
		t.Fatalf("root install failed: %v (%s)", err, out)
	}
	if !pathExists(systemTarget) {
		t.Fatalf("root install did not create system target")
	}

	withUID(t, 1000)
	if _, err := executeCmd("uninstall"); err == nil || !strings.Contains(err.Error(), "must run as root (use sudo)") {
		t.Fatalf("expected non-root system uninstall error, got %v", err)
	}
	if !pathExists(systemTarget) {
		t.Fatalf("non-root uninstall removed system target")
	}

	withUID(t, 0)
	if out, err := executeCmd("uninstall"); err != nil {
		t.Fatalf("root uninstall failed: %v (%s)", err, out)
	}
	if pathExists(systemTarget) {
		t.Fatalf("root uninstall did not remove system target")
	}
}

func TestInstallUninstallCommandFlow(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "bin", "sbeads")
	withInstallTarget(t, target)
	withUID(t, 0)

	out, err := executeCmd("install", "--json")
	if err != nil {
		t.Fatalf("install --json failed: %v (%s)", err, out)
	}
	var res installResult
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("invalid install JSON: %v (%s)", err, out)
	}
	if res.Status != "installed" || res.Target != target || res.Version == "" {
		t.Fatalf("unexpected install result: %+v", res)
	}
	info, err := os.Stat(target)
	if err != nil || info.Mode().Perm() != 0755 {
		t.Fatalf("installed binary missing/wrong mode: %v", err)
	}

	out, err = executeCmd("install")
	if err != nil || !strings.Contains(out, "Updated sbeads at "+target) {
		t.Fatalf("second install output=%q err=%v", out, err)
	}

	out, err = executeCmd("uninstall", "--json")
	if err != nil {
		t.Fatalf("uninstall --json failed: %v (%s)", err, out)
	}
	var unres installResult
	if err := json.Unmarshal([]byte(out), &unres); err != nil {
		t.Fatalf("invalid uninstall JSON: %v (%s)", err, out)
	}
	if unres.Status != "uninstalled" || unres.Target != target {
		t.Fatalf("unexpected uninstall result: %+v", unres)
	}
	if _, err := os.Stat(target); !os.IsNotExist(err) {
		t.Fatalf("uninstall did not remove target")
	}
	out, err = executeCmd("uninstall")
	if err != nil || !strings.Contains(out, "No installed binary found") {
		t.Fatalf("absent uninstall output=%q err=%v", out, err)
	}
}

func TestInstallUnchangedAndUpdateJSON(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "sbeads")
	withInstallTarget(t, target)
	withUID(t, 0)

	// Same-file target reports unchanged without writing.
	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable: %v", err)
	}
	withInstallTarget(t, exe)
	out, err := executeCmd("install", "--json")
	if err != nil {
		t.Fatalf("same-file install failed: %v (%s)", err, out)
	}
	var res installResult
	if err := json.Unmarshal([]byte(out), &res); err != nil || res.Status != "unchanged" {
		t.Fatalf("expected unchanged status, got %+v (%v)", res, err)
	}

	withInstallTarget(t, target)
	writeTestFile(t, target, validELFPayload(2048), 0755)
	out, err = executeCmd("install", "--update", "--json")
	if err != nil {
		t.Fatalf("install --update failed: %v (%s)", err, out)
	}
	var updated installResult
	if err := json.Unmarshal([]byte(out), &updated); err != nil || updated.Status != "updated" {
		t.Fatalf("expected updated status, got %+v (%v)", updated, err)
	}
	got, _ := os.ReadFile(target)
	want, _ := os.ReadFile(exe)
	if !bytes.Equal(got, want) {
		t.Fatalf("target was not replaced by candidate binary")
	}

	withInstallTarget(t, exe)
	if _, err := executeCmd("install", "--update"); err == nil || !strings.Contains(err.Error(), "same as the active target binary") {
		t.Fatalf("expected same-file update rejection, got %v", err)
	}
}

func TestUninstallPreservesWorkspaceAndNoSideEffects(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "sbeads")
	withInstallTarget(t, target)
	withUID(t, 0)
	writeTestFile(t, target, validELFPayload(2048), 0755)

	workspace := filepath.Join(dir, "workspace")
	dbFile := filepath.Join(workspace, ".sbeads", "sbeads.db")
	keyFile := filepath.Join(workspace, ".sbeads", "auth.key")
	skillFile := filepath.Join(workspace, "skills", "sbeads", "SKILL.md")
	writeTestFile(t, dbFile, []byte("db"), 0600)
	writeTestFile(t, keyFile, []byte("key"), 0600)
	writeTestFile(t, skillFile, []byte("skill"), 0644)

	if out, err := executeCmd("uninstall"); err != nil {
		t.Fatalf("uninstall failed: %v (%s)", err, out)
	}
	for _, path := range []string{dbFile, keyFile, skillFile} {
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("uninstall removed preserved path %s: %v", path, err)
		}
	}

	// Install from a clean non-git directory must not create workspace files.
	clean := filepath.Join(dir, "clean")
	if err := os.MkdirAll(clean, 0755); err != nil {
		t.Fatalf("mkdir clean: %v", err)
	}
	t.Chdir(clean)
	t.Setenv("SBEADS_DB", filepath.Join(clean, "should-not-exist.db"))
	t.Setenv("SBEADS_DIR", "")
	t.Setenv("SBEADS_SKILLS_DIR", filepath.Join(clean, "skills"))
	if out, err := executeCmd("install"); err != nil {
		t.Fatalf("install failed: %v (%s)", err, out)
	}
	for _, path := range []string{".sbeads", "AGENTS.md", ".gitignore", "should-not-exist.db", "skills"} {
		if _, err := os.Stat(filepath.Join(clean, path)); !os.IsNotExist(err) {
			t.Fatalf("install created unexpected workspace path %s", path)
		}
	}
}
