package tui

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/DmitriyKurilenko/rapuncell/internal/fixer"
	"github.com/DmitriyKurilenko/rapuncell/internal/inspector"
	"github.com/DmitriyKurilenko/rapuncell/internal/model"
	"github.com/DmitriyKurilenko/rapuncell/internal/scanner"
)

type screen uint8

const (
	screenMain screen = iota
	screenDetail
	screenConfirm
	screenAdvancedConfirm
	screenProgress
	screenResults
	screenHelp
)

type Model struct {
	apps            []*model.App
	cursor          int
	offset          int
	screen          screen
	keys            KeyMap
	filter          textinput.Model
	filterMode      bool
	scanDirs        []string
	width           int
	height          int
	inspected       int
	inspectionTotal int
	inspecting      bool
	progressMsg     string
	results         []model.FixResult
	errorMsg        string
	detailIdx       int
	spinnerFrame    int
	phase           string // "scan" / "inspect" / "fix" / "reinspect" — для spinner-label
}

func NewModel(scanDirs []string) Model {
	f := textinput.New()
	f.Placeholder = "filter..."
	f.Width = 30
	f.Prompt = "> "

	return Model{
		keys:        DefaultKeyMap(),
		filter:      f,
		scanDirs:    scanDirs,
		screen:      screenProgress,
		progressMsg: "Scanning for .app bundles...",
	}
}

func (m Model) Init() tea.Cmd {
	return m.doScanPaths
}

type pathsMsg struct {
	paths []string
	err   error
}

type appInspectedMsg struct {
	idx int
	app *model.App
}

type progressMsg struct {
	current int
	total   int
	message string
	done    bool
	results []model.FixResult
	err     error
}

type spinnerTickMsg time.Time

// spinnerFrames — наборы кадров для разных статусов. Spinner крутится
// 8 раз в секунду (Tick = 125ms); визуально это ясно показывает, что
// фоновая работа идёт, даже если реальная операция блокирующая и
// быстрая.
var spinnerFrames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

func tickSpinner() tea.Cmd {
	return tea.Tick(125*time.Millisecond, func(t time.Time) tea.Msg {
		return spinnerTickMsg(t)
	})
}

func (m Model) doScanPaths() tea.Msg {
	paths, err := scanner.Scan(m.scanDirs)
	return pathsMsg{paths: paths, err: err}
}

func (m Model) makeInspectCmds() []tea.Cmd {
	var cmds []tea.Cmd
	for i := range m.apps {
		i := i
		cmds = append(cmds, func() tea.Msg {
			app := inspector.Inspect(m.apps[i].Path)
			return appInspectedMsg{idx: i, app: app}
		})
	}
	return cmds
}

func (m Model) doFix(apps []*model.App) tea.Cmd {
	return m.doFixWithOptions(apps, fixer.DefaultOptions())
}

func (m Model) doFixWithOptions(apps []*model.App, options fixer.Options) tea.Cmd {
	return func() tea.Msg {
		results := fixer.FixAppsWithOptions(apps, 8, options)
		return progressMsg{
			done:    true,
			results: results,
		}
	}
}

func (m *Model) filteredApps() []*model.App {
	if strings.TrimSpace(m.filter.Value()) == "" {
		return m.apps
	}
	query := strings.ToLower(m.filter.Value())
	var result []*model.App
	for _, a := range m.apps {
		if strings.Contains(strings.ToLower(a.Name), query) ||
			strings.Contains(strings.ToLower(a.BundleID), query) {
			result = append(result, a)
		}
	}
	return result
}

func (m *Model) realIndex(filtered []*model.App, cursor int) int {
	if strings.TrimSpace(m.filter.Value()) == "" {
		return cursor
	}
	if cursor < 0 || cursor >= len(filtered) {
		return -1
	}
	target := filtered[cursor]
	for i, a := range m.apps {
		if a == target {
			return i
		}
	}
	return -1
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case tea.KeyMsg:
		if m.filterMode {
			switch msg.String() {
			case "esc":
				m.filterMode = false
				m.filter.SetValue("")
				m.offset = 0
				return m, nil
			case "enter":
				m.filterMode = false
				m.cursor = 0
				m.offset = 0
				return m, nil
			}
			var cmd tea.Cmd
			m.filter, cmd = m.filter.Update(msg)
			m.cursor = 0
			m.offset = 0
			return m, cmd
		}

		switch m.screen {
		case screenMain:
			return m.updateMain(msg)
		case screenDetail:
			return m.updateDetail(msg)
		case screenConfirm:
			return m.updateConfirm(msg)
		case screenAdvancedConfirm:
			return m.updateAdvancedConfirm(msg)
		case screenResults:
			return m.updateResults(msg)
		case screenHelp:
			return m.updateHelp(msg)
		}

	case pathsMsg:
		if msg.err != nil {
			m.errorMsg = msg.err.Error()
			m.screen = screenMain
			return m, nil
		}
		if len(msg.paths) == 0 {
			m.screen = screenMain
			return m, nil
		}

		m.apps = make([]*model.App, len(msg.paths))
		for i, p := range msg.paths {
			m.apps[i] = &model.App{
				Path:   p,
				Name:   trimExt(p),
				Status: model.StatusUnknown,
			}
		}

		m.progressMsg = fmt.Sprintf("Scanning %d apps...", len(m.apps))
		m.inspected = 0
		m.inspectionTotal = len(m.apps)
		m.inspecting = true
		m.phase = "scan"
		m.spinnerFrame = 0
		return m, tea.Batch(append(m.makeInspectCmds(), tickSpinner())...)

	case appInspectedMsg:
		if msg.idx >= 0 && msg.idx < len(m.apps) {
			m.apps[msg.idx] = msg.app
			m.inspected++
		}
		// Корректное сравнение с ЗАПЛАНИРОВАННЫМ количеством, а не с
		// общим числом .app. До этого реинспекция после фикса не
		// завершалась: для одного изменённого app счётчик доходил до 1,
		// а len(m.apps) был, скажем, 50 — флаг inspecting висел вечно.
		if m.inspectionTotal > 0 && m.inspected >= m.inspectionTotal {
			m.inspecting = false
			m.inspectionTotal = 0
		}
		if !m.inspecting && m.screen == screenProgress {
			m.screen = screenMain
		}
		return m, nil

	case progressMsg:
		if msg.done {
			m.results = msg.results
			m.screen = screenResults
			m.inspecting = false
			m.phase = ""
			return m, nil
		}
		m.progressMsg = msg.message
		return m, nil

	case spinnerTickMsg:
		// Крутим spinner только пока идёт фоновая операция. View
		// использует m.spinnerFrame и m.phase, чтобы показать
		// «работает — X/N».
		if m.inspecting {
			m.spinnerFrame = (m.spinnerFrame + 1) % len(spinnerFrames)
			return m, tickSpinner()
		}
		return m, nil
	}

	return m, tea.Batch(cmds...)
}

func (m Model) updateMain(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	apps := m.filteredApps()
	maxCursor := len(apps) - 1

	switch {
	case key.Matches(msg, m.keys.Up):
		if m.cursor > 0 {
			m.cursor--
			if m.cursor < m.offset {
				m.offset = m.cursor
			}
		}

	case key.Matches(msg, m.keys.Down):
		if m.cursor < maxCursor {
			m.cursor++
			visibleHeight := m.height - 8
			if visibleHeight > 0 && m.cursor >= m.offset+visibleHeight {
				m.offset = m.cursor - visibleHeight + 1
			}
		}

	case key.Matches(msg, m.keys.Space):
		if len(apps) > 0 && m.cursor >= 0 && m.cursor < len(apps) {
			idx := m.realIndex(apps, m.cursor)
			if idx >= 0 && idx < len(m.apps) {
				m.apps[idx].Selected = !m.apps[idx].Selected
			}
		}

	case key.Matches(msg, m.keys.Enter):
		if len(apps) > 0 && m.cursor >= 0 && m.cursor < len(apps) {
			idx := m.realIndex(apps, m.cursor)
			if idx >= 0 && idx < len(m.apps) {
				m.detailIdx = idx
				m.screen = screenDetail
			}
		}

	case key.Matches(msg, m.keys.A):
		allSelected := len(apps) > 0
		for _, app := range apps {
			if !app.Selected {
				allSelected = false
				break
			}
		}
		for _, app := range apps {
			app.Selected = !allSelected
		}

	case key.Matches(msg, m.keys.F):
		if m.inspecting {
			return m, nil
		}
		selected := filterSelected(m.apps)
		if len(selected) > 0 {
			m.screen = screenConfirm
		}

	case key.Matches(msg, m.keys.X):
		if m.inspecting {
			return m, nil
		}
		selected := filterSelected(m.apps)
		if len(selected) > 0 {
			m.screen = screenAdvancedConfirm
		}

	case key.Matches(msg, m.keys.R):
		m.apps = nil
		m.inspected = 0
		m.inspecting = false
		m.screen = screenProgress
		m.progressMsg = "Scanning for .app bundles..."
		return m, m.doScanPaths

	case key.Matches(msg, m.keys.Q):
		return m, tea.Quit

	case key.Matches(msg, m.keys.Question):
		m.screen = screenHelp
		return m, nil

	case msg.String() == "/":
		m.filterMode = true
		m.filter.Focus()
		m.cursor = 0
		m.offset = 0
		return m, nil

	case key.Matches(msg, m.keys.Esc):
		// Esc on main screen clears the active filter; it should not
		// quit the app. Quitting is reserved for `q`/ctrl+c.
		if m.filter.Value() != "" {
			m.filter.SetValue("")
			m.cursor = 0
			m.offset = 0
			return m, nil
		}
		return m, tea.Quit
	}

	return m, nil
}

func (m Model) updateConfirm(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, m.keys.Enter):
		selected := filterSelected(m.apps)
		m.screen = screenProgress
		m.progressMsg = fmt.Sprintf("Fixing %d app(s)...", len(selected))
		m.inspecting = true
		m.phase = "fix"
		m.spinnerFrame = 0
		m.inspected = 0
		m.inspectionTotal = len(selected)
		return m, tea.Batch(m.doFix(selected), tickSpinner())

	case key.Matches(msg, m.keys.Esc):
		m.screen = screenMain
		return m, nil
	}
	return m, nil
}

func (m Model) updateAdvancedConfirm(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, m.keys.Enter):
		selected := filterSelected(m.apps)
		m.screen = screenProgress
		m.progressMsg = fmt.Sprintf("Advanced repair for %d app(s)...", len(selected))
		m.inspecting = true
		m.phase = "fix"
		m.spinnerFrame = 0
		m.inspected = 0
		m.inspectionTotal = len(selected)
		return m, tea.Batch(m.doFixWithOptions(selected, fixer.AdvancedOptions()), tickSpinner())

	case key.Matches(msg, m.keys.Esc):
		m.screen = screenMain
		return m, nil
	}
	return m, nil
}

func (m Model) updateResults(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, m.keys.Enter),
		key.Matches(msg, m.keys.Esc):
		// Return to main screen WITHOUT a full rescan. The user can
		// always press `r` for a full rescan; implicit rescan after
		// every fix made the tool feel slow and unpredictable.
		// To keep the dashboard accurate, re-inspect only the apps
		// that were actually changed by the previous fix.
		cmd := m.returnToMain()
		return m, cmd

	case key.Matches(msg, m.keys.Question):
		m.screen = screenHelp
		return m, nil

	case key.Matches(msg, m.keys.R):
		m.apps = nil
		m.inspected = 0
		m.inspecting = false
		m.screen = screenProgress
		m.progressMsg = "Scanning for .app bundles..."
		m.results = nil
		return m, m.doScanPaths

	case key.Matches(msg, m.keys.Q):
		return m, tea.Quit
	}
	return m, nil
}

func (m Model) updateHelp(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, m.keys.Esc),
		key.Matches(msg, m.keys.Question),
		key.Matches(msg, m.keys.Q):
		m.screen = screenMain
		return m, nil
	}
	return m, nil
}

// returnToMain schedules a re-inspection of the apps that were actually
// mutated by the previous fix and returns the user to the main screen.
// Apps that were not touched keep their existing diagnostics, so the
// scan is much cheaper than a full rescan of /Applications.
func (m *Model) returnToMain() tea.Cmd {
	cmds := m.makeReinspectCmds()
	m.results = nil
	if len(cmds) == 0 {
		// Ничего не менялось — просто возвращаемся на main.
		m.screen = screenMain
		m.inspecting = false
		m.inspected = 0
		m.inspectionTotal = 0
		return nil
	}
	m.screen = screenMain
	m.inspecting = true
	m.inspected = 0
	m.inspectionTotal = len(cmds)
	m.phase = "reinspect"
	m.spinnerFrame = 0
	m.progressMsg = fmt.Sprintf("Refreshing %d app(s)...", len(cmds))
	return tea.Batch(append(cmds, tickSpinner())...)
}

func (m Model) makeReinspectCmds() []tea.Cmd {
	changed := make(map[int]struct{})
	for _, r := range m.results {
		if len(r.Fixed) == 0 {
			continue
		}
		for i, a := range m.apps {
			if a.Path == r.App {
				changed[i] = struct{}{}
				break
			}
		}
	}
	if len(changed) == 0 {
		return nil
	}
	idxs := make([]int, 0, len(changed))
	for i := range changed {
		idxs = append(idxs, i)
	}
	sort.Ints(idxs)
	var cmds []tea.Cmd
	for _, i := range idxs {
		i := i
		cmds = append(cmds, func() tea.Msg {
			app := inspector.Inspect(m.apps[i].Path)
			return appInspectedMsg{idx: i, app: app}
		})
	}
	return cmds
}

func (m Model) updateDetail(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, m.keys.Esc),
		key.Matches(msg, m.keys.Q):
		m.screen = screenMain
		return m, nil

	case key.Matches(msg, m.keys.Space):
		if m.detailIdx >= 0 && m.detailIdx < len(m.apps) {
			m.apps[m.detailIdx].Selected = !m.apps[m.detailIdx].Selected
		}

	case key.Matches(msg, m.keys.F):
		if m.apps[m.detailIdx].Selected {
			selected := filterSelected(m.apps)
			if len(selected) > 0 {
				m.screen = screenConfirm
			}
		} else {
			m.screen = screenMain
		}

	case key.Matches(msg, m.keys.X):
		if m.apps[m.detailIdx].Selected {
			selected := filterSelected(m.apps)
			if len(selected) > 0 {
				m.screen = screenAdvancedConfirm
			}
		} else {
			m.screen = screenMain
		}
	}
	return m, nil
}

func (m Model) View() string {
	switch m.screen {
	case screenProgress:
		return m.viewProgress()
	case screenConfirm:
		return m.viewConfirm()
	case screenAdvancedConfirm:
		return m.viewAdvancedConfirm()
	case screenResults:
		return m.viewResults()
	case screenDetail:
		return m.viewDetail()
	case screenHelp:
		return m.viewHelp()
	default:
		return m.viewMain()
	}
}

func (m Model) viewMain() string {
	if m.errorMsg != "" {
		return RenderProgressScreen("rapuncell", 0, 0, m.width, 0, "") + "\n" +
			fixFailStyle.Render("Error: "+m.errorMsg) + "\n\n" +
			helpStyle.Render("  q quit")
	}

	progressLine := ""
	if m.inspecting {
		msg := "inspecting apps"
		if m.inspectionTotal != len(m.apps) {
			msg = "refreshing fixed apps"
		}
		progressLine = RenderProgress(m.inspected, m.inspectionTotal, msg)
	}

	apps := m.filteredApps()
	if m.cursor >= len(apps) && len(apps) > 0 {
		m.cursor = len(apps) - 1
	}
	if m.cursor < 0 {
		m.cursor = 0
	}

	header := RenderMainHeader(m.apps, len(apps), m.filter.Value(), m.filter.View(), m.filterMode, progressLine, m.width)
	headerHeight := strings.Count(header, "\n") + 1
	availableHeight := m.height - headerHeight - 3
	if availableHeight < 5 {
		availableHeight = 5
	}

	listContent := RenderAppTable(apps, m.cursor, m.offset, m.width, availableHeight)
	help := RenderHelp(m.keys, len(m.apps), countSelected(m.apps))

	return strings.Join([]string{header, listContent, help}, "\n")
}

func (m Model) viewProgress() string {
	return RenderProgressScreen(m.progressMsg, m.inspected, m.inspectionTotal, m.width, m.spinnerFrame, m.phase)
}

func (m Model) viewConfirm() string {
	selected := filterSelected(m.apps)
	return RenderConfirm(selected)
}

func (m Model) viewAdvancedConfirm() string {
	selected := filterSelected(m.apps)
	return RenderAdvancedConfirm(selected)
}

func (m Model) viewResults() string {
	return RenderFixResults(m.results) + "\n\n" +
		helpStyle.Render("Enter/esc back   r rescan   q quit")
}

func (m Model) viewHelp() string {
	return RenderHelpScreen(m.keys, m.width)
}

func (m Model) viewDetail() string {
	if m.detailIdx < 0 || m.detailIdx >= len(m.apps) {
		return "App not found"
	}

	app := m.apps[m.detailIdx]

	checkbox := "☐"
	if app.Selected {
		checkbox = "☑"
	}
	header := fmt.Sprintf("%s  %s  %s", checkbox, app.Name, app.Status.Icon())

	detail := RenderDetail(app)
	help := helpStyle.Render("esc back   space toggle   f safe fix   x advanced repair   q quit")

	return titleStyle.Render("rapuncell") + "  " + detailTitleStyle.Render(header) + "\n" + detail + "\n\n" + help
}

func trimExt(path string) string {
	name := path
	if idx := strings.LastIndex(name, "/"); idx >= 0 {
		name = name[idx+1:]
	}
	name = strings.TrimSuffix(name, ".app")
	return name
}
