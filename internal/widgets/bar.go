/**
 * @file bar.go
 * @brief Horizontal and vertical Bar widget composed from glyph runs.
 *
 * SPDX-FileCopyrightText: 2026 Christian Tosta
 * SPDX-License-Identifier: Apache-2.0
 */

package widgets

import (
	"math"
	"strings"

	"github.com/ekaaty/kuatiar-go/internal/primitives"
)

// BarDirection specifies horizontal or vertical bar orientation.
type BarDirection string

const (
	BarHorizontal BarDirection = "horizontal"
	BarVertical   BarDirection = "vertical"
)

// BarStyle specifies strong, thin, or sub-character fractional block rendering.
type BarStyle string

const (
	BarStrong     BarStyle = "strong"
	BarThin       BarStyle = "thin"
	BarFractional BarStyle = "fractional"
)

// BarOptions configures direction, stroke style, dimensions, ratio, and colors for a Bar.
type BarOptions struct {
	Direction  BarDirection
	Style      BarStyle
	Length     int
	FillRatio  float64
	FillGlyph  string
	TrackGlyph string
	ColorToken string
	TrackToken string
	Level      int
}

// DefaultBarOptions returns standard 24-column strong horizontal BarOptions.
func DefaultBarOptions() BarOptions {
	return BarOptions{
		Direction:  BarHorizontal,
		Style:      BarStrong,
		Length:     24,
		FillRatio:  1.0,
		ColorToken: "highlight",
		TrackToken: "border",
		Level:      1,
	}
}

// Bar renders a horizontal or vertical progress/capacity bar primitive.
type Bar struct {
	Options BarOptions
}

// NewBar constructs a Bar widget, filling unset fields from DefaultBarOptions.
func NewBar(opts BarOptions) Bar {
	def := DefaultBarOptions()
	if opts.Direction == "" {
		opts.Direction = def.Direction
	}
	if opts.Style == "" {
		opts.Style = def.Style
	}
	if opts.Length <= 0 {
		opts.Length = def.Length
	}
	if opts.ColorToken == "" {
		opts.ColorToken = def.ColorToken
	}
	if opts.TrackToken == "" {
		opts.TrackToken = def.TrackToken
	}
	return Bar{Options: opts}
}

// BuildHorizontalLine builds the underlying Line primitive for horizontal bars and Progress gauges.
func (b Bar) BuildHorizontalLine() primitives.Line {
	opts := b.Options
	ratio := clampRatio(opts.FillRatio)
	length := maxInt(opts.Length, 1)
	whole, partial, hasPartial := barSegments(ratio, length)

	fullGlyph := opts.FillGlyph
	if fullGlyph == "" {
		switch opts.Style {
		case BarThin:
			fullGlyph = primitives.LineCharSolidThin
		case BarFractional:
			fullGlyph = primitives.BarHorizBlocks[7]
		default:
			fullGlyph = primitives.LineCharSolidStrong
		}
	}

	emptyGlyph := opts.TrackGlyph
	if emptyGlyph == "" {
		if opts.Style == BarFractional {
			emptyGlyph = " "
		} else {
			emptyGlyph = primitives.LineCharSolidThin
		}
	}

	fgStyle := primitives.NewCellStyle(opts.ColorToken, false)
	bgStyle := primitives.NewCellStyle(opts.TrackToken, false)

	line := primitives.NewLine(primitives.LineSource{
		RepeatedGlyph: fullGlyph,
		RepeatCount:   whole,
		CellStyle:     fgStyle,
	}, primitives.LineStyle{})

	used := whole
	if opts.Style == BarFractional && hasPartial {
		line.Cells = append(line.Cells, primitives.GlyphCells(primitives.BarHorizBlocks[partial], fgStyle)...)
		used++
	}

	if rem := length - used; rem > 0 {
		empty := primitives.NewLine(primitives.LineSource{
			RepeatedGlyph: emptyGlyph,
			RepeatCount:   rem,
			CellStyle:     bgStyle,
		}, primitives.LineStyle{})
		line.Cells = append(line.Cells, empty.Cells...)
	}
	return line
}

// Render emits the Bar to the given Reporter.
func (b Bar) Render(r Reporter) {
	if r.IsJSON() {
		r.EmitEvent("bar", map[string]any{
			"length":     b.Options.Length,
			"fill_ratio": clampRatio(b.Options.FillRatio),
			"color":      b.Options.ColorToken,
		})
		return
	}

	var rendered string
	if b.Options.Direction == BarVertical {
		rendered = renderVerticalBar(r.Theme(), r.IsRich(), b.Options)
	} else {
		rendered = b.BuildHorizontalLine().Render(r.Theme(), r.IsRich())
	}

	indent := primitives.RepeatSpaces(b.Options.Level * 2)
	for _, line := range strings.Split(rendered, "\n") {
		r.WriteStdout(indent + line)
	}
}

func clampRatio(v float64) float64 {
	return math.Max(0.0, math.Min(1.0, v))
}

func barSegments(ratio float64, length int) (int, int, bool) {
	exact := ratio * float64(length)
	whole := min(int(math.Floor(exact)), length)
	rem := exact - float64(whole)
	if whole < length && rem > 0.0 {
		return whole, min(int(math.Floor(rem*8.0)), 7), true
	}
	return whole, 0, false
}

func renderVerticalBar(theme primitives.ThemeReader, useRich bool, opts BarOptions) string {
	ratio := clampRatio(opts.FillRatio)
	length := maxInt(opts.Length, 1)
	whole, partial, hasPartial := barSegments(ratio, length)

	fullGlyph := opts.FillGlyph
	if fullGlyph == "" {
		switch opts.Style {
		case BarThin:
			fullGlyph = primitives.BarVertThin
		case BarFractional:
			fullGlyph = primitives.BarVertBlocks[7]
		default:
			fullGlyph = primitives.BarVertStrong
		}
	}
	fgStyle := primitives.NewCellStyle(opts.ColorToken, false)
	renderCell := func(glyph string) string {
		return primitives.NewLine(primitives.LineSource{
			RepeatedGlyph: glyph,
			RepeatCount:   1,
			CellStyle:     fgStyle,
		}, primitives.LineStyle{}).Render(theme, useRich)
	}

	rows := make([]string, 0, length)
	partialCount := 0
	if hasPartial {
		partialCount = 1
	}
	for i := 0; i < length-(whole+partialCount); i++ {
		rows = append(rows, " ")
	}
	if hasPartial {
		glyph := primitives.BarVertThin
		if opts.Style == BarFractional {
			glyph = primitives.BarVertBlocks[partial]
		}
		rows = append(rows, renderCell(glyph))
	}
	for i := 0; i < whole; i++ {
		rows = append(rows, renderCell(fullGlyph))
	}
	return strings.Join(rows, "\n")
}
