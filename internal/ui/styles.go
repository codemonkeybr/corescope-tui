package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-runewidth"
)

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

// safeName strips emoji, symbol pictographs, and other width-ambiguous runes
// from user-controlled mesh node/observer names before display. Terminals
// disagree on the display width of many emoji — go-runewidth's own default
// table (mirroring classic wcwidth) reports most single-codepoint pictograph
// emoji as width 1, even though virtually every real terminal renders them
// as 2 columns (especially with a trailing U+FE0F variation selector, which
// explicitly requests emoji-style rendering). A name containing one can
// throw off fixed-width column alignment for every row rendered after it,
// on whichever terminal happens to disagree with our width assumption.
// Names are arbitrary UTF-8 chosen by anyone on the mesh, so the only
// alignment-safe option is to drop anything ambiguous outright rather than
// trust a single width table to match every user's terminal.
func safeName(s string) string {
	var b strings.Builder
	for _, r := range s {
		if !runeDisplaySafe(r) {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

func runeDisplaySafe(r rune) bool {
	switch {
	case r == 0x200D: // zero-width joiner (emoji sequences)
		return false
	case r >= 0xFE00 && r <= 0xFE0F: // variation selectors
		return false
	case r >= 0x2600 && r <= 0x27BF: // misc symbols & dingbats (☀-➿)
		return false
	case r >= 0x2B00 && r <= 0x2BFF: // misc symbols and arrows (⬀-⯿)
		return false
	case r >= 0x1F000 && r <= 0x1FFFF: // mahjong/emoji/transport/supplemental symbols
		return false
	}
	return runewidth.RuneWidth(r) == 1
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
