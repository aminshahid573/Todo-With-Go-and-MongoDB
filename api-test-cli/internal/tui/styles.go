package tui

import "github.com/charmbracelet/lipgloss"

// Colors
var (
	colorSubtle  = lipgloss.Color("241")
	colorPrimary = lipgloss.Color("62") // A nice, medium purple
	colorFg      = lipgloss.Color("252")
	colorBg      = lipgloss.Color("235")
	colorSuccess = lipgloss.Color("77")
	colorWarning = lipgloss.Color("214")
	colorError   = lipgloss.Color("197")
)

// Styles defines the styling for the TUI.
type Styles struct {
	Title         lipgloss.Style
	Help          lipgloss.Style
	Status        lipgloss.Style
	Border        lipgloss.Style
	FocusedBorder lipgloss.Style
	Label         lipgloss.Style
	Pane          lipgloss.Style
	Tab           lipgloss.Style
	ActiveTab     lipgloss.Style
	FocusedPane   lipgloss.Style
	Inset         lipgloss.Style

	// NEW: Button-like styles for help bar
	HelpKey       lipgloss.Style
	HelpValue     lipgloss.Style
	HelpSeparator lipgloss.Style

	// NEW: Style for the "Run" button
	RunButton lipgloss.Style
}

// DefaultStyles returns a new set of default styles.
func DefaultStyles() Styles {
	s := Styles{}

	s.Title = lipgloss.NewStyle().Bold(true).Foreground(colorPrimary).Margin(0, 1)
	s.Help = lipgloss.NewStyle().Padding(0, 1)
	s.Status = lipgloss.NewStyle().Bold(true).Foreground(colorSuccess)

	s.Border = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(colorSubtle)
	s.FocusedBorder = s.Border.Copy().BorderForeground(colorPrimary)

	s.Label = lipgloss.NewStyle().Bold(true).Foreground(colorPrimary).MarginBottom(1)

	s.Pane = lipgloss.NewStyle() // No padding here, we'll control it inside views
	s.FocusedPane = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(colorPrimary)

	s.Tab = lipgloss.NewStyle().Padding(0, 1).Margin(0, 1).Background(lipgloss.Color("238")).Foreground(colorFg)
	s.ActiveTab = s.Tab.Copy().Background(colorPrimary).Foreground(colorBg)

	s.Inset = lipgloss.NewStyle().Padding(0, 1)

	// Help bar styles
	s.HelpKey = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("242")).Background(lipgloss.Color("236")).Padding(0, 1)
	s.HelpValue = lipgloss.NewStyle().Foreground(colorSubtle).Background(lipgloss.Color("235")).Padding(0, 1)
	s.HelpSeparator = lipgloss.NewStyle().Foreground(lipgloss.Color("238")).SetString("  •  ")

	// Button styles
	s.RunButton = lipgloss.NewStyle().
		Bold(true).
		Foreground(colorBg).
		Background(colorPrimary).
		Padding(0, 3).
		MarginTop(1).
		SetString("▶ Run Request")

	return s
}
