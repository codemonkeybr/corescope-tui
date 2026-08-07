package ui

import (
	"github.com/charmbracelet/lipgloss"
	"github.com/tesso/corescope-tui/internal/geo"
)

// drawCoastlines renders the embedded world coastline outline (see
// internal/geo/coastlines_data.go) as a faint background layer, purely for
// geographic orientation — "what am I looking at" — since otherwise nodes
// are just dots floating in blank space. It must run before node/animation
// plotting in renderMap so those naturally draw on top of it.
func (m mapModel) drawCoastlines(grid [][]rune, styleGrid [][]lipgloss.Style) {
	m.drawLineLayer(grid, styleGrid, geo.Coastlines, '.')
}

// drawBorders renders the embedded country/state boundary lines (see
// internal/geo/borders_data.go) the same way as drawCoastlines — a faint
// background layer for inland orientation, since coastline alone doesn't
// show e.g. the US/Canada border.
func (m mapModel) drawBorders(grid [][]rune, styleGrid [][]lipgloss.Style) {
	m.drawLineLayer(grid, styleGrid, geo.Borders, ':')
}

// drawLineLayer walks a set of lat/lon polylines and plots them onto the
// grid as a dim background layer, sharing the same projection/Bresenham/
// distance-cap logic used by the coastline and border datasets (and
// conceptually by the live packet-path animation in mapanim.go, though that
// one additionally tracks a travelling position along the path).
func (m mapModel) drawLineLayer(grid [][]rune, styleGrid [][]lipgloss.Style, lines [][]geo.Point, glyph rune) {
	style := lipgloss.NewStyle().Foreground(colorCoastline)
	maxSteps := 4 * (m.width + m.height)

	for _, line := range lines {
		if len(line) == 0 {
			continue
		}
		prevCol, prevRow, prevOK := m.proj.Project(line[0].Lat, line[0].Lon)
		for i := 1; i < len(line); i++ {
			col, row, ok := m.proj.Project(line[i].Lat, line[i].Lon)
			if (prevOK || ok) && absInt(col-prevCol) <= maxSteps && absInt(row-prevRow) <= maxSteps {
				for _, pt := range bresenhamLine(prevCol, prevRow, col, row) {
					if m.inBounds(pt[0], pt[1]) && grid[pt[1]][pt[0]] == ' ' {
						grid[pt[1]][pt[0]] = glyph
						styleGrid[pt[1]][pt[0]] = style
					}
				}
			}
			prevCol, prevRow, prevOK = col, row, ok
		}
	}
}
