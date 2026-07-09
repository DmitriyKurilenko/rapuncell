package tui

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/DmitriyKurilenko/rapuncell/internal/model"
	"github.com/charmbracelet/lipgloss"
)

func RenderAppList(apps []*model.App, cursor int, offset int) string {
	return RenderAppTable(apps, cursor, offset, 96, 25)
}

func RenderAppListFull(apps []*model.App) string {
	return RenderAppTable(apps, 0, 0, 96, len(apps))
}

func RenderMainHeader(allApps []*model.App, visibleCount int, filterValue, filterView string, filterMode bool, progressLine string, width int) string {
	if width < 72 {
		width = 72
	}

	left := titleStyle.Render("rapuncell") + " " + subtitleStyle.Render("macOS app diagnostics")
	right := countStyle.Render(fmt.Sprintf("%d apps / %d visible / %d selected", len(allApps), visibleCount, countSelected(allApps)))
	top := lipgloss.JoinHorizontal(lipgloss.Top, left, flexibleGap(width, left, right), right)

	summary := RenderStatusSummary(allApps)
	if filterMode {
		summary += "  " + filterStyle.Render("filter "+filterView)
	} else if filterValue != "" {
		summary += "  " + statusInfo.Render("filter: "+filterValue)
	}
	if progressLine != "" {
		summary += "\n" + statusInfo.Render(progressLine)
	}

	return headerStyle.Width(width).Render(lipgloss.JoinVertical(lipgloss.Left, top, summary))
}

func RenderStatusSummary(apps []*model.App) string {
	counts := countStatuses(apps)
	parts := []string{
		statusClean.Render(fmt.Sprintf("clean %d", counts[model.StatusClean])),
		statusQuarantine.Render(fmt.Sprintf("quarantine %d", counts[model.StatusQuarantine])),
		statusBlocked.Render(fmt.Sprintf("blocked %d", counts[model.StatusBlocked])),
		statusWarn.Render(fmt.Sprintf("signature %d", counts[model.StatusBadSignature])),
		statusDamaged.Render(fmt.Sprintf("damaged %d", counts[model.StatusDamaged])),
		statusNeutral.Render(fmt.Sprintf("unknown %d", counts[model.StatusUnknown])),
	}
	if counts[model.StatusTranslocation] > 0 {
		parts = append(parts, statusWarn.Render(fmt.Sprintf("translocation %d", counts[model.StatusTranslocation])))
	}
	return strings.Join(parts, "  ")
}

func RenderAppTable(apps []*model.App, cursor, offset, width, height int) string {
	// Делегируем новому column-based рендереру. Старая реализация
	// жила в этом же файле и страдала от байтового `%-*s`-паддинга,
	// из-за чего колонки «съезжали» при CJK/Unicode/ANSI-цвете.
	// См. internal/tui/table.go.
	return renderAppTableImpl(apps, cursor, offset, width, height)
}

func RenderDetail(app *model.App) string {
	if app == nil {
		return panelStyle.Render("Select an app to view details.")
	}

	d := app.Diagnostics
	var lines []string

	title := fmt.Sprintf("%s  %s", statusBadge(app.Status), truncate(app.Name, 56))
	lines = append(lines, detailTitleStyle.Render(title))
	lines = append(lines, subtitleStyle.Render(truncate(app.Path, 64)))
	lines = append(lines, "")

	overview := []string{
		detailLine("Status", app.Status.String()),
		detailLine("Bundle ID", valueOr(app.BundleID, "-")),
		detailLine("Version", valueOr(app.Version, "-")),
		detailLine("Architecture", valueOr(strings.Join(d.Structure.Architectures, ", "), "-")),
	}
	lines = append(lines, section("Overview", overview)...)
	lines = append(lines, "")
	lines = append(lines, section("Issues", renderIssues(app))...)
	lines = append(lines, "")
	lines = append(lines, section("Diagnostics", renderDiagnostics(d))...)
	lines = append(lines, "")
	lines = append(lines, section("Fix Policy", renderFixPolicy(app))...)

	return panelStyle.Width(74).Render(lipgloss.JoinVertical(lipgloss.Left, lines...))
}

func RenderProgress(current, total int, message string) string {
	if total == 0 {
		return ""
	}
	bar, pct := progressBar(current, total, 36)
	return fmt.Sprintf("%s %3d%%  %s", bar, pct, detailValueStyle.Render(message))
}

func RenderProgressScreen(message string, current, total, width int, spinnerFrame int, phase string) string {
	if width < 72 {
		width = 72
	}
	frame := ""
	if len(spinnerFrames) > 0 && spinnerFrame >= 0 {
		frame = spinnerFrames[spinnerFrame%len(spinnerFrames)]
	}
	headline := frame + "  " + message
	if frame != "" {
		headline = statusInfo.Render(frame) + "  " + message
	}

	var lines []string
	lines = append(lines, titleStyle.Render("rapuncell"), statusInfo.Render(headline))
	if total > 0 {
		bar, pct := progressBar(current, total, min(48, width-20))
		lines = append(lines, "", fmt.Sprintf("%s %d/%d (%d%%)", bar, current, total, pct))
	}
	// Подсказка, что делать нельзя во время операции.
	lines = append(lines, "", subtitleStyle.Render("Please wait, this can take a few seconds..."))
	if phase != "" {
		lines = append(lines, subtitleStyle.Render(fmt.Sprintf("phase: %s", phase)))
	}
	body := panelStyle.Width(width - 6).Render(lipgloss.JoinVertical(lipgloss.Left, lines...))

	// На широком экране показываем логотип НАД прогресс-панелью —
	// узнаваемость бренда важнее, чем «лишняя» трата 11 строк.
	// Показываем только если логотип (90 chars) помещается без
	// обрезки; иначе — обрезка делает его неузнаваемым, лучше
	// показать только прогресс-панель.
	if !HasEmbeddedLogo() || logoRawWidth > width {
		return body
	}
	return lipgloss.JoinVertical(
		lipgloss.Left,
		CenterLogo(width),
		body,
	)
}

func RenderHelp(km KeyMap, appCount, selectedCount int) string {
	line1 := fmt.Sprintf("%s/%s move   %s select   %s details   / filter   %s help",
		km.Up.Help().Key,
		km.Down.Help().Key,
		km.Space.Help().Key,
		km.Enter.Help().Key,
		km.Question.Help().Key,
	)
	line2 := fmt.Sprintf("%s fix   %s advanced   %s visible   %s rescan   %s quit   %d apps / %d sel",
		km.F.Help().Key,
		km.X.Help().Key,
		km.A.Help().Key,
		km.R.Help().Key,
		km.Q.Help().Key,
		appCount,
		selectedCount,
	)
	return helpStyle.Render(line1 + "\n" + line2)
}

func RenderHelpScreen(km KeyMap, width int) string {
	groups := []struct {
		title string
		keys  []keyWithHelp
	}{
		{
			title: "Navigation",
			keys: []keyWithHelp{
				{km.Up.Help().Key, "move cursor up"},
				{km.Down.Help().Key, "move cursor down"},
				{km.Enter.Help().Key, "open detail screen for current app"},
				{km.Esc.Help().Key, "go back / clear filter / leave help"},
				{km.Q.Help().Key, "quit"},
			},
		},
		{
			title: "Selection",
			keys: []keyWithHelp{
				{km.Space.Help().Key, "toggle selection of current app"},
				{km.A.Help().Key, "toggle selection of all visible apps"},
				{"/", "filter by name or bundle id"},
			},
		},
		{
			title: "Repair",
			keys: []keyWithHelp{
				{km.F.Help().Key, "safe fix for selected apps (removes quarantine, copies from translocation)"},
				{km.X.Help().Key, "advanced repair (ad-hoc sign, signature replace, permission repair)"},
			},
		},
		{
			title: "Scan",
			keys: []keyWithHelp{
				{km.R.Help().Key, "full rescan of /Applications and ~/Applications"},
			},
		},
		{
			title: "Help",
			keys: []keyWithHelp{
				{km.Question.Help().Key, "show this help"},
			},
		},
	}

	if width < 1 {
		width = 80
	}

	// Ширина панели: на широком терминале расширяем, чтобы вместить
	// логотип (90 chars) без обрезки. Если терминал уже logoRawWidth+4
	// — лучше отказаться от лого, чем обрезать (обрезанный логотип
	// неузнаваем и портит впечатление больше, чем текстовый заголовок).
	minForLogo := logoRawWidth + 4
	showLogo := HasEmbeddedLogo() && width >= minForLogo+2
	panelW := 76
	if showLogo {
		panelW = minForLogo
	}

	var lines []string
	if showLogo {
		// panelW - 4 = logoRawWidth, логотип вмещается без обрезки.
		lines = append(lines, RenderLogo(panelW-4))
		lines = append(lines, "")
	} else {
		lines = append(lines, titleStyle.Render("rapuncell"))
	}
	lines = append(lines, subtitleStyle.Render("Keyboard shortcuts"))
	lines = append(lines, "")

	maxKeyW := 0
	for _, g := range groups {
		for _, k := range g.keys {
			if w := lipgloss.Width(k.key); w > maxKeyW {
				maxKeyW = w
			}
		}
	}
	if maxKeyW > 14 {
		maxKeyW = 14
	}

	for _, g := range groups {
		lines = append(lines, detailTitleStyle.Render(g.title))
		for _, k := range g.keys {
			keyCol := detailValueStyle.Render(fmt.Sprintf("%-*s", maxKeyW, k.key))
			lines = append(lines, fmt.Sprintf("  %s   %s", keyCol, subtitleStyle.Render(k.desc)))
		}
		lines = append(lines, "")
	}

	lines = append(lines, subtitleStyle.Render("Safe fix: removes quarantine, copies from App Translocation."))
	lines = append(lines, subtitleStyle.Render("Advanced repair: may replace code signatures; only on explicit opt-in."))
	lines = append(lines, "")
	lines = append(lines, helpStyle.Render("esc/? back   q quit"))

	return panelStyle.Width(panelW).Render(lipgloss.JoinVertical(lipgloss.Left, lines...))
}

type keyWithHelp struct {
	key  string
	desc string
}

func RenderConfirm(apps []*model.App) string {
	selected := filterSelected(apps)
	if len(selected) == 0 {
		return panelStyle.Render("No apps selected.\n\nPress esc to go back.")
	}

	counts := countStatuses(selected)
	var names []string
	limit := min(len(selected), 10)
	for _, a := range selected[:limit] {
		names = append(names, fmt.Sprintf("  %s  %-13s  %s", selectedMark(a.Selected), plainStatus(a.Status), a.Name))
	}
	if len(selected) > limit {
		names = append(names, subtitleStyle.Render(fmt.Sprintf("  ...and %d more", len(selected)-limit)))
	}

	header := detailTitleStyle.Render(fmt.Sprintf("Safe fix %d selected app(s)", len(selected)))
	summary := fmt.Sprintf("clean %d  quarantine %d  blocked %d  damaged %d  signature %d",
		counts[model.StatusClean],
		counts[model.StatusQuarantine],
		counts[model.StatusBlocked],
		counts[model.StatusDamaged],
		counts[model.StatusBadSignature],
	)
	policy := []string{
		statusClean.Render("Default policy: remove quarantine and copy translocated apps only."),
		statusWarn.Render("Signature replacement and recursive chmod are not part of safe fix."),
	}
	if selectionNeedsAdHocSign(selected) {
		policy = append(policy, statusWarn.Render("Use x for Advanced Repair when signature repair is intended."))
	}

	footer := buttonStyle.Render("Enter confirm") + buttonDimStyle.Render("Esc cancel")
	body := lipgloss.JoinVertical(lipgloss.Left,
		header,
		subtitleStyle.Render(summary),
		"",
		lipgloss.JoinVertical(lipgloss.Left, names...),
		"",
		lipgloss.JoinVertical(lipgloss.Left, policy...),
		"",
		footer,
	)
	return panelStyle.Render(body)
}

func RenderAdvancedConfirm(apps []*model.App) string {
	selected := filterSelected(apps)
	if len(selected) == 0 {
		return panelStyle.Render("No apps selected.\n\nPress esc to go back.")
	}

	var names []string
	limit := min(len(selected), 10)
	for _, a := range selected[:limit] {
		names = append(names, fmt.Sprintf("  %s  %-13s  %s", selectedMark(a.Selected), plainStatus(a.Status), a.Name))
	}
	if len(selected) > limit {
		names = append(names, subtitleStyle.Render(fmt.Sprintf("  ...and %d more", len(selected)-limit)))
	}

	actions := advancedActionSummary(selected)
	header := detailTitleStyle.Render(fmt.Sprintf("Advanced repair %d selected app(s)", len(selected)))
	warning := []string{
		statusBlocked.Render("This can mutate app bundles and replace code signatures."),
		statusWarn.Render("Use this only when you accept Gatekeeper trust changing for these apps."),
	}
	footer := buttonStyle.Render("Enter run advanced repair") + buttonDimStyle.Render("Esc cancel")

	body := lipgloss.JoinVertical(lipgloss.Left,
		header,
		"",
		lipgloss.JoinVertical(lipgloss.Left, warning...),
		"",
		dividerStyle.Render("Planned actions"),
		lipgloss.JoinVertical(lipgloss.Left, actions...),
		"",
		lipgloss.JoinVertical(lipgloss.Left, names...),
		"",
		footer,
	)
	return panelStyle.Render(body)
}

func RenderFixResults(results []model.FixResult) string {
	var changed, skipped, failed int
	for _, r := range results {
		if len(r.Unfixed) > 0 {
			failed++
		} else if len(r.Skipped) > 0 {
			skipped++
		} else {
			changed++
		}
	}

	lines := []string{
		detailTitleStyle.Render("Fix Results"),
		fmt.Sprintf("%s  %s  %s",
			fixSuccessStyle.Render(fmt.Sprintf("changed %d", changed)),
			statusNeutral.Render(fmt.Sprintf("skipped %d", skipped)),
			fixFailStyle.Render(fmt.Sprintf("failed %d", failed)),
		),
		"",
	}

	for _, r := range results {
		name := filepath.Base(r.App)
		if name == "." || name == "/" {
			name = r.App
		}
		marker := fixSuccessStyle.Render("OK")
		if len(r.Unfixed) > 0 {
			marker = fixFailStyle.Render("FAIL")
		} else if len(r.Skipped) > 0 {
			marker = statusNeutral.Render("SKIP")
		}
		lines = append(lines, fmt.Sprintf("  %-5s %s", marker, name))
		for _, f := range r.Fixed {
			lines = append(lines, fixSuccessStyle.Render("        + "+f))
		}
		for _, s := range r.Skipped {
			lines = append(lines, statusNeutral.Render("        ~ "+s))
		}
		for _, u := range r.Unfixed {
			lines = append(lines, fixFailStyle.Render("        - "+u))
		}
	}

	return panelStyle.Render(lipgloss.JoinVertical(lipgloss.Left, lines...))
}

func countSelected(apps []*model.App) int {
	n := 0
	for _, a := range apps {
		if a.Selected {
			n++
		}
	}
	return n
}

func countFixable(apps []*model.App) int {
	n := 0
	for _, a := range apps {
		for _, issue := range a.Issues {
			if issue.Fixable {
				n++
				break
			}
		}
	}
	return n
}

func filterSelected(apps []*model.App) []*model.App {
	var result []*model.App
	for _, a := range apps {
		if a.Selected {
			result = append(result, a)
		}
	}
	return result
}

func selectionNeedsAdHocSign(apps []*model.App) bool {
	for _, a := range apps {
		if !a.Diagnostics.Signature.Signed || a.Diagnostics.Gatekeeper.Rejected {
			return true
		}
	}
	return false
}

func advancedActionSummary(apps []*model.App) []string {
	var quarantine, translocation, unsigned, replaceSignature, permission int
	for _, app := range apps {
		if app.Diagnostics.Quarantine.Present {
			quarantine++
		}
		if app.Diagnostics.Translocation.Active {
			translocation++
		}
		if !app.Diagnostics.Signature.Signed {
			unsigned++
		} else if app.Diagnostics.Gatekeeper.Rejected {
			replaceSignature++
		}
		permission++
	}

	lines := []string{
		statusClean.Render(fmt.Sprintf("remove quarantine: %d", quarantine)),
		statusClean.Render(fmt.Sprintf("copy from translocation: %d", translocation)),
		statusWarn.Render(fmt.Sprintf("ad-hoc sign unsigned apps: %d", unsigned)),
		statusBlocked.Render(fmt.Sprintf("replace existing signatures: %d", replaceSignature)),
		statusWarn.Render(fmt.Sprintf("recursive permission repair: %d", permission)),
	}
	if replaceSignature == 0 && unsigned == 0 && quarantine == 0 && translocation == 0 {
		lines = append(lines, statusNeutral.Render("No signature/quarantine issue detected; permission repair is still advanced."))
	}
	return lines
}

func renderIssues(app *model.App) []string {
	if len(app.Issues) == 0 {
		return []string{statusClean.Render("No issues found.")}
	}
	lines := make([]string, 0, len(app.Issues))
	for _, issue := range app.Issues {
		tag := statusNeutral.Render("read-only")
		if issue.Fixable {
			tag = statusClean.Render("safe")
		}
		if issue.Type == model.IssueGatekeeperBlocked || issue.Type == model.IssueBadSignature || issue.Type == model.IssueDamagedBundle {
			tag = statusWarn.Render("skipped by default")
		}
		lines = append(lines, fmt.Sprintf("%s  %s", tag, truncate(issue.Description, 44)))
	}
	return lines
}

func renderDiagnostics(d model.Diagnostics) []string {
	signature := "Unsigned"
	if d.Signature.Signed {
		signature = "Signed"
		if d.Signature.Notarized {
			signature += ", notarized"
		}
		if d.Signature.TeamID != "" {
			signature += ", team " + d.Signature.TeamID
		}
	}

	lines := []string{
		detailLine("Quarantine", yesNo(d.Quarantine.Present)),
		detailLine("Gatekeeper", rejectedOK(d.Gatekeeper.Rejected)),
		detailLine("Signature", signature),
		detailLine("Info.plist", validInvalid(d.Plist.Valid)),
		detailLine("Translocation", yesNo(d.Translocation.Active)),
	}
	if d.Quarantine.Raw != "" {
		lines = append(lines, detailLine("Quarantine raw", truncate(strings.TrimSpace(d.Quarantine.Raw), 42)))
	}
	if d.Gatekeeper.Raw != "" {
		lines = append(lines, detailLine("Gatekeeper raw", truncate(firstLine(d.Gatekeeper.Raw), 42)))
	}
	if len(d.Structure.Dylibs) > 0 {
		lines = append(lines, detailLine("Bundled dylibs", fmt.Sprintf("%d relative references", len(d.Structure.Dylibs))))
	}
	return lines
}

func renderFixPolicy(app *model.App) []string {
	var lines []string
	if app.Diagnostics.Quarantine.Present {
		lines = append(lines, statusClean.Render("Will remove quarantine attributes."))
	}
	if app.Diagnostics.Translocation.Active {
		lines = append(lines, statusClean.Render("Will copy the app out of translocation."))
	}
	if !app.Diagnostics.Signature.Signed || app.Diagnostics.Gatekeeper.Rejected {
		lines = append(lines, statusWarn.Render("Safe fix will not repair signatures."))
		lines = append(lines, statusWarn.Render("Use x Advanced Repair to sign/replace signatures."))
	}
	if len(lines) == 0 {
		lines = append(lines, statusNeutral.Render("No default fixer action is needed."))
	}
	return lines
}

func renderScrollHint(offset, total, visible int) string {
	if total <= visible {
		return ""
	}
	start := offset + 1
	end := min(total, offset+visible)
	hint := fmt.Sprintf("showing %d-%d of %d", start, end, total)
	if offset > 0 {
		hint = "↑ " + hint
	}
	if end < total {
		hint += " ↓"
	}
	return scrollbarStyle.Render("  " + hint)
}

func section(title string, lines []string) []string {
	out := []string{dividerStyle.Render("── " + title + " " + strings.Repeat("─", max(0, 36-len(title))))}
	for _, line := range lines {
		out = append(out, "  "+line)
	}
	return out
}

func detailLine(label, value string) string {
	value = truncate(value, 42)
	return fmt.Sprintf("%-16s %s", detailLabelStyle.Render(label), detailValueStyle.Render(value))
}

func issueSummary(app *model.App) string {
	if len(app.Issues) == 0 {
		return "none"
	}
	parts := make([]string, 0, min(len(app.Issues), 2))
	for _, issue := range app.Issues {
		parts = append(parts, issue.Type.String())
		if len(parts) == 2 {
			break
		}
	}
	if len(app.Issues) > len(parts) {
		parts = append(parts, fmt.Sprintf("+%d", len(app.Issues)-len(parts)))
	}
	return strings.Join(parts, ", ")
}

func statusBadge(status model.Status) string {
	text := plainStatus(status)
	return StatusStyle(status.String()).Render(text)
}

func plainStatus(status model.Status) string {
	switch status {
	case model.StatusClean:
		return "OK"
	case model.StatusQuarantine:
		return "QUARANTINE"
	case model.StatusBlocked:
		return "BLOCKED"
	case model.StatusTranslocation:
		return "MOVED"
	case model.StatusBadSignature:
		return "SIGNATURE"
	case model.StatusDamaged:
		return "DAMAGED"
	default:
		return "UNKNOWN"
	}
}

func countStatuses(apps []*model.App) map[model.Status]int {
	counts := map[model.Status]int{}
	for _, app := range apps {
		counts[app.Status]++
	}
	return counts
}

func progressBar(current, total, width int) (string, int) {
	if total <= 0 {
		return "", 0
	}
	if current > total {
		current = total
	}
	filled := current * width / total
	bar := strings.Repeat("█", filled) + strings.Repeat("░", width-filled)
	pct := current * 100 / total
	return statusInfo.Render(bar), pct
}

func selectedMark(selected bool) string {
	if selected {
		return "[x]"
	}
	return "[ ]"
}

func yesNo(v bool) string {
	if v {
		return "yes"
	}
	return "no"
}

func rejectedOK(rejected bool) string {
	if rejected {
		return "rejected"
	}
	return "ok"
}

func validInvalid(valid bool) string {
	if valid {
		return "valid"
	}
	return "invalid"
}

func valueOr(s, fallback string) string {
	if strings.TrimSpace(s) == "" {
		return fallback
	}
	return s
}

func firstLine(s string) string {
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			return line
		}
	}
	return ""
}

func truncate(s string, maxWidth int) string {
	if maxWidth <= 0 {
		return ""
	}
	if lipgloss.Width(s) <= maxWidth {
		return s
	}
	if maxWidth <= 3 {
		return strings.Repeat(".", maxWidth)
	}
	var out strings.Builder
	limit := maxWidth - 3
	for _, r := range s {
		next := out.String() + string(r)
		if lipgloss.Width(next) > limit {
			break
		}
		out.WriteRune(r)
	}
	return out.String() + "..."
}

func flexibleGap(width int, left, right string) string {
	gap := width - lipgloss.Width(left) - lipgloss.Width(right) - 4
	if gap < 1 {
		gap = 1
	}
	return strings.Repeat(" ", gap)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func renderStatusText(s string) string {
	return StatusStyle(s).Render(s)
}
