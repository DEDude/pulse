package theme

import "github.com/charmbracelet/lipgloss"

// Palette contains styles for the TUI.
type Palette struct {
	Title lipgloss.Style
	Text  lipgloss.Style
}

func Default() Palette {
	return Palette{
		Title: lipgloss.NewStyle().Bold(true),
		Text:  lipgloss.NewStyle(),
	}
}
