/**
 * @file line.go
 * @brief Horizontal Line sequence of terminal Cells and LineStyle layout descriptor.
 *
 * SPDX-FileCopyrightText: 2026 Christian Tosta
 * SPDX-License-Identifier: Apache-2.0
 */

package primitives

import (
	"fmt"
	"strings"
	"unicode"
)

// TextAlign controls horizontal alignment within a fixed-width Line.
type TextAlign string

const (
	AlignLeft   TextAlign = "left"
	AlignCenter TextAlign = "center"
	AlignRight  TextAlign = "right"
)

// LineStyle describes indentation, horizontal alignment, target width, and base cell styling.
type LineStyle struct {
	Indent int
	Align  TextAlign
	Width  int
	Base   CellStyle
}

// NewLineStyle constructs a LineStyle descriptor.
func NewLineStyle(indent int, align TextAlign, width int, base CellStyle) LineStyle {
	if align == "" {
		align = AlignLeft
	}
	return LineStyle{
		Indent: indent,
		Align:  align,
		Width:  width,
		Base:   base,
	}
}

// LineSource specifies the input content used to construct a Line.
type LineSource struct {
	Cells         []Cell
	Text          string
	CellStyle     CellStyle
	Spans         []Span
	Theme         ThemeReader
	RepeatedGlyph string
	RepeatCount   int
}

// Line represents a horizontal sequence of terminal Cells with layout styling.
type Line struct {
	Cells []Cell
	Style LineStyle
}

// NewLine constructs a Line from a LineSource and a LineStyle descriptor.
func NewLine(source LineSource, style LineStyle) Line {
	if style.Align == "" {
		style.Align = AlignLeft
	}

	var cells []Cell
	switch {
	case source.Cells != nil:
		cells = make([]Cell, len(source.Cells))
		copy(cells, source.Cells)
	case len(source.Spans) > 0:
		for _, sp := range source.Spans {
			cells = append(cells, sp.ToCells(source.Theme)...)
		}
	case source.RepeatedGlyph != "" && source.RepeatCount > 0:
		unit := GlyphCells(source.RepeatedGlyph, source.CellStyle)
		cells = make([]Cell, 0, len(unit)*source.RepeatCount)
		for i := 0; i < source.RepeatCount; i++ {
			cells = append(cells, unit...)
		}
	case source.Text != "":
		cleaned := StripANSI(source.Text)
		cells = make([]Cell, 0, len(cleaned))
		for _, r := range cleaned {
			if r != '\n' && r != '\r' && !unicode.IsControl(r) {
				cells = append(cells, NewCell(r, source.CellStyle))
			}
		}
	}

	return Line{
		Cells: cells,
		Style: style,
	}
}

// Change updates the LineStyle of an existing Line in place.
func (l *Line) Change(style LineStyle) {
	if style.Align == "" {
		style.Align = AlignLeft
	}
	l.Style = style
}

// VisibleWidth returns the total display column width of all Cells in the Line.
func (l Line) VisibleWidth() int {
	total := 0
	for _, c := range l.Cells {
		total += int(c.Width)
	}
	return total
}

// Render serializes the Line into a plain or ANSI-styled string.
func (l Line) Render(theme ThemeReader, useRich bool) string {
	indentCount := l.Style.Indent
	if indentCount < 0 {
		indentCount = 0
	}
	indentStr := strings.Repeat("  ", indentCount)

	contentW := l.VisibleWidth()
	leftPad, rightPad := 0, 0
	if l.Style.Width > contentW {
		rem := l.Style.Width - contentW
		switch l.Style.Align {
		case AlignRight:
			leftPad = rem
		case AlignCenter:
			leftPad = rem / 2
			rightPad = rem - leftPad
		default:
			rightPad = rem
		}
	}

	composed := make([]Cell, 0, leftPad+len(l.Cells)+rightPad)
	for i := 0; i < leftPad; i++ {
		composed = append(composed, NewCell(' ', l.Style.Base))
	}
	for _, cell := range l.Cells {
		merged := cell
		if merged.Style.BG == "" {
			merged.Style.BG = l.Style.Base.BG
		}
		if merged.Style.FG == "" {
			merged.Style.FG = l.Style.Base.FG
		}
		composed = append(composed, merged)
	}
	for i := 0; i < rightPad; i++ {
		composed = append(composed, NewCell(' ', l.Style.Base))
	}

	if !useRich {
		var text strings.Builder
		text.Grow(len(composed))
		for _, c := range composed {
			text.WriteRune(c.Ch)
		}
		return indentStr + text.String()
	}

	var out strings.Builder
	out.WriteString(indentStr)

	idx := 0
	for idx < len(composed) {
		curStyle := composed[idx].Style
		var run strings.Builder
		for idx < len(composed) && composed[idx].Style == curStyle {
			run.WriteRune(composed[idx].Ch)
			idx++
		}
		styled := run.String()
		if !curStyle.IsZero() {
			styled = curStyle.ToLipglossStyle(theme, trueColorRenderer).Render(styled)
		}
		if curStyle.Link != "" {
			safeURL := sanitizeOSC8URL(curStyle.Link)
			fmt.Fprintf(&out, "\x1b]8;;%s\x1b\\%s\x1b]8;;\x1b\\", safeURL, styled)
		} else {
			out.WriteString(styled)
		}
	}

	return out.String()
}

func sanitizeOSC8URL(raw string) string {
	var b strings.Builder
	for _, r := range raw {
		if !unicode.IsControl(r) && r != 0x1b && r != 0x07 {
			b.WriteRune(r)
		}
	}
	return b.String()
}
