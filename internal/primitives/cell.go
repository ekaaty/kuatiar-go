/**
 * @file cell.go
 * @brief Atomic terminal cell (Cell) and cell styling descriptor (CellStyle).
 *
 * SPDX-FileCopyrightText: 2026 Christian Tosta
 * SPDX-License-Identifier: Apache-2.0
 */

package primitives

import (
	"strings"
	"unicode"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

// ThemeReader defines the minimal theme lookup contract required by primitives.
type ThemeReader interface {
	Color(token, fallback string) string
	TintColor(baseToken, overlayToken string, alpha float64) string
	TintBackground(token string, alpha float64) string
	ResolveStyle(tokenOrExpr string) lipgloss.Style
}

// CellStyle describes foreground, background, SGR modifiers, and OSC 8 link attributes for a Cell.
type CellStyle struct {
	FG            string
	BG            string
	Bold          bool
	Dim           bool
	Italic        bool
	Underline     bool
	Strikethrough bool
	Link          string
}

// NewCellStyle constructs a CellStyle from a token or color expression with optional WCAG contrast background.
func NewCellStyle(tokenOrExpr string, contrastBG bool) CellStyle {
	trimmed := strings.TrimSpace(tokenOrExpr)
	if trimmed == "" || strings.EqualFold(trimmed, "none") {
		return CellStyle{}
	}
	if contrastBG {
		return CellStyle{
			FG:   ContrastForeground(trimmed),
			BG:   trimmed,
			Bold: true,
		}
	}
	return CellStyle{FG: trimmed}
}

// IsZero reports whether the CellStyle carries no styling attributes.
func (cs CellStyle) IsZero() bool {
	return cs.FG == "" &&
		cs.BG == "" &&
		!cs.Bold &&
		!cs.Dim &&
		!cs.Italic &&
		!cs.Underline &&
		!cs.Strikethrough &&
		cs.Link == ""
}

// ToLipglossStyle compiles the CellStyle into a TrueColor Lip Gloss style using theme tokens.
func (cs CellStyle) ToLipglossStyle(theme ThemeReader, renderer *lipgloss.Renderer) lipgloss.Style {
	var style lipgloss.Style
	if cs.FG != "" && theme != nil {
		style = theme.ResolveStyle(cs.FG)
	} else {
		style = lipgloss.NewStyle()
	}
	if renderer != nil {
		style = style.Renderer(renderer)
	}
	if cs.Bold {
		style = style.Bold(true)
	}
	if cs.Dim {
		style = style.Faint(true)
	}
	if cs.Italic {
		style = style.Italic(true)
	}
	if cs.Underline {
		style = style.Underline(true)
	}
	if cs.Strikethrough {
		style = style.Strikethrough(true)
	}
	if cs.BG != "" {
		bgHex := cs.BG
		if theme != nil {
			bgHex = theme.Color(cs.BG, cs.BG)
		}
		if col, ok := ParseColorToken(bgHex); ok {
			style = style.Background(col)
		}
	}
	return style
}

// Cell represents a single terminal character cell with display width and styling.
type Cell struct {
	Ch    rune
	Width uint8
	Style CellStyle
}

// NewCell constructs a Cell from a rune and a CellStyle descriptor, neutralizing control characters.
func NewCell(ch rune, style CellStyle) Cell {
	if unicode.IsControl(ch) {
		ch = ' '
	}
	return Cell{
		Ch:    ch,
		Width: uint8(runeDisplayWidth(ch)),
		Style: style,
	}
}

// Change updates the CellStyle of an existing Cell in place.
func (c *Cell) Change(style CellStyle) {
	c.Style = style
}

// GlyphCells converts a multi-rune symbol string into a slice of styled Cells, filtering control characters.
func GlyphCells(symbol string, style CellStyle) []Cell {
	cells := make([]Cell, 0, len(symbol))
	for _, r := range symbol {
		if !unicode.IsControl(r) {
			cells = append(cells, NewCell(r, style))
		}
	}
	return cells
}

var trueColorRenderer = lipgloss.NewRenderer(nil, termenv.WithProfile(termenv.TrueColor))
