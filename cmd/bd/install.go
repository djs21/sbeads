package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

// installTargetPath is the system-wide binary location. Tests may override it.
var installTargetPath = "/usr/local/bin/sbeads"

// getuid is overridable in tests to exercise root checks without privileges.
var getuid = os.Getuid

type installResult struct {
	Status  string `json:"status"`
	Target  string `json:"target"`
	Version string `json:"version"`
}

// NewInstallCmd installs the running sbeads binary to the system path.
func NewInstallCmd() *cobra.Command {
	var (
		update   bool
		jsonFlag bool
	)
	cmd := &cobra.Command{
		Use:   "install",
		Short: "Install the sbeads binary to " + installTargetPath,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := requireRoot(); err != nil {
				return err
			}
			src, err := os.Executable()
			if err != nil {
				return fmt.Errorf("failed to get executable path: %w", err)
			}
			target := installTargetPath
			status, err := installBinary(src, target, update)
			if err != nil {
				return err
			}
			res := installResult{Status: status, Target: target, Version: Version}
			if jsonFlag {
				return writeJSON(cmd, res)
			}
			switch status {
			case "unchanged":
				fmt.Fprintf(cmd.OutOrStdout(), "sbeads is already installed at %s (%s)\n", target, Version)
			case "updated":
				fmt.Fprintf(cmd.OutOrStdout(), "Updated sbeads at %s (%s)\n", target, Version)
			default:
				fmt.Fprintf(cmd.OutOrStdout(), "Installed sbeads to %s (%s)\n", target, Version)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&update, "update", false, "Validate and replace the installed binary")
	cmd.Flags().BoolVar(&jsonFlag, "json", false, "Output in JSON format")
	return cmd
}

// NewUninstallCmd removes the installed sbeads binary, preserving workspace data.
func NewUninstallCmd() *cobra.Command {
	var jsonFlag bool
	cmd := &cobra.Command{
		Use:   "uninstall",
		Short: "Remove the installed sbeads binary (workspace data is preserved)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := requireRoot(); err != nil {
				return err
			}
			target := installTargetPath
			err := os.Remove(target)
			existed := err == nil
			if err != nil && !os.IsNotExist(err) {
				return fmt.Errorf("failed to remove installed binary: %w", err)
			}
			res := installResult{Status: "uninstalled", Target: target, Version: Version}
			if jsonFlag {
				return writeJSON(cmd, res)
			}
			if existed {
				fmt.Fprintf(cmd.OutOrStdout(), "Removed %s\n", target)
			} else {
				fmt.Fprintf(cmd.OutOrStdout(), "No installed binary found at %s\n", target)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&jsonFlag, "json", false, "Output in JSON format")
	return cmd
}

// requireRoot enforces the root-only contract for system binary placement.
func requireRoot() error {
	if getuid() != 0 {
		return errors.New("must run as root (use sudo)")
	}
	return nil
}

// installBinary atomically places src at target and reports the outcome.
func installBinary(src, target string, validate bool) (string, error) {
	srcInfo, err := os.Stat(src)
	if err != nil {
		return "", fmt.Errorf("failed to stat executable: %w", err)
	}
	targetInfo, targetErr := os.Stat(target)
	targetExists := targetErr == nil

	if validate {
		if err := validateELFBinary(src); err != nil {
			return "", fmt.Errorf("invalid candidate binary: %w", err)
		}
		if targetExists && os.SameFile(srcInfo, targetInfo) {
			return "", errors.New("new binary cannot be the same as the active target binary")
		}
	} else if targetExists && os.SameFile(srcInfo, targetInfo) {
		return "unchanged", nil
	}

	if err := copyFileAtomic(src, target); err != nil {
		return "", fmt.Errorf("failed to copy binary: %w", err)
	}
	if targetExists {
		return "updated", nil
	}
	return "installed", nil
}

// validateELFBinary checks the candidate binary contract used by install --update.
func validateELFBinary(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return errors.New("path must be a regular file")
	}
	if info.Size() < 1024 {
		return errors.New("binary too small (minimum 1024 bytes)")
	}
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	header := make([]byte, 4)
	if _, err := io.ReadFull(f, header); err != nil {
		return err
	}
	if !bytes.Equal(header, []byte{0x7f, 'E', 'L', 'F'}) {
		return errors.New("file is not a valid Linux ELF binary")
	}
	return nil
}

// copyFileAtomic writes src to a sibling temp file and renames it over dst.
func copyFileAtomic(src, dst string) error {
	srcStat, err := os.Stat(src)
	if err != nil {
		return err
	}
	if dstStat, err := os.Stat(dst); err == nil && os.SameFile(srcStat, dstStat) {
		return nil
	}
	dstDir := filepath.Dir(dst)
	if err := os.MkdirAll(dstDir, 0755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	tmp, err := os.CreateTemp(dstDir, ".sbeads-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	success := false
	defer func() {
		if !success {
			_ = os.Remove(tmpName)
		}
	}()

	if _, err := io.Copy(tmp, in); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Chmod(0755); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, dst); err != nil {
		return err
	}
	success = true
	return nil
}
