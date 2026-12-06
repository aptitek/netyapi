package tui

import "github.com/charmbracelet/lipgloss"

// Palette groups Lip Gloss styles using ANSI 256 colors for clean terminal theming.
type Palette struct {
	Header     lipgloss.Style
	TabActive  lipgloss.Style
	TabIdle    lipgloss.Style
	Card       lipgloss.Style
	Selected   lipgloss.Style
	Muted      lipgloss.Style
	Success    lipgloss.Style
	Danger     lipgloss.Style
	Label      lipgloss.Style
	Footer     lipgloss.Style
}

// DefaultPalette returns the Charm Bubblegum-inspired ANSI 256 TUI theme.
func DefaultPalette() Palette {
	return Palette{
		Header: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("212")).
			Padding(0, 1),
		TabActive: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("230")).
			Background(lipgloss.Color("63")).
			Padding(0, 2),
		TabIdle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("245")).
			Background(lipgloss.Color("236")).
			Padding(0, 2),
		Card: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("63")).
			Padding(1, 2),
		Selected: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("212")),
		Muted: lipgloss.NewStyle().
			Foreground(lipgloss.Color("243")),
		Success: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("42")),
		Danger: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("203")),
		Label: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("117")),
		Footer: lipgloss.NewStyle().
			Foreground(lipgloss.Color("244")).
			Padding(1, 0, 0, 1),
	}
}
