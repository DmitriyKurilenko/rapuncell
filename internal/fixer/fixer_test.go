package fixer

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/DmitriyKurilenko/rapuncell/internal/model"
)

func TestFixAppSkipsAdHocSignByDefault(t *testing.T) {
	app := &model.App{
		Path:   filepath.Join(t.TempDir(), "Broken.app"),
		Status: model.StatusBadSignature,
		Diagnostics: model.Diagnostics{
			Signature: model.SignatureInfo{Signed: false},
		},
		Issues: []model.Issue{
			{Type: model.IssueBadSignature, Fixable: true},
		},
	}

	result := FixApp(app)

	if len(result.Fixed) != 0 {
		t.Fatalf("expected no fixes, got %v", result.Fixed)
	}
	if len(result.Unfixed) != 0 {
		t.Fatalf("expected no command failures, got %v", result.Unfixed)
	}
	if len(result.Skipped) != 1 {
		t.Fatalf("expected one skipped policy action, got %v", result.Skipped)
	}
	if !strings.Contains(result.Skipped[0], "ad-hoc signing disabled") {
		t.Fatalf("expected skipped ad-hoc signing, got %q", result.Skipped[0])
	}
	if result.After != model.StatusBadSignature {
		t.Fatalf("expected status to remain bad_signature, got %s", result.After)
	}
}

func TestFixAppRefusesToReplaceExistingSignature(t *testing.T) {
	app := &model.App{
		Path:   filepath.Join(t.TempDir(), "Rejected.app"),
		Status: model.StatusBlocked,
		Diagnostics: model.Diagnostics{
			Gatekeeper: model.GatekeeperInfo{Rejected: true},
			Signature:  model.SignatureInfo{Signed: true},
		},
		Issues: []model.Issue{
			{Type: model.IssueGatekeeperBlocked, Fixable: true},
		},
	}

	result := FixAppWithOptions(app, Options{AllowAdHocSign: true})

	if len(result.Fixed) != 0 {
		t.Fatalf("expected no signature replacement, got %v", result.Fixed)
	}
	if len(result.Unfixed) != 0 {
		t.Fatalf("expected no command failures, got %v", result.Unfixed)
	}
	if len(result.Skipped) != 1 {
		t.Fatalf("expected one skipped policy action, got %v", result.Skipped)
	}
	if !strings.Contains(result.Skipped[0], "refusing to replace") {
		t.Fatalf("expected refusal to replace existing signature, got %q", result.Skipped[0])
	}
	if result.After != model.StatusBlocked {
		t.Fatalf("expected status to remain blocked, got %s", result.After)
	}
}

func TestAdvancedOptionsEnableExplicitRepairActions(t *testing.T) {
	options := AdvancedOptions()

	if !options.AllowAdHocSign {
		t.Fatal("expected advanced repair to allow ad-hoc signing")
	}
	if !options.ReplaceExistingSignature {
		t.Fatal("expected advanced repair to allow signature replacement")
	}
	if !options.AllowPermissionsRepair || !options.ForcePermissionsRepair {
		t.Fatal("expected advanced repair to force permission repair")
	}
	if !options.AllowTranslocationCopy {
		t.Fatal("expected advanced repair to preserve translocation copy")
	}
}

func TestFixAppDoesNotChmodWithoutPermissionIssue(t *testing.T) {
	app := &model.App{
		Path:   filepath.Join(t.TempDir(), "Cleanish.app"),
		Status: model.StatusClean,
		Diagnostics: model.Diagnostics{
			Signature: model.SignatureInfo{Signed: true},
		},
	}

	result := FixAppWithOptions(app, Options{AllowPermissionsRepair: true})

	if len(result.Fixed) != 0 {
		t.Fatalf("expected no chmod fix without bad_permissions issue, got %v", result.Fixed)
	}
	if len(result.Unfixed) != 0 {
		t.Fatalf("expected no command failures, got %v", result.Unfixed)
	}
	if len(result.Skipped) != 0 {
		t.Fatalf("expected no skipped actions, got %v", result.Skipped)
	}
	if result.After != model.StatusClean {
		t.Fatalf("expected status to remain clean, got %s", result.After)
	}
}

func TestFixAppNilReturnsError(t *testing.T) {
	result := FixApp(nil)

	if result.Error == "" {
		t.Fatal("expected nil app error")
	}
	if result.After != model.StatusUnknown {
		t.Fatalf("expected unknown status, got %s", result.After)
	}
}

func TestMutatingActionsRejectUnsafePathsBeforeCommand(t *testing.T) {
	tests := []struct {
		name string
		run  func(string) (string, error)
	}{
		{name: "quarantine", run: RemoveQuarantine},
		{name: "ad-hoc sign", run: AdHocSign},
		{name: "permissions", run: FixPermissions},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := tt.run("/"); err == nil {
				t.Fatal("expected unsafe path rejection")
			}
		})
	}
}

func TestIsPermissionDeniedRecognisesXattrErrnoOne(t *testing.T) {
	cases := []struct {
		err  error
		want bool
	}{
		{nil, false},
		{errStr("xattr: /Applications/Foo.app/Contents/_CodeSignature/CodeResources: [Errno 1] Operation not permitted"), true},
		{errStr("xattr: foo: Operation not permitted"), true},
		{errStr("xattr: foo: Permission denied"), true},
		{errStr("xattr: foo: No such xattr"), false},
		{errStr("xattr: foo: [Errno 22] Invalid argument"), false},
	}
	for _, tc := range cases {
		if got := isPermissionDenied(tc.err); got != tc.want {
			t.Fatalf("isPermissionDenied(%q) = %v, want %v", tc.err, got, tc.want)
		}
	}
}

func TestIsAttrMissingRecognisesXattrMisses(t *testing.T) {
	cases := []struct {
		err  error
		want bool
	}{
		{nil, false},
		{errStr("xattr: foo: No such xattr"), true},
		{errStr("xattr: foo: attribute not found"), true},
		{errStr("xattr: foo: [Errno 1] Operation not permitted"), false},
	}
	for _, tc := range cases {
		if got := isAttrMissing(tc.err); got != tc.want {
			t.Fatalf("isAttrMissing(%q) = %v, want %v", tc.err, got, tc.want)
		}
	}
}

func TestRemoveQuarantineDetailedNoAttrIsNoop(t *testing.T) {
	appPath := makeFakeApp(t)
	msg, err := RemoveQuarantineDetailed(appPath, nil)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if msg != "Quarantine attribute not present; nothing to remove" {
		t.Fatalf("unexpected message: %q", msg)
	}
}

func TestRemoveQuarantineDetailedRemovesRealAttr(t *testing.T) {
	if _, err := exec.LookPath("xattr"); err != nil {
		t.Skip("xattr not available")
	}
	appPath := makeFakeApp(t)
	if err := exec.Command("xattr", "-w", quarantineAttr, "0083;60b8e87b;Safari;|com.apple.Safari", appPath).Run(); err != nil {
		t.Skipf("xattr -w failed (likely SIP): %v", err)
	}

	var skipped []string
	msg, err := RemoveQuarantineDetailed(appPath, func(p, r string) {
		skipped = append(skipped, p)
	})
	if err != nil {
		t.Fatalf("expected success, got %v", err)
	}
	if !strings.Contains(msg, "Removed quarantine attribute") {
		t.Fatalf("unexpected message: %q", msg)
	}

	out, err := exec.Command("xattr", "-l", appPath).Output()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(out), quarantineAttr) {
		t.Fatalf("quarantine attribute still present:\n%s", out)
	}
	if len(skipped) != 0 {
		t.Logf("non-fatal skip callbacks: %v", skipped)
	}
}

func TestRemoveQuarantineDetailedPartialOnMixedOwnership(t *testing.T) {
	if _, err := exec.LookPath("xattr"); err != nil {
		t.Skip("xattr not available")
	}
	if os.Geteuid() != 0 {
		t.Skip("requires root to fabricate unmodifiable nested file")
	}
	appPath := makeFakeApp(t)
	if err := exec.Command("xattr", "-w", quarantineAttr, "0083;60b8e87b;Safari;|com.apple.Safari", appPath).Run(); err != nil {
		t.Skipf("xattr -w failed: %v", err)
	}

	// Make a nested file immutable so subsequent xattr -d fails with EPERM
	// even for root. (chflags is the only way to do this on macOS.)
	nested := filepath.Join(appPath, "Contents", "MacOS", "Fake")
	if err := exec.Command("chflags", "uchg", nested).Run(); err != nil {
		t.Skipf("chflags uchg failed: %v", err)
	}
	t.Cleanup(func() {
		_ = exec.Command("chflags", "nouchg", nested).Run()
	})

	var skippedPaths []string
	_, err := RemoveQuarantineDetailed(appPath, func(p, _ string) {
		skippedPaths = append(skippedPaths, p)
	})
	if err != nil {
		t.Fatalf("partial removal should not error: %v", err)
	}
	if len(skippedPaths) == 0 {
		t.Fatal("expected at least one skipped path for the immutable file")
	}
	// Outer .app quarantine must have been removed even when the nested
	// file could not be touched.
	out, _ := exec.Command("xattr", "-l", appPath).Output()
	if strings.Contains(string(out), quarantineAttr) {
		t.Fatalf("outer quarantine should be removed; xattr output:\n%s", out)
	}
}

type errStr string

func (e errStr) Error() string { return string(e) }

func makeFakeApp(t *testing.T) string {
	t.Helper()
	tmp := t.TempDir()
	appPath := filepath.Join(tmp, "Fake.app")
	contents := filepath.Join(appPath, "Contents", "MacOS")
	if err := os.MkdirAll(contents, 0o755); err != nil {
		t.Fatal(err)
	}
	plist := `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
	<key>CFBundleIdentifier</key><string>com.example.fake</string>
	<key>CFBundleName</key><string>Fake</string>
</dict></plist>`
	if err := os.WriteFile(filepath.Join(appPath, "Contents", "Info.plist"), []byte(plist), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(contents, "Fake"), []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return appPath
}
