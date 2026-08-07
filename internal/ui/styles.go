package ui

import "github.com/charmbracelet/lipgloss"

var (
	colorBg        = lipgloss.Color("235")
	colorAccent    = lipgloss.Color("39")
	colorMuted     = lipgloss.Color("244")
	colorGood      = lipgloss.Color("42")
	colorWarn      = lipgloss.Color("214")
	colorBad       = lipgloss.Color("203")
	colorRepeater  = lipgloss.Color("39")  // blue diamond
	colorCompanion = lipgloss.Color("42")  // green circle
	colorRoom      = lipgloss.Color("213") // pink hexagon
	colorSensor    = lipgloss.Color("214") // orange
	colorObserver  = lipgloss.Color("226") // yellow star
	colorUnknown   = lipgloss.Color("244")
	colorCoastline = lipgloss.Color("238") // dim background layer, deliberately fainter than colorMuted

	tabActiveStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("0")).
			Background(colorAccent).
			Padding(0, 2)

	tabInactiveStyle = lipgloss.NewStyle().
				Foreground(colorMuted).
				Padding(0, 2)

	statusBarStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("0")).
			Background(lipgloss.Color("236")).
			Padding(0, 1)

	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(colorAccent)

	helpStyle = lipgloss.NewStyle().Foreground(colorMuted)

	errStyle = lipgloss.NewStyle().Foreground(colorBad).Bold(true)
)

func roleColor(role string) lipgloss.Color {
	switch role {
	case "repeater":
		return colorRepeater
	case "companion", "client":
		return colorCompanion
	case "room", "room_server":
		return colorRoom
	case "sensor":
		return colorSensor
	case "observer":
		return colorObserver
	default:
		return colorUnknown
	}
}

func roleGlyph(role string) string {
	switch role {
	case "repeater":
		return "◆"
	case "companion", "client":
		return "●"
	case "room", "room_server":
		return "⬡"
	case "sensor":
		return "▲"
	case "observer":
		return "★"
	default:
		return "·"
	}
}

func connStatusStyle(s string) lipgloss.Style {
	switch s {
	case "connected":
		return lipgloss.NewStyle().Foreground(colorGood).Bold(true)
	case "connecting":
		return lipgloss.NewStyle().Foreground(colorWarn)
	default:
		return lipgloss.NewStyle().Foreground(colorBad)
	}
}
