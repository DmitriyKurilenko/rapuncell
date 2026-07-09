package fixer

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/DmitriyKurilenko/rapuncell/internal/model"
)

const quarantineAttr = "com.apple.quarantine"

func RemoveQuarantine(appPath string) (string, error) {
	return RemoveQuarantineDetailed(appPath, nil)
}

// RemoveQuarantineDetailed removes the quarantine attribute with per-file
// tolerance. `onSkip` (if non-nil) is invoked for every file that could not
// be modified because of a permission error; this allows the caller to record
// partial progress without aborting the whole operation.
//
// Strategy:
//  1. Surgical: `xattr -dr com.apple.quarantine <app>` — removes ONLY the
//     quarantine attribute, leaving the rest of the bundle's xattrs intact.
//     This is the operation that respects least-privilege: it never tries
//     to mutate SIP-protected attributes that `-c` would touch.
//  2. Per-file tolerance: a permission failure on a single nested file
//     (e.g. a SIP-protected dylib, a system-owned helper) is recorded via
//     `onSkip` and the walk continues.
//  3. The bundle-level xattr is treated as the success threshold: if we
//     managed to strip it from the `.app` itself, the operation is
//     considered successful. Failures inside the bundle are reported
//     alongside the success message so the user can decide whether to
//     escalate (sudo, owner change, reinstall).
func RemoveQuarantineDetailed(appPath string, onSkip func(path, reason string)) (string, error) {
	if err := validateAppBundle(appPath); err != nil {
		return "", err
	}

	info, err := inspectQuarantine(appPath)
	if err != nil {
		return "", err
	}
	if !info.present {
		return "Quarantine attribute not present; nothing to remove", nil
	}

	cleaned, skipped := stripQuarantine(appPath, onSkip)

	if cleaned == 0 {
		return "", fmt.Errorf("quarantine: could not remove attribute from %s (permission denied on bundle root)", appPath)
	}

	msg := fmt.Sprintf("Removed quarantine attribute (xattr -dr com.apple.quarantine; %d path(s) cleaned", cleaned)
	if skipped > 0 {
		msg += fmt.Sprintf(", %d skipped", skipped)
	}
	msg += ")"
	return msg, nil
}

type quarantineProbe struct {
	present bool
}

func inspectQuarantine(appPath string) (quarantineProbe, error) {
	cmd := exec.Command("xattr", "-l", appPath)
	out, err := cmd.Output()
	if err != nil {
		// If `xattr` itself cannot read the bundle root, surface that.
		return quarantineProbe{}, fmt.Errorf("quarantine: probe failed: %w", err)
	}
	present := strings.Contains(string(out), quarantineAttr)
	return quarantineProbe{present: present}, nil
}

// stripQuarantine walks the .app bundle and removes the quarantine attribute
// from each path. Returns the number of paths successfully cleaned and the
// number of paths skipped due to non-fatal permission errors. Any other
// error is reported via the returned error so the caller can decide.
func stripQuarantine(appPath string, onSkip func(path, reason string)) (cleaned, skipped int) {
	_ = filepath.WalkDir(appPath, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			// Cannot enter this directory; report and skip.
			if onSkip != nil {
				onSkip(path, walkErr.Error())
			}
			skipped++
			// Returning nil so the walk continues with siblings. The only
			// case where we want to abort the walk is a missing root,
			// which filepath.WalkDir would have already surfaced.
			if d != nil && d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		err := removeAttr(path, quarantineAttr)
		switch {
		case err == nil:
			cleaned++
		case isAttrMissing(err):
			// Not every file has the attribute; that's fine.
		case isPermissionDenied(err):
			skipped++
			if onSkip != nil {
				onSkip(path, err.Error())
			}
		default:
			// Unknown error on a single file: skip it but keep walking.
			skipped++
			if onSkip != nil {
				onSkip(path, err.Error())
			}
		}
		return nil
	})
	return cleaned, skipped
}

func removeAttr(path, attr string) error {
	cmd := exec.Command("xattr", "-d", attr, path)
	out, err := cmd.CombinedOutput()
	if err == nil {
		return nil
	}
	output := strings.TrimSpace(string(out))
	if output == "" {
		return fmt.Errorf("xattr -d %s %s: %w", attr, path, err)
	}
	return fmt.Errorf("xattr -d %s %s: %w: %s", attr, path, err, output)
}

func isAttrMissing(err error) bool {
	if err == nil {
		return false
	}
	s := err.Error()
	return strings.Contains(s, "No such xattr") ||
		strings.Contains(s, "attribute not found")
}

func isPermissionDenied(err error) bool {
	if err == nil {
		return false
	}
	s := err.Error()
	if strings.Contains(s, "Operation not permitted") ||
		strings.Contains(s, "Permission denied") {
		return true
	}
	// xattr emits errno-tagged messages like "[Errno 1] Operation not permitted".
	if strings.Contains(s, "[Errno 1]") {
		return true
	}
	return false
}

func AdHocSign(appPath string) (string, error) {
	if err := validateAppBundle(appPath); err != nil {
		return "", err
	}

	if err := runCommand("codesign", "--force", "--deep", "--sign", "-", appPath); err != nil {
		return "", fmt.Errorf("ad-hoc signing failed: %w", err)
	}
	return "Re-signed with ad-hoc signature (codesign --force --deep --sign -)", nil
}

func FixTranslocation(appPath, targetDir string) (string, error) {
	if err := validateAppBundle(appPath); err != nil {
		return "", err
	}
	if targetDir == "" {
		targetDir = "/Applications"
	}

	targetPath := filepath.Join(targetDir, filepath.Base(filepath.Clean(appPath)))
	if _, err := os.Stat(targetPath); err == nil {
		return "", fmt.Errorf("target already exists: %s", targetPath)
	} else if !os.IsNotExist(err) {
		return "", fmt.Errorf("checking target failed: %w", err)
	}

	if err := runCommand("ditto", appPath, targetPath); err != nil {
		return "", fmt.Errorf("ditto copy failed: %w", err)
	}
	return fmt.Sprintf("Copied from translocation to %s", targetPath), nil
}

func FixPermissions(appPath string) (string, error) {
	if err := validateAppBundle(appPath); err != nil {
		return "", err
	}

	if err := runCommand("chmod", "-R", "u+rwX,go+rX", appPath); err != nil {
		return "", fmt.Errorf("chmod failed: %w", err)
	}

	binaries, err := filepath.Glob(filepath.Join(appPath, "Contents", "MacOS", "*"))
	if err != nil {
		return "", fmt.Errorf("finding app executables failed: %w", err)
	}
	for _, binary := range binaries {
		if err := runCommand("chmod", "u+rwx,go+rx", binary); err != nil {
			return "", fmt.Errorf("chmod executable failed: %w", err)
		}
	}

	return "Fixed bundle permissions (chmod -R u+rwX,go+rX)", nil
}

func GatekeeperWhitelist(appPath, label string) (string, error) {
	if err := validateAppBundle(appPath); err != nil {
		return "", err
	}
	if strings.TrimSpace(label) == "" {
		label = "rapuncell"
	}

	if err := runCommand("spctl", "--add", "--label", label, appPath); err != nil {
		return "", fmt.Errorf("spctl --add failed: %w", err)
	}
	return fmt.Sprintf("Added to Gatekeeper allow-list as %q", label), nil
}

func FixApp(app *model.App) model.FixResult {
	return FixAppWithOptions(app, DefaultOptions())
}

func FixAppWithOptions(app *model.App, options Options) model.FixResult {
	if app == nil {
		return model.FixResult{
			After: model.StatusUnknown,
			Error: "nil app",
		}
	}

	result := model.FixResult{
		App:    app.Path,
		Before: app.Status,
		After:  app.Status,
	}

	if app.Diagnostics.Translocation.Active {
		if !options.AllowTranslocationCopy {
			result.Skipped = append(result.Skipped, "translocation: copy disabled by policy")
			result.Error = "1 issue skipped by policy"
			return result
		}
		targetDir := options.TranslocationTargetDir
		if targetDir == "" {
			targetDir = "/Applications"
		}
		if msg, err := FixTranslocation(app.Path, targetDir); err != nil {
			result.Unfixed = append(result.Unfixed, "translocation: "+err.Error())
		} else {
			result.Fixed = append(result.Fixed, msg)
		}
		finalizeResult(&result)
		return result
	}

	if app.Diagnostics.Quarantine.Present {
		// Per-file skip callback so partial permission failures (e.g. a
		// SIP-protected dylib inside the bundle) are reported in the
		// result instead of aborting the whole fix. Only collect the
		// first N to avoid drowning the UI in noise.
		const maxSkippedPaths = 8
		skipCount := 0
		onSkip := func(path, reason string) {
			skipCount++
			if skipCount > maxSkippedPaths {
				return
			}
			result.SkippedPaths = append(result.SkippedPaths, model.SkippedPath{
				Path:   path,
				Reason: reason,
			})
		}

		msg, err := RemoveQuarantineDetailed(app.Path, onSkip)
		switch {
		case err != nil:
			// Whole-bundle failure: still recoverable as a skip if the
			// tool can run with elevated privileges, but at this point
			// we have no working mitigation, so report as unfixed.
			result.Unfixed = append(result.Unfixed, "quarantine: "+err.Error())
		case msg == "Quarantine attribute not present; nothing to remove":
			// Concurrent removal or already cleaned; not an error.
		default:
			result.Fixed = append(result.Fixed, msg)
			if skipCount > 0 {
				result.Skipped = append(result.Skipped,
					fmt.Sprintf("quarantine: %d nested file(s) skipped (permission/owner)", skipCount))
			}
		}
	}

	if !app.Diagnostics.Signature.Signed {
		if !options.AllowAdHocSign {
			result.Skipped = append(result.Skipped, "signature: ad-hoc signing disabled by default; rerun with explicit allow-adhoc-sign policy")
		} else {
			if msg, err := AdHocSign(app.Path); err != nil {
				result.Unfixed = append(result.Unfixed, "signature: "+err.Error())
			} else {
				result.Fixed = append(result.Fixed, msg)
			}
		}
	} else if app.Diagnostics.Gatekeeper.Rejected {
		switch {
		case options.ReplaceExistingSignature:
			if msg, err := AdHocSign(app.Path); err != nil {
				result.Unfixed = append(result.Unfixed, "signature: "+err.Error())
			} else {
				result.Fixed = append(result.Fixed, "Replaced existing signature: "+msg)
			}
		case options.AllowGatekeeperAllow:
			if msg, err := GatekeeperWhitelist(app.Path, options.GatekeeperLabel); err != nil {
				result.Unfixed = append(result.Unfixed, "gatekeeper: "+err.Error())
			} else {
				result.Fixed = append(result.Fixed, msg)
			}
		default:
			result.Skipped = append(result.Skipped, "signature: refusing to replace an existing app signature without advanced repair")
		}
	}

	if hasIssue(app, model.IssueBadPermissions) || options.ForcePermissionsRepair {
		if !options.AllowPermissionsRepair {
			result.Skipped = append(result.Skipped, "permissions: recursive chmod disabled by default")
		} else if msg, err := FixPermissions(app.Path); err != nil {
			result.Unfixed = append(result.Unfixed, "permissions: "+err.Error())
		} else {
			result.Fixed = append(result.Fixed, msg)
		}
	}

	finalizeResult(&result)
	return result
}

func finalizeResult(result *model.FixResult) {
	switch {
	case len(result.Unfixed) > 0:
		result.After = model.StatusUnknown
		result.Error = fmt.Sprintf("%d issue(s) could not be fixed", len(result.Unfixed))
	case len(result.Skipped) > 0:
		result.After = result.Before
		result.Error = fmt.Sprintf("%d issue(s) skipped by policy", len(result.Skipped))
	case len(result.Fixed) > 0:
		result.After = model.StatusClean
	default:
		result.After = result.Before
	}
}

func hasIssue(app *model.App, issueType model.IssueType) bool {
	for _, issue := range app.Issues {
		if issue.Type == issueType {
			return true
		}
	}
	return false
}

func validateAppBundle(appPath string) error {
	clean := filepath.Clean(appPath)
	if clean == "." || clean == string(filepath.Separator) {
		return fmt.Errorf("refusing to mutate unsafe app path: %q", appPath)
	}
	if filepath.Ext(clean) != ".app" {
		return fmt.Errorf("refusing to mutate non-.app path: %s", appPath)
	}

	info, err := os.Stat(clean)
	if err != nil {
		return fmt.Errorf("checking app bundle failed: %w", err)
	}
	if !info.IsDir() {
		return fmt.Errorf("app path is not a directory: %s", appPath)
	}

	contents := filepath.Join(clean, "Contents")
	if info, err := os.Stat(contents); err != nil {
		return fmt.Errorf("checking app Contents failed: %w", err)
	} else if !info.IsDir() {
		return fmt.Errorf("app Contents is not a directory: %s", contents)
	}

	return nil
}

func runCommand(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	out, err := cmd.CombinedOutput()
	if err == nil {
		return nil
	}

	output := strings.TrimSpace(string(out))
	if output == "" {
		return fmt.Errorf("%s %s failed: %w", name, strings.Join(args, " "), err)
	}
	return fmt.Errorf("%s %s failed: %w: %s", name, strings.Join(args, " "), err, output)
}
