package display

import (
	"github.com/charmbracelet/lipgloss"
)

var (
	// HeaderStyle for the debt-free date header
	HeaderStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("10")). // Green
			MarginBottom(1)

	// InfoStyle for mode and snowball amount display
	InfoStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("12")). // Blue
			MarginTop(1)

	// TableHeaderStyle for table headers
	TableHeaderStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("15")). // White
				Align(lipgloss.Center)

	// TableCellStyle for regular table cells
	TableCellStyle = lipgloss.NewStyle().
			Padding(0, 1)

	// TotalRowStyle for the summary row
	TotalRowStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("14")) // Cyan
)
