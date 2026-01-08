package ui

import "github.com/charmbracelet/lipgloss"

var (
	// Colors
	ColorThinking     = lipgloss.Color("86")  // Cyan
	ColorToolRunning  = lipgloss.Color("220") // Yellow
	ColorWaiting      = lipgloss.Color("78")  // Green
	ColorApproval     = lipgloss.Color("196") // Red
	ColorClarify      = lipgloss.Color("213") // Magenta
	ColorIdle         = lipgloss.Color("240") // Gray
	ColorSelected     = lipgloss.Color("62")  // Purple background
	ColorHeader       = lipgloss.Color("63")  // Purple
	ColorDim          = lipgloss.Color("240") // Dim gray

	// Styles
	HeaderStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorHeader).
			PaddingLeft(1)

	SelectedRowStyle = lipgloss.NewStyle().
				Background(ColorSelected).
				Foreground(lipgloss.Color("255"))

	NormalRowStyle = lipgloss.NewStyle().
			PaddingLeft(1)

	FooterStyle = lipgloss.NewStyle().
			Foreground(ColorDim).
			BorderTop(true).
			BorderStyle(lipgloss.NormalBorder()).
			BorderForeground(ColorDim)

	ErrorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("196")).
			Bold(true)

	HelpStyle = lipgloss.NewStyle().
			Foreground(ColorDim)
)

// StateIcon returns the icon and color for a session state
func StateIcon(state string) (icon string, color lipgloss.Color) {
	switch state {
	case "thinking":
		return "●", ColorThinking
	case "tool_running":
		return "▶", ColorToolRunning
	case "waiting_for_response":
		return "◐", ColorWaiting
	case "waiting_for_approval":
		return "⏸", ColorApproval
	case "waiting_for_clarification", "waiting_for_elicitation":
		return "?", ColorClarify
	case "waiting_for_input":
		return "…", ColorWaiting
	case "idle":
		return "…", ColorIdle
	default:
		return "○", ColorDim
	}
}
