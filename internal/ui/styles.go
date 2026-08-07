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
	// colorCoastline was originally 238 (only 3 steps up from colorBg=235 on
	// the xterm grayscale ramp) to read as a subtle background layer, but
	// that's too low-contrast on real terminals — effectively invisible.
	// 244 matches colorMuted, already proven visible (used for help text),
	// while still reading as dim relative to the saturated node/UI colors.
	colorCoastline = lipgloss.Color("244")
	// colorStale is deliberately brighter than colorCoastline/colorMuted —
	// a stale node is still a node, not background texture, so it needs to
	// visually "pop" a little relative to the geo layers even while reading
	// as dimmer than an active, role-colored node.
	colorStale = lipgloss.Color("250")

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
