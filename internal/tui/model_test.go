package tui

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/DmitriyKurilenko/rapuncell/internal/fixer"
	"github.com/DmitriyKurilenko/rapuncell/internal/inspector"
	"github.com/DmitriyKurilenko/rapuncell/internal/model"
)

func TestFilteredAppsKeepsFilterAfterLeavingFilterMode(t *testing.T) {
	m := NewModel(nil)
	m.apps = []*model.App{
		{Name: "Alpha", BundleID: "com.example.alpha"},
		{Name: "Beta", BundleID: "com.example.beta"},
		{Name: "Gamma", BundleID: "com.example.gamma"},
	}
	m.filter.SetValue("be")
	m.filterMode = false

	apps := m.filteredApps()
	if len(apps) != 1 {
		t.Fatalf("expected one filtered app, got %d", len(apps))
	}
	if apps[0].Name != "Beta" {
		t.Fatalf("expected Beta, got %s", apps[0].Name)
	}
}

func TestRealIndexUsesActiveFilterAfterLeavingFilterMode(t *testing.T) {
	m := NewModel(nil)
	m.apps = []*model.App{
		{Name: "Alpha", BundleID: "com.example.alpha"},
		{Name: "Beta", BundleID: "com.example.beta"},
		{Name: "Gamma", BundleID: "com.example.gamma"},
	}
	m.filter.SetValue("be")
	m.filterMode = false

	apps := m.filteredApps()
	idx := m.realIndex(apps, 0)
	if idx != 1 {
		t.Fatalf("expected filtered cursor to map to original index 1, got %d", idx)
	}
}

func TestRenderAppTableShowsOperationalColumns(t *testing.T) {
	apps := []*model.App{
		{
			Name:     "Alpha",
			BundleID: "com.example.alpha",
			Version:  "1.0",
			Status:   model.StatusBadSignature,
			Issues: []model.Issue{
				{Type: model.IssueBadSignature, Description: "Application is unsigned", Fixable: true},
			},
		},
	}

	out := RenderAppTable(apps, 0, 0, 100, 8)
	for _, want := range []string{"SEL", "STATUS", "APP", "VER", "ISSUES", "Alpha", "SIG", "bad_signature"} {
		if !strings.Contains(out, want) {
			t.Fatalf("expected table output to contain %q:\n%s", want, out)
		}
	}
}

func TestRenderAppTableDoesNotContainBundleColumn(t *testing.T) {
	apps := []*model.App{
		{
			Name:     "Alpha",
			BundleID: "com.example.alpha",
			Version:  "1.0",
			Status:   model.StatusClean,
		},
	}

	out := RenderAppTable(apps, 0, 0, 160, 8)
	if strings.Contains(out, "BUNDLE") {
		t.Fatalf("table should not contain a BUNDLE column:\n%s", out)
	}
	if strings.Contains(out, "com.example.alpha") {
		t.Fatalf("table should not render bundle id in the main row:\n%s", out)
	}
}

func TestRenderAppTableColumnsStayAlignedWithUnicode(t *testing.T) {
	apps := []*model.App{
		{Name: "Alpha", Version: "1.0", Status: model.StatusClean},
		{Name: "Бета с длинным именем и юникодом", Version: "2.0.0-beta", Status: model.StatusQuarantine},
		{Name: "Gamma", Version: "0.1", Status: model.StatusBadSignature},
	}

	out := RenderAppTable(apps, 0, 0, 120, 8)
	lines := strings.Split(out, "\n")
	if len(lines) < 4 {
		t.Fatalf("expected at least 4 lines (header + divider + 3 apps), got %d:\n%s", len(lines), out)
	}

	// Header, divider, and every data row must have the same visible
	// width. This is the regression check for the «съезжающие колонки»
	// bug: in the old implementation header/rows had different widths
	// because padding was byte-based.
	headerWidth := lipgloss.Width(lines[0])
	dividerWidth := lipgloss.Width(lines[1])
	if headerWidth != dividerWidth {
		t.Fatalf("header width %d != divider width %d:\n%s", headerWidth, dividerWidth, out)
	}
	for i := 2; i < len(lines); i++ {
		w := lipgloss.Width(lines[i])
		if w != headerWidth {
			t.Fatalf("row %d width %d != header width %d:\n%s\nline=%q", i, w, headerWidth, out, lines[i])
		}
	}
}

func TestRenderAdvancedConfirmShowsDangerousActions(t *testing.T) {
	apps := []*model.App{
		{
			Name:     "Rejected",
			Status:   model.StatusBlocked,
			Selected: true,
			Diagnostics: model.Diagnostics{
				Gatekeeper: model.GatekeeperInfo{Rejected: true},
				Signature:  model.SignatureInfo{Signed: true},
			},
		},
	}

	out := RenderAdvancedConfirm(apps)
	for _, want := range []string{"Advanced repair", "replace existing signatures", "recursive permission repair"} {
		if !strings.Contains(out, want) {
			t.Fatalf("expected advanced confirm to contain %q:\n%s", want, out)
		}
	}
}

func TestUpdateResultsEnterReturnsToMainWithoutRescan(t *testing.T) {
	m := NewModel(nil)
	m.apps = []*model.App{
		{Path: "/Applications/Alpha.app", Name: "Alpha", Status: model.StatusQuarantine},
		{Path: "/Applications/Beta.app", Name: "Beta", Status: model.StatusClean},
	}
	m.results = []model.FixResult{
		{App: "/Applications/Alpha.app", Fixed: []string{"Removed quarantine attribute"}},
	}
	m.screen = screenResults
	m.inspected = len(m.apps)
	m.inspecting = false

	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	updated := next.(Model)
	if updated.screen != screenMain {
		t.Fatalf("expected screenMain after Enter on results, got %v", updated.screen)
	}
	if !updated.inspecting {
		// Re-inspection of the changed app should be scheduled.
		t.Fatal("expected inspecting=true to re-inspect changed apps")
	}
	if updated.inspectionTotal != 1 {
		t.Fatalf("expected 1 re-inspection (only Alpha was fixed), got %d", updated.inspectionTotal)
	}
	if updated.results != nil {
		t.Fatal("expected results to be cleared on return")
	}
}

func TestReinspectionUpdatesAppAndCompletesInspecting(t *testing.T) {
	// Полный сценарий: после Enter на results, m.inspecting=true и
	// запланирована одна реинспекция. Когда appInspectedMsg приходит —
	// приложение обновляется в m.apps, флаг inspecting сбрасывается.
	m := NewModel(nil)
	m.apps = []*model.App{
		{Path: "/Applications/Alpha.app", Name: "Alpha", Status: model.StatusQuarantine},
		{Path: "/Applications/Beta.app", Name: "Beta", Status: model.StatusClean},
	}
	m.results = []model.FixResult{
		{App: "/Applications/Alpha.app", Fixed: []string{"Removed quarantine attribute"}},
	}
	m.screen = screenResults
	m.inspected = 2
	m.inspecting = false

	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = next.(Model)
	if m.inspectionTotal != 1 {
		t.Fatalf("expected inspectionTotal=1, got %d", m.inspectionTotal)
	}

	// Пришла реинспекция для Alpha — должна обновить приложение и
	// завершить фазу inspecting.
	updated := &model.App{
		Path: "/Applications/Alpha.app", Name: "Alpha", Status: model.StatusClean,
		Issues: []model.Issue{},
	}
	next, _ = m.Update(appInspectedMsg{idx: 0, app: updated})
	m = next.(Model)
	if m.inspecting {
		t.Fatal("inspecting should be false after re-inspection completes")
	}
	if m.apps[0].Status != model.StatusClean {
		t.Fatalf("expected Alpha status to be Clean after re-inspection, got %d", m.apps[0].Status)
	}
	if m.apps[1].Status != model.StatusClean {
		t.Fatalf("Beta should remain unchanged, got %d", m.apps[1].Status)
	}
}

func TestEnterWithoutChangesSkipsInspection(t *testing.T) {
	// Если ни одно приложение не было фактически изменено (всё
	// пропущено политикой), Enter сразу возвращает на main без
	// реинспекции — иначе пользователь будет ждать бесполезный
	// прогресс-бар.
	m := NewModel(nil)
	m.apps = []*model.App{
		{Path: "/Applications/Alpha.app", Name: "Alpha", Status: model.StatusBadSignature},
	}
	m.results = []model.FixResult{
		{App: "/Applications/Alpha.app", Skipped: []string{"ad-hoc signing disabled"}},
	}
	m.screen = screenResults

	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	updated := next.(Model)
	if updated.inspecting {
		t.Fatal("inspecting should be false when no apps were actually fixed")
	}
	if updated.inspectionTotal != 0 {
		t.Fatalf("expected inspectionTotal=0, got %d", updated.inspectionTotal)
	}
}

func TestReinspectionFlowEndToEnd(t *testing.T) {
	// Полный сценарий, который не работал у пользователя: после fix
	// (через safe fix) статус приложения в таблице должен
	// обновиться после возврата на main. До фикса m.apps[0] имел
	// Status=Quarantine, после реинспекции — должен быть Clean.
	if _, err := exec.LookPath("xattr"); err != nil {
		t.Skip("xattr not available")
	}

	tmp := t.TempDir()
	appPath := filepath.Join(tmp, "Alpha.app")
	contents := filepath.Join(appPath, "Contents")
	macos := filepath.Join(contents, "MacOS")
	if err := os.MkdirAll(macos, 0o755); err != nil {
		t.Fatal(err)
	}
	plist := `<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0"><dict>
<key>CFBundleIdentifier</key><string>com.example.alpha</string>
<key>CFBundleName</key><string>Alpha</string>
<key>CFBundleShortVersionString</key><string>1.0.0</string>
</dict></plist>`
	if err := os.WriteFile(filepath.Join(contents, "Info.plist"), []byte(plist), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(macos, "Alpha"), []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := exec.Command("xattr", "-w", "com.apple.quarantine", "0083;60b8e87b;Safari;|com.apple.Safari", appPath).Run(); err != nil {
		t.Skipf("xattr -w failed: %v", err)
	}

	// Сценарий: модель с одним приложением, у которого quarantine.
	m := NewModel(nil)
	m.apps = []*model.App{
		{
			Path:   appPath,
			Name:   "Alpha",
			Status: model.StatusQuarantine,
			Diagnostics: model.Diagnostics{
				Quarantine: model.QuarantineInfo{Present: true},
			},
		},
	}
	fixResult := fixer.FixApp(m.apps[0])
	if len(fixResult.Fixed) == 0 {
		t.Fatalf("expected fixer to remove quarantine, got result: %+v", fixResult)
	}
	m.results = []model.FixResult{
		{
			App:   appPath,
			Fixed: fixResult.Fixed,
		},
	}
	m.screen = screenResults

	// Шаг 1: Enter на results — должен перейти на main и поставить
	// inspecting=true с inspectionTotal=1.
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = next.(Model)
	if m.screen != screenMain {
		t.Fatalf("expected screenMain, got %d", m.screen)
	}
	if !m.inspecting || m.inspectionTotal != 1 {
		t.Fatalf("expected inspecting=true inspectionTotal=1, got inspecting=%v total=%d", m.inspecting, m.inspectionTotal)
	}

	// Шаг 2: приходит appInspectedMsg с новым состоянием (без карантина).
	// Поле Status в m.apps[0] должно обновиться.
	refreshed := inspector.Inspect(appPath)
	next, _ = m.Update(appInspectedMsg{idx: 0, app: refreshed})
	m = next.(Model)
	if m.inspecting {
		t.Fatalf("inspecting should be false after re-inspection completes; inspected=%d total=%d", m.inspected, m.inspectionTotal)
	}
	if m.inspected != 1 {
		t.Fatalf("expected inspected=1, got %d", m.inspected)
	}
	if m.apps[0].Status == model.StatusQuarantine {
		t.Fatalf("expected status to be updated, but it's still %d (quarantine)", m.apps[0].Status)
	}
}

func TestUserScenarioFullFlow(t *testing.T) {
	// Имитация полного пользовательского флоу:
	// 1. Старт → pathsMsg → appInspectedMsg
	// 2. Space (выделение) → F (safe fix) → Enter (подтверждение)
	// 3. Реальный fixer снимает quarantine.
	// 4. progressMsg → screenResults
	// 5. Enter (возврат) → screenMain + scheduled re-inspection
	// 6. appInspectedMsg с обновлёнными данными
	// 7. Проверка: m.apps[0].Diagnostics.Quarantine.Present == false
	if _, err := exec.LookPath("xattr"); err != nil {
		t.Skip("xattr not available")
	}

	tmp := t.TempDir()
	appPath := filepath.Join(tmp, "Alpha.app")
	contents := filepath.Join(appPath, "Contents")
	macos := filepath.Join(contents, "MacOS")
	if err := os.MkdirAll(macos, 0o755); err != nil {
		t.Fatal(err)
	}
	plist := `<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0"><dict>
<key>CFBundleIdentifier</key><string>com.example.alpha</string>
<key>CFBundleName</key><string>Alpha</string>
<key>CFBundleShortVersionString</key><string>1.0.0</string>
</dict></plist>`
	if err := os.WriteFile(filepath.Join(contents, "Info.plist"), []byte(plist), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(macos, "Alpha"), []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := exec.Command("xattr", "-w", "com.apple.quarantine", "0083;60b8e87b;Safari;|com.apple.Safari", appPath).Run(); err != nil {
		t.Skipf("xattr -w failed: %v", err)
	}

	m := NewModel([]string{tmp})
	// Сразу прокидываем pathsMsg (как будто scan завершился).
	next, _ := m.Update(pathsMsg{paths: []string{appPath}})
	m = next.(Model)
	// Имитация appInspectedMsg.
	initial := inspector.Inspect(appPath)
	next, _ = m.Update(appInspectedMsg{idx: 0, app: initial})
	m = next.(Model)
	if m.screen != screenMain {
		t.Fatalf("expected screenMain after first inspection, got %d", m.screen)
	}
	if !m.apps[0].Diagnostics.Quarantine.Present {
		t.Fatal("quarantine should be present initially")
	}

	// 2. Space → выделение
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{' '}})
	m = next.(Model)
	if !m.apps[0].Selected {
		t.Fatal("expected app to be selected after Space")
	}

	// 3. F → screenConfirm
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'f'}})
	m = next.(Model)
	if m.screen != screenConfirm {
		t.Fatalf("expected screenConfirm after F, got %d", m.screen)
	}

	// 4. Enter → screenProgress (fix запущен)
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = next.(Model)
	if m.screen != screenProgress {
		t.Fatalf("expected screenProgress after confirm Enter, got %d", m.screen)
	}

	// 5. Реально запускаем fixer (как делает doFixWithOptions).
	results := fixer.FixApps(m.apps, 1)
	next, _ = m.Update(progressMsg{done: true, results: results})
	m = next.(Model)
	if m.screen != screenResults {
		t.Fatalf("expected screenResults after fix completes, got %d", m.screen)
	}
	if len(results) == 0 || len(results[0].Fixed) == 0 {
		t.Fatalf("expected at least one fix; got %+v", results)
	}

	// 6. Enter → возврат на main + реинспекция запланирована
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = next.(Model)
	if m.screen != screenMain {
		t.Fatalf("expected screenMain after Enter on results, got %d", m.screen)
	}
	if !m.inspecting || m.inspectionTotal != 1 {
		t.Fatalf("expected inspecting=true inspectionTotal=1, got inspecting=%v total=%d", m.inspecting, m.inspectionTotal)
	}

	// 7. Пришла реинспекция — после настоящего fix quarantine должен
	// отсутствовать в диагностике.
	refreshed := inspector.Inspect(appPath)
	next, _ = m.Update(appInspectedMsg{idx: 0, app: refreshed})
	m = next.(Model)
	if m.inspecting {
		t.Fatalf("inspecting should be false, got true; inspected=%d", m.inspected)
	}
	if m.apps[0].Diagnostics.Quarantine.Present {
		t.Fatalf("BUG: quarantine still present after re-inspection: %+v", m.apps[0].Diagnostics)
	}
}

func TestUpdateResultsRTriggersRescan(t *testing.T) {
	m := NewModel(nil)
	m.apps = []*model.App{
		{Path: "/Applications/Alpha.app", Name: "Alpha"},
	}
	m.results = []model.FixResult{
		{App: "/Applications/Alpha.app", Fixed: []string{"x"}},
	}
	m.screen = screenResults
	m.inspected = 1
	m.inspecting = false

	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	updated := next.(Model)
	if updated.screen != screenProgress {
		t.Fatalf("expected screenProgress after r on results, got %v", updated.screen)
	}
	if cmd == nil {
		t.Fatal("expected a rescan command to be scheduled")
	}
	if len(updated.apps) != 0 {
		t.Fatal("expected apps to be cleared before rescan")
	}
}

func TestUpdateResultsQQuits(t *testing.T) {
	m := NewModel(nil)
	m.screen = screenResults

	// ctrl+c is part of the Q binding.
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	_ = next
	if cmd == nil {
		t.Fatal("expected quit command on ctrl+c from results screen")
	}
}

func TestUpdateMainEscClearsFilterInsteadOfQuitting(t *testing.T) {
	m := NewModel(nil)
	m.screen = screenMain
	m.filter.SetValue("alpha")
	m.apps = []*model.App{{Name: "Alpha"}}

	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	updated := next.(Model)
	if updated.filter.Value() != "" {
		t.Fatalf("expected filter to be cleared, got %q", updated.filter.Value())
	}
}

func TestUpdateMainQuestionOpensHelp(t *testing.T) {
	m := NewModel(nil)
	m.screen = screenMain

	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}})
	updated := next.(Model)
	if updated.screen != screenHelp {
		t.Fatalf("expected screenHelp after '?', got %v", updated.screen)
	}
}

func TestSpinnerAdvancesOnlyWhileInspecting(t *testing.T) {
	m := NewModel(nil)
	m.inspecting = true
	m.spinnerFrame = 0
	m.phase = "scan"

	// Первый tick — spinner должен продвинуться и вернуть следующий tick.
	next, cmd := m.Update(spinnerTickMsg(time.Now()))
	m = next.(Model)
	if m.spinnerFrame != 1 {
		t.Fatalf("expected spinnerFrame=1, got %d", m.spinnerFrame)
	}
	if cmd == nil {
		t.Fatal("expected tick cmd to be re-scheduled while inspecting")
	}

	// Если не inspecting — spinner не двигается, tick не перезапускается.
	m.inspecting = false
	next, cmd = m.Update(spinnerTickMsg(time.Now()))
	m = next.(Model)
	if m.spinnerFrame != 1 {
		t.Fatalf("spinner should not advance when not inspecting; got %d", m.spinnerFrame)
	}
	if cmd != nil {
		t.Fatal("expected no tick cmd when not inspecting")
	}
}

func TestProgressScreenRendersSpinner(t *testing.T) {
	// Smoke-тест: viewProgress не падает и содержит базовые метки.
	m := NewModel(nil)
	m.progressMsg = "Fixing 3 app(s)..."
	m.inspected = 1
	m.inspectionTotal = 3
	m.phase = "fix"
	m.spinnerFrame = 2
	m.width = 100

	out := m.viewProgress()
	for _, want := range []string{"rapuncell", "Fixing 3", "1/3", "phase: fix"} {
		if !strings.Contains(out, want) {
			t.Fatalf("expected progress screen to contain %q:\n%s", want, out)
		}
	}
}
