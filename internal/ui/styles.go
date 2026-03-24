package ui

import "github.com/charmbracelet/lipgloss"

var (
	ColorGreen  = lipgloss.Color("#00FF87")
	ColorRed    = lipgloss.Color("#FF5F57")
	ColorYellow = lipgloss.Color("#FFD700")
	ColorGray   = lipgloss.Color("#626262")
	ColorWhite  = lipgloss.Color("#FFFFFF")
	ColorOrange = lipgloss.Color("#FF8C00")

	StyleHeader = lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorOrange).
			BorderStyle(lipgloss.NormalBorder()).
			BorderBottom(true).
			BorderForeground(ColorOrange).
			Padding(0, 1)

	StyleIn = lipgloss.NewStyle().
		Foreground(ColorGreen).
		Bold(true)

	StyleOut = lipgloss.NewStyle().
		Foreground(ColorRed).
		Bold(true)

	StylePending = lipgloss.NewStyle().
			Foreground(ColorYellow).
			Italic(true)

	StyleHash = lipgloss.NewStyle().
			Foreground(ColorGray)

	StyleValue = lipgloss.NewStyle().
			Foreground(ColorWhite).
			Bold(true)

	StyleGray = lipgloss.NewStyle().
			Foreground(ColorGray)

	StyleFooter = lipgloss.NewStyle().
			Foreground(ColorGray).
			Italic(true)
)
