/**
 * @file progress.go
 * @brief Percentage Progress widget composed atop Bar with side/inside/hidden percentage and threshold bands.
 *
 * SPDX-FileCopyrightText: 2026 Christian Tosta
 * SPDX-License-Identifier: Apache-2.0
 */

package widgets

import (
	"fmt"
	"math"
	"strings"

	"github.com/ekaaty/kuatiar-go/internal/primitives"
)

// PercentPlacement controls where percentage text appears relative to the Progress bar.
type PercentPlacement string

const (
	PercentSide   PercentPlacement = "side"
	PercentInside PercentPlacement = "inside"
	PercentHidden PercentPlacement = "hidden"
)

// ThresholdBand maps a minimum percentage threshold (0..100) to a semantic color token.
type ThresholdBand struct {
	Percent float64
	Token   string
}

// ProgressOptions configures scale, label, percentage placement, embedded layout, and threshold bands.
type ProgressOptions struct {
	Max              float64
	Label            string
	PercentPlacement PercentPlacement
	Embedded         bool
	Width            int
	ColorToken       string
	SoftThreshold    *float64
	HardThreshold    *float64
	Thresholds       []ThresholdBand
}

// DefaultProgressOptions returns standard ProgressOptions (max 100, width 24, side percentage).
func DefaultProgressOptions() ProgressOptions {
	return ProgressOptions{
		Max:              100.0,
		PercentPlacement: PercentSide,
		Width:            24,
		ColorToken:       "highlight",
	}
}

// Progress renders a percentage gauge with optional threshold color bands.
type Progress struct {
	Value   float64
	Options ProgressOptions
}

// NewProgress constructs a Progress widget.
func NewProgress(value float64, opts ProgressOptions) Progress {
	if opts.Max <= 0.0 {
		opts.Max = 100.0
	}
	if opts.PercentPlacement == "" {
		opts.PercentPlacement = PercentSide
	}
	if opts.Width <= 0 {
		opts.Width = 24
	}
	if opts.ColorToken == "" {
		opts.ColorToken = "highlight"
	}
	return Progress{
		Value:   value,
		Options: opts,
	}
}

// Render emits the Progress gauge to the given Reporter.
func (p Progress) Render(r Reporter) {
	opts := p.Options
	safeMax := opts.Max
	if safeMax <= 0.0 {
		safeMax = 100.0
	}
	ratio := clampRatio(p.Value / safeMax)
	pct := int(math.Round(ratio * 100.0))
	activeToken := resolveProgressToken(float64(pct), opts)

	if r.IsJSON() {
		r.EmitEvent("progress", map[string]any{
			"value":    p.Value,
			"max":      safeMax,
			"percent":  pct,
			"label":    nullableString(opts.Label),
			"embedded": opts.Embedded,
			"token":    activeToken,
		})
		return
	}

	var barStr string
	if opts.PercentPlacement == PercentInside {
		barStr = renderInsidePercentBar(r.Theme(), r.IsRich(), opts.Width, ratio, pct, activeToken)
	} else {
		barStr = NewBar(BarOptions{
			Direction:  BarHorizontal,
			Style:      BarFractional,
			Length:     opts.Width,
			FillRatio:  ratio,
			ColorToken: activeToken,
			TrackToken: "border",
		}).BuildHorizontalLine().Render(r.Theme(), r.IsRich())
	}

	pctSuffix := ""
	if opts.PercentPlacement == PercentSide {
		pctSuffix = fmt.Sprintf(" %3d%%", pct)
	}

	labelPrefix := ""
	if trimmed := strings.TrimSpace(opts.Label); trimmed != "" {
		labelPrefix = trimmed + " "
	}

	composed := fmt.Sprintf("%s[%s]%s", labelPrefix, barStr, pctSuffix)
	if opts.Embedded {
		r.WriteStdout(composed)
	} else {
		r.WriteStdout("  " + composed)
	}
}

func renderInsidePercentBar(theme primitives.ThemeReader, useRich bool, width int, ratio float64, pct int, activeToken string) string {
	length := width
	if length < 6 {
		length = 6
	}
	barLine := NewBar(BarOptions{
		Direction:  BarHorizontal,
		Style:      BarFractional,
		Length:     length,
		FillRatio:  ratio,
		FillGlyph:  "█",
		TrackGlyph: "─",
		ColorToken: activeToken,
		TrackToken: "border",
		Level:      0,
	}).BuildHorizontalLine()

	badge := []rune(fmt.Sprintf(" %d%% ", pct))
	start := 0
	if length > len(badge) {
		start = (length - len(badge)) / 2
	}
	filledCells := int(math.Round(ratio * float64(length)))
	if filledCells > length {
		filledCells = length
	}

	fillHex := activeToken
	if theme != nil {
		fillHex = theme.Color(activeToken, activeToken)
	}
	fillFG := primitives.ContrastForeground(fillHex)

	for offset, ch := range badge {
		pos := start + offset
		if pos >= len(barLine.Cells) {
			break
		}
		barLine.Cells[pos].Ch = ch
		barLine.Cells[pos].Width = 1
		if pos < filledCells {
			barLine.Cells[pos].Style = primitives.CellStyle{
				FG:   fillFG,
				BG:   fillHex,
				Bold: true,
			}
		} else {
			barLine.Cells[pos].Style = primitives.CellStyle{
				FG:   "default",
				Bold: true,
			}
		}
	}

	return primitives.NewLine(primitives.LineSource{
		Cells: barLine.Cells,
	}, primitives.LineStyle{}).Render(theme, useRich)
}

func resolveProgressToken(pct float64, opts ProgressOptions) string {
	if len(opts.Thresholds) > 0 {
		chosen := opts.ColorToken
		for _, band := range opts.Thresholds {
			if pct >= band.Percent {
				chosen = band.Token
			}
		}
		return chosen
	}
	if opts.HardThreshold != nil && pct >= *opts.HardThreshold {
		return "error"
	}
	if opts.SoftThreshold != nil && pct >= *opts.SoftThreshold {
		return "warning"
	}
	return opts.ColorToken
}
