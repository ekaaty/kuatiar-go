/**
 * @file surface.go
 * @brief Two-dimensional Surface container and SurfaceStyle box layout descriptor.
 *
 * SPDX-FileCopyrightText: 2026 Christian Tosta
 * SPDX-License-Identifier: Apache-2.0
 */

package primitives

// SurfaceStyle describes padding, background tinting, left accent bar, and line indentation of a Surface.
type SurfaceStyle struct {
	Width        int
	PadLeft      int
	PadRight     int
	PadTop       int
	PadBottom    int
	BGToken      string
	TintAlpha    float64
	HasTint      bool
	LeftBarChar  string
	LeftBarToken string
	Line         LineStyle
}

// DefaultSurfaceStyle returns the baseline SurfaceStyle with 2-column horizontal padding and level-1 indent.
func DefaultSurfaceStyle() SurfaceStyle {
	return SurfaceStyle{
		PadLeft:  2,
		PadRight: 2,
		Line: LineStyle{
			Indent: 1,
			Align:  AlignLeft,
		},
	}
}

// InnerWidth calculates the available inner content column width inside borders and padding.
func (ss SurfaceStyle) InnerWidth(fallbackWidth int) int {
	barW := VisibleWidth(ss.LeftBarChar)
	boxW := fallbackWidth
	if ss.Width > 0 {
		boxW = ss.Width
	}
	inner := boxW - (barW + ss.PadLeft + ss.PadRight)
	if inner < 1 {
		return 1
	}
	return inner
}

// SurfaceSource specifies the input lines or wrappable text used to construct a Surface.
type SurfaceSource struct {
	Lines       []Line
	WrappedText string
	MaxWidth    int
}

// Surface represents a two-dimensional padded rectangular container of Lines.
type Surface struct {
	Lines []Line
	Style SurfaceStyle
}

// NewSurface constructs a Surface from a SurfaceSource and a SurfaceStyle descriptor.
func NewSurface(source SurfaceSource, style SurfaceStyle) Surface {
	var lines []Line
	if source.Lines != nil {
		lines = make([]Line, len(source.Lines))
		copy(lines, source.Lines)
	} else {
		innerW := style.InnerWidth(source.MaxWidth)
		wrapped := WrapVisible(source.WrappedText, innerW)
		lines = make([]Line, 0, style.PadTop+len(wrapped)+style.PadBottom)
		for i := 0; i < style.PadTop; i++ {
			lines = append(lines, Line{})
		}
		for _, raw := range wrapped {
			lines = append(lines, NewLine(LineSource{
				Text: raw,
			}, LineStyle{}))
		}
		for i := 0; i < style.PadBottom; i++ {
			lines = append(lines, Line{})
		}
	}

	return Surface{
		Lines: lines,
		Style: style,
	}
}

// Change updates the SurfaceStyle of an existing Surface in place.
func (s *Surface) Change(style SurfaceStyle) {
	s.Style = style
}

// Render renders every Line in the Surface with uniform background fill, padding, and left accent bar.
func (s Surface) Render(theme ThemeReader, useRich bool, fallbackWidth int) []string {
	innerW := s.Style.InnerWidth(fallbackWidth)
	barGlyph := s.Style.LeftBarChar

	var bgHex string
	if s.Style.BGToken != "" && theme != nil {
		if s.Style.HasTint {
			bgHex = theme.TintBackground(s.Style.BGToken, s.Style.TintAlpha)
		} else {
			bgHex = theme.Color(s.Style.BGToken, s.Style.BGToken)
		}
	}

	bodyStyle := s.Style.Line.Base
	bodyStyle.BG = bgHex

	barStyle := bodyStyle
	if s.Style.LeftBarToken != "" {
		barStyle = CellStyle{
			FG:   s.Style.LeftBarToken,
			BG:   bgHex,
			Bold: true,
		}
	}

	out := make([]string, 0, len(s.Lines))
	for _, srcLine := range s.Lines {
		cells := make([]Cell, 0, innerW+s.Style.PadLeft+s.Style.PadRight+2)
		if barGlyph != "" {
			cells = append(cells, GlyphCells(barGlyph, barStyle)...)
		}
		for i := 0; i < s.Style.PadLeft; i++ {
			cells = append(cells, NewCell(' ', bodyStyle))
		}
		for _, cell := range srcLine.Cells {
			merged := cell
			if merged.Style.BG == "" {
				merged.Style.BG = bodyStyle.BG
			}
			cells = append(cells, merged)
		}
		rem := innerW - srcLine.VisibleWidth()
		if rem < 0 {
			rem = 0
		}
		padR := rem + s.Style.PadRight
		for i := 0; i < padR; i++ {
			cells = append(cells, NewCell(' ', bodyStyle))
		}

		out = append(out, NewLine(LineSource{
			Cells: cells,
		}, LineStyle{
			Indent: s.Style.Line.Indent,
			Align:  AlignLeft,
		}).Render(theme, useRich))
	}

	return out
}
