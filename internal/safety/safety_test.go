package safety_test

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestInspectorPackageDoesNotContainMutatingCommands(t *testing.T) {
	root := repoRoot(t)
	inspectorDir := filepath.Join(root, "internal", "inspector")
	entries, err := os.ReadDir(inspectorDir)
	if err != nil {
		t.Fatal(err)
	}

	forbidden := []string{
		`"--force"`,
		`"--deep"`,
		`"--sign"`,
		`"--remove-signature"`,
		`"--add"`,
		`"--master-disable"`,
		`"-cr"`,
		`"-convert"`,
		`"chmod"`,
		`"ditto"`,
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		path := filepath.Join(inspectorDir, entry.Name())
		body := readFile(t, path)
		for _, token := range forbidden {
			if strings.Contains(body, token) {
				t.Fatalf("inspector must stay read-only; found %s in %s", token, path)
			}
		}
	}
}

func TestDangerousRecoveryScriptIsNotShipped(t *testing.T) {
	root := repoRoot(t)
	path := filepath.Join(root, "scripts", "fix-broken-apps.sh")
	if _, err := os.Stat(path); err == nil {
		t.Fatalf("dangerous recovery script must not be shipped: %s", path)
	} else if !os.IsNotExist(err) {
		t.Fatal(err)
	}
}

func TestFixerDoesNotExposeGlobalGatekeeperOrSignatureRemoval(t *testing.T) {
	root := repoRoot(t)
	body := readFile(t, filepath.Join(root, "internal", "fixer", "actions.go"))
	forbidden := []string{
		"--master-disable",
		"--remove-signature",
		`"sudo", "spctl"`,
		`"chmod", "777"`,
		`"chown"`,
	}
	for _, token := range forbidden {
		if strings.Contains(body, token) {
			t.Fatalf("dangerous fixer surface found: %s", token)
		}
	}
}

func TestFixerDoesNotClearAllXattrs(t *testing.T) {
	root := repoRoot(t)
	body := readFile(t, filepath.Join(root, "internal", "fixer", "actions.go"))
	// Surgical removal: only `xattr -d com.apple.quarantine` is allowed.
	// The legacy `xattr -cr` clears all attributes, which can strip
	// non-quarantine metadata (e.g. com.apple.provenance) that the
	// user did not intend to remove.
	if strings.Contains(body, `"xattr", "-cr"`) {
		t.Fatalf("fixer must not use 'xattr -cr'; use 'xattr -d com.apple.quarantine' instead")
	}
	if !strings.Contains(body, `quarantineAttr`) || !strings.Contains(body, `"xattr", "-d"`) {
		t.Fatalf("fixer must use surgical 'xattr -d com.apple.quarantine' on every removal")
	}
}

func TestTuiPackageDoesNotInvokeMutatingCommands(t *testing.T) {
	root := repoRoot(t)
	tuiDir := filepath.Join(root, "internal", "tui")
	entries, err := os.ReadDir(tuiDir)
	if err != nil {
		t.Fatal(err)
	}

	// TUI отвечает только за визуализацию. Любые мутирующие команды
	// должны идти через internal/fixer. Это страховка от случайной
	// интеграции низкоуровневых команд в UI.
	forbidden := []string{
		`"xattr"`,
		`"codesign"`,
		`"spctl"`,
		`"chmod"`,
		`"ditto"`,
		`"plutil"`,
		`"otool"`,
		`"file"`,
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		path := filepath.Join(tuiDir, entry.Name())
		body := readFile(t, path)
		for _, token := range forbidden {
			if strings.Contains(body, token) {
				t.Fatalf("TUI must not invoke mutating/low-level commands directly; found %s in %s", token, path)
			}
		}
	}
}

func TestTuiPackageEmbedsLogoTxtFromInternalTui(t *testing.T) {
	// Логотип rapuncell встраивается через //go:embed. Если кто-то
	// переместит logo.txt в корень проекта, embed-директива
	// сломается. Этот тест ловит такую регрессию.
	root := repoRoot(t)
	if _, err := os.Stat(filepath.Join(root, "internal", "tui", "logo.txt")); err != nil {
		t.Fatalf("expected embedded logo at internal/tui/logo.txt: %v", err)
	}
}

func TestLogoEmbedUsedInCode(t *testing.T) {
	// Защита от «логотип лежит в internal/tui/, но код его не
	// использует» — должен быть реальный //go:embed logo.txt.
	root := repoRoot(t)
	body := readFile(t, filepath.Join(root, "internal", "tui", "logo.go"))
	if !strings.Contains(body, `//go:embed logo.txt`) {
		t.Fatalf("expected //go:embed logo.txt in internal/tui/logo.go")
	}
}

func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}
