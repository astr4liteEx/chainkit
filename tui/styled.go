package tui

import "github.com/charmbracelet/x/ansi"

// cutStyled cuts already-styled text to width cells. term.Cut cleans its
// input, which would turn a style's own escape sequences into visible text;
// callers clean data before styling, so this only measures and cuts.
func cutStyled(text string, width int) string {
	if width <= 0 || ansi.StringWidth(text) <= width {
		return text
	}
	return ansi.Truncate(text, width, "…")
}

// widthStyled counts the screen cells of already-styled text.
func widthStyled(text string) int { return ansi.StringWidth(text) }
