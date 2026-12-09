package tui

import (
	"strings"

	"github.com/astr4liteEx/chainkit/term"
)

// InspectorPlacement is where an on-demand inspector sits for a terminal
// width. A wide terminal docks it at the right; a medium one stacks it below
// the table; a narrow one gives it the whole body.
type InspectorPlacement uint8

const (
	InspectorSide InspectorPlacement = iota
	InspectorBottom
	InspectorFull
)

// InspectorPlacementFor chooses the layout from the terminal width.
func InspectorPlacementFor(width int) InspectorPlacement {
	switch {
	case width >= 100:
		return InspectorSide
	case width >= 60:
		return InspectorBottom
	default:
		return InspectorFull
	}
}

// InspectorWidth is the right dock's width for a terminal of total columns.
// It keeps at least 40 columns for the table.
func InspectorWidth(total int) int {
	if total < 100 {
		return 0
	}
	width := max(total*38/100, 30)
	return min(width, max(total-40, 30))
}

// InspectorHeight is the bottom inspector's height for a body of total rows.
func InspectorHeight(total int) int {
	return min(max(total*45/100, 6), max(total-6, 6))
}

// InspectorFrame draws a rounded panel exactly width by height cells. Height includes
// the border; a zero height draws every line and height one draws a single
// clipped line. title is cut to fit. Body lines may already be styled.
func InspectorFrame(t Theme, title string, focused bool, width, height int, body []string) string {
	if width <= 0 || height == 1 {
		if len(body) == 0 {
			return ""
		}
		if height == 1 {
			return padCells(term.Cut(body[0], max(width, 0)), max(width, 0))
		}
		return strings.Join(body, "\n")
	}
	inner := max(width-2, 0)
	border := t.Style(TokenBorder)
	if focused {
		border = t.Style(TokenBorderFocus)
	}
	bar := border.Render("│")
	title = term.CleanLine(title)
	if inner > 0 {
		title = term.Cut(title, max(inner-3, 0))
	}
	top := "╭"
	if title != "" {
		top += "─ " + t.Bold(title) + " "
		if inner > 0 {
			top += strings.Repeat("─", max(inner-term.CellWidth(title)-3, 0))
		}
	} else if inner > 0 {
		top += strings.Repeat("─", inner)
	}
	top += "╮"
	bottom := "╰" + strings.Repeat("─", max(inner, 0)) + "╯"

	rows := body
	if height > 2 {
		rows = make([]string, height-2)
		for i := range rows {
			if i < len(body) {
				rows[i] = body[i]
			}
		}
	}
	var b strings.Builder
	b.WriteString(border.Render(top) + "\n")
	for _, line := range rows {
		b.WriteString(bar + padCells(cutStyled(line, inner), inner) + bar + "\n")
	}
	b.WriteString(border.Render(bottom))
	return b.String()
}
