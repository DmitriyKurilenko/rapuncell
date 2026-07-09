package tui

import (
	"path/filepath"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/DmitriyKurilenko/rapuncell/internal/model"
)

// Column описывает одну колонку таблицы. Width — гарантированная
// визуальная ширина в rune cells (не байтах); Align — выравнивание
// содержимого внутри колонки; Flex — true для колонки, которая
// забирает всё свободное место после фиксированных колонок.
type Column struct {
	Title string
	Width int
	Flex  bool
	Align lipgloss.Position
}

// AppTableColumns — набор колонок основного экрана со списком приложений.
// Колонка BUNDLE удалена по требованию: Bundle ID уже виден в detail-экране,
// а в общем списке он только раздувал ширину и заставлял всё «съезжать».
func AppTableColumns() []Column {
	return []Column{
		{Title: "SEL", Width: 3, Align: lipgloss.Center},
		{Title: "STATUS", Width: 6, Align: lipgloss.Left},
		{Title: "APP", Flex: true, Align: lipgloss.Left},
		{Title: "VER", Width: 9, Align: lipgloss.Left},
		{Title: "ISSUES", Width: 24, Align: lipgloss.Left},
	}
}

// distributeWidths распределяет ширину между фиксированными и flex-колонками.
// Возвращает массив визуальных ширин в том же порядке, что и cols.
func distributeWidths(cols []Column, total int) []int {
	widths := make([]int, len(cols))
	gaps := (len(cols) - 1) * 2 // 2 пробела между колонками
	available := total - gaps
	if available < len(cols) {
		available = len(cols) * 4
	}

	fixed := 0
	flexCount := 0
	for _, c := range cols {
		if c.Flex {
			flexCount++
			continue
		}
		fixed += c.Width
	}
	flexSpace := available - fixed
	if flexSpace < flexCount*8 {
		flexSpace = flexCount * 8
	}

	per := 0
	if flexCount > 0 {
		per = flexSpace / flexCount
	}

	for i, c := range cols {
		switch {
		case c.Flex:
			widths[i] = per
		default:
			widths[i] = c.Width
		}
	}
	return widths
}

func sumWidths(widths []int) int {
	s := 0
	for _, w := range widths {
		s += w
	}
	return s + (len(widths)-1)*2
}

// renderRowCells собирает строку данных. cells уже должны быть готовы
// (отформатированы вызывающим кодом). Эта функция применяет фиксированные
// ширины и выравнивание.
func renderRowCells(cells []string, widths []int, cols []Column) string {
	if len(cells) != len(widths) {
		return strings.Join(cells, "  ")
	}
	parts := make([]string, len(cells))
	for i, cell := range cells {
		w := widths[i]
		style := lipgloss.NewStyle().Width(w)
		if i < len(cols) && cols[i].Align != lipgloss.Left {
			style = style.Align(cols[i].Align)
		}
		parts[i] = style.Render(truncate(cell, w))
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, parts...)
}

func renderHeader(cols []Column, widths []int) string {
	cells := make([]string, len(cols))
	for i, c := range cols {
		w := widths[i]
		style := lipgloss.NewStyle().Width(w).Bold(true)
		if i < len(cols) && cols[i].Align != lipgloss.Left {
			style = style.Align(cols[i].Align)
		}
		cells[i] = style.Render(strings.ToUpper(c.Title))
	}
	row := lipgloss.JoinHorizontal(lipgloss.Top, cells...)
	divider := tableHeaderDividerStyle.Render(strings.Repeat("─", sumWidths(widths)))
	return row + "\n" + divider
}

// RenderAppTable рендерит основной список приложений. Принимает уже
// подготовленные строки (одна строка = одно приложение), отформатированные
// вызывающим кодом. Это позволяет держать политику "одна колонка —
// одна ширина" в одном месте.
func renderAppTableImpl(apps []*model.App, cursor, offset, width, height int) string {
	if width < 64 {
		width = 64
	}
	if height < 1 {
		height = 1
	}
	if len(apps) == 0 {
		empty := lipgloss.JoinVertical(
			lipgloss.Left,
			statusNeutral.Render("No matching .app bundles."),
			subtitleStyle.Render("Press r to rescan or / to change the filter."),
		)
		return panelStyle.Width(width - 4).Render(empty)
	}

	cols := AppTableColumns()
	widths := distributeWidths(cols, width)
	tableWidth := sumWidths(widths)

	var rows []string
	visible := 0
	for i, app := range apps {
		if i < offset {
			continue
		}
		if visible >= height-1 {
			break
		}
		visible++

		row := renderAppRowCells(app, widths, cols)
		style := normalRowStyle
		if i == cursor {
			style = selectedRowStyle
		}
		rows = append(rows, style.Width(tableWidth).Render(row))
	}

	header := renderHeader(cols, widths)
	lines := []string{header}
	lines = append(lines, rows...)

	if scroll := renderScrollHint(offset, len(apps), height-1); scroll != "" {
		lines = append(lines, scroll)
	}
	return lipgloss.JoinVertical(lipgloss.Left, lines...)
}

func renderAppRowCells(app *model.App, widths []int, cols []Column) string {
	if len(widths) != len(cols) {
		return app.Name
	}
	cells := make([]string, len(cols))
	for i := range cols {
		switch cols[i].Title {
		case "SEL":
			if app.Selected {
				cells[i] = "[x]"
			} else {
				cells[i] = "[ ]"
			}
		case "STATUS":
			cells[i] = shortStatusBadge(app.Status)
		case "APP":
			name := app.Name
			if name == "" {
				name = filepath.Base(app.Path)
			}
			cells[i] = name
		case "VER":
			cells[i] = valueOr(app.Version, "-")
		case "ISSUES":
			cells[i] = issueSummary(app)
		default:
			cells[i] = ""
		}
	}
	return renderRowCells(cells, widths, cols)
}

// shortStatusBadge рендерит статус в компактной форме (3-5 символов)
// для основной таблицы, чтобы колонка STATUS оставалась узкой и
// не «съезжала» в зависимости от длины слова.
func shortStatusBadge(status model.Status) string {
	switch status {
	case model.StatusClean:
		return "OK"
	case model.StatusQuarantine:
		return "QUAR"
	case model.StatusBlocked:
		return "BLOK"
	case model.StatusTranslocation:
		return "MOV"
	case model.StatusBadSignature:
		return "SIG"
	case model.StatusDamaged:
		return "DMG"
	default:
		return "UNK"
	}
}
