package tui

import "github.com/charmbracelet/lipgloss"

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#E6EDF3"))

	subtitleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#7D8590"))

	selectedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#F0F6FC")).
			Background(lipgloss.Color("#1F6FEB")).
			Padding(0, 1)

	normalStyle = lipgloss.NewStyle().
			Padding(0, 1)

	headerStyle = lipgloss.NewStyle().
			Border(lipgloss.NormalBorder(), false, false, true, false).
			BorderForeground(lipgloss.Color("#30363D")).
			Padding(0, 1, 1, 1)

	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#7D8590")).
			Border(lipgloss.NormalBorder(), true, false, false, false).
			BorderForeground(lipgloss.Color("#30363D")).
			Padding(1, 1, 0, 1)

	panelStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#30363D")).
			Padding(1, 2)

	tableHeaderStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#7D8590")).
				Bold(true)

	tableHeaderDividerStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#30363D"))

	normalRowStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#C9D1DA")).
			Padding(0, 1)

	selectedRowStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#F0F6FC")).
				Background(lipgloss.Color("#1F6FEB")).
				Bold(true).
				Padding(0, 1)

	rowDimStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#7D8590"))

	statusQuarantine = lipgloss.NewStyle().Foreground(lipgloss.Color("#D29922")).Bold(true)
	statusBlocked    = lipgloss.NewStyle().Foreground(lipgloss.Color("#F85149")).Bold(true)
	statusClean      = lipgloss.NewStyle().Foreground(lipgloss.Color("#3FB950")).Bold(true)
	statusDamaged    = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF7B72")).Bold(true)
	statusWarn       = lipgloss.NewStyle().Foreground(lipgloss.Color("#DBAB09")).Bold(true)
	statusNeutral    = lipgloss.NewStyle().Foreground(lipgloss.Color("#8B949E"))
	statusInfo       = lipgloss.NewStyle().Foreground(lipgloss.Color("#58A6FF")).Bold(true)

	detailTitleStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("#F0F6FC"))

	detailLabelStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#7D8590"))

	detailValueStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#C9D1D9"))

	filterStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#C9D1D9")).
			Background(lipgloss.Color("#0D1117")).
			Border(lipgloss.NormalBorder()).
			BorderForeground(lipgloss.Color("#30363D")).
			Padding(0, 1)

	buttonStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#F0F6FC")).
			Background(lipgloss.Color("#1F6FEB")).
			Padding(0, 2).
			MarginRight(1)

	buttonDimStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#7D8590")).
			Padding(0, 2).
			MarginRight(1)

	fixSuccessStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#3FB950"))

	fixFailStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#F85149"))

	dividerStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#30363D"))

	scrollbarStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#484F58"))

	countStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#8B949E"))
)

func StatusStyle(s string) lipgloss.Style {
	switch s {
	case "quarantine":
		return statusQuarantine
	case "blocked":
		return statusBlocked
	case "damaged":
		return statusDamaged
	case "translocation":
		return statusWarn
	case "bad_signature":
		return statusWarn
	case "clean":
		return statusClean
	default:
		return statusNeutral
	}
}
