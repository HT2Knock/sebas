package main

import "charm.land/lipgloss/v2"

// Tokyo Night palette
const (
	colorBlue    = "#7aa2f7"
	colorGreen   = "#9ece6a"
	colorComment = "#565f89"
	colorCyan    = "#7dcfff"
	colorWhite   = "#c0caf5"
	colorPurple  = "#bb9af7"
	colorBlack   = "#1a1b26"
	colorGrey    = "#a9b1d6"
)

// Symbols
const (
	symProcessing = "\u25cf"
	symSeparator  = "\u2022"
	symGear       = "\u2699"
	symArrow      = "\u2192"
	symCursor     = "\u258c"
)

// Layout constants
const (
	viewportPaddingTop   = 1
	viewportPaddingSide  = 4
	inputPaddingHoriz    = 1
	viewportInitOffset   = 5
	viewportResizeOffset = 3
	inputWidthOffset     = 5
)

var (
	userStyle     = lipgloss.NewStyle().Background(lipgloss.Color(colorBlack)).Foreground(lipgloss.Color(colorWhite)).Border(lipgloss.ThickBorder(), false, false, false, true).BorderForeground(lipgloss.Color(colorBlue)).Padding(1, 2)
	toolStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color(colorComment)).Italic(true)
	resultStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color(colorComment))
	cursorStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color(colorComment))
	footerStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color(colorComment))
	viewportStyle = lipgloss.NewStyle().Padding(viewportPaddingTop, viewportPaddingSide)
	inputStyle    = lipgloss.NewStyle().Border(lipgloss.ThickBorder(), true, false, true, false).BorderForeground(lipgloss.Color(colorBlue)).Padding(0, inputPaddingHoriz)
	messageStyle  = lipgloss.NewStyle().Align(lipgloss.Center)
)
