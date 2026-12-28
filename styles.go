package main

import (
	"fmt"
	"strconv"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

var (
	white  = lipgloss.NewStyle().Foreground(ansi.IndexedColor(251))
	orange = lipgloss.NewStyle().Foreground(ansi.IndexedColor(208))
	red    = lipgloss.NewStyle().Foreground(ansi.Red)
	yellow = lipgloss.NewStyle().Foreground(ansi.Yellow)
	green  = lipgloss.NewStyle().Foreground(ansi.Green)
)

// glamorize renders p as a percentage, tinted by how high it is.
// flip reverses the tint, for values where higher is better.
// p is expected to be within 0-100.
//
// Rules:
//   - p < 25: Green
//   - p < 50: Yellow
//   - p < 75: Orange
//   - p <= 100: Red
func glamorize(p float64, flip bool) string {
	at := p
	if flip {
		at = 100 - p
	}
	var s lipgloss.Style
	switch {
	case at < 25:
		s = green
	case at < 50:
		s = yellow
	case at < 75:
		s = orange
	case at <= 100:
		s = red
	}
	return s.Render(fmt.Sprintf("%.0f%%", p))
}

// formatTokens formats token counts as a human-readable string with K/M suffixes.
// It uses white as the default color.
func formatTokens(n int) string {
	var s string
	switch {
	case n >= 1e6:
		s = strconv.Itoa(n/1e6) + "M"
	case n >= 1e3:
		s = strconv.Itoa(n/1e3) + "K"
	default:
		s = strconv.Itoa(n)
	}
	return white.Render(s)
}
