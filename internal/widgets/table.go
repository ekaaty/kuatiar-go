/**
 * @file table.go
 * @brief Multi-column dynamic Table widget and styling configuration.
 *
 * SPDX-FileCopyrightText: 2026 Christian Tosta
 * SPDX-License-Identifier: Apache-2.0
 */

package widgets

import (
	"strings"

	"github.com/ekaaty/kuatiar-go/internal/primitives"
)

// TableData defines the structured input for rendering an N-column summary table.
type TableData struct {
	Title   string
	Headers []string
	Rows    [][]string
}

// TableStyleConfig configures borders, header colors, and line styles for tables.
type TableStyleConfig struct {
	TitleLevel   int
	TitleColor   string
	HeaderColor  string
	HeaderLine   string
	BorderColor  string
	TopBorder    string
	BottomBorder string
}

// DefaultTableStyle returns the standard visual configuration for Kuatiar tables.
func DefaultTableStyle() TableStyleConfig {
	return TableStyleConfig{
		TitleLevel:   2,
		TitleColor:   "title_1",
		HeaderColor:  "title_0",
		HeaderLine:   "thin",
		BorderColor:  "border",
		TopBorder:    "strong",
		BottomBorder: "strong",
	}
}

// Table renders a structured N-column summary table preserving row order.
type Table struct {
	Data  TableData
	Style TableStyleConfig
}

// NewTable constructs a Table widget.
func NewTable(data TableData, style TableStyleConfig) Table {
	if style == (TableStyleConfig{}) {
		style = DefaultTableStyle()
	}
	return Table{
		Data:  data,
		Style: style,
	}
}

// Render emits the Table to the given Reporter.
func (tb Table) Render(r Reporter) {
	if r.IsJSON() {
		r.EmitEvent("table", map[string]any{
			"title":   tb.Data.Title,
			"headers": tb.Data.Headers,
			"rows":    tb.Data.Rows,
		})
		return
	}

	if len(tb.Data.Rows) == 0 && len(tb.Data.Headers) == 0 && tb.Data.Title == "" {
		return
	}

	if tb.Data.Title != "" {
		lvl := tb.Style.TitleLevel
		if lvl <= 0 {
			lvl = 1
		}
		NewTitle(tb.Data.Title, -lvl, TitleOptions{
			ColorToken: tb.Style.TitleColor,
		}).Render(r)
	}

	widths := computeColumnWidths(tb.Data, r.TerminalWidth(1))
	if len(widths) > 0 {
		tb.renderRows(r, widths)
	}
}

func emitTableRule(r Reporter, rich bool, color, style string) {
	if style == "" || style == "none" {
		return
	}
	if rich {
		NewRule(1, color, "solid", style).Render(r)
	} else {
		NewRule(1, "", "", style).Render(r)
	}
}

func (tb Table) renderRows(r Reporter, widths []int) {
	rich := r.IsRich()
	cfg := tb.Style

	if rich {
		emitTableRule(r, true, cfg.BorderColor, cfg.TopBorder)
	} else {
		r.WriteStdout("")
	}

	if hasNonEmptyCells(tb.Data.Headers) {
		hdrCells := make([]string, len(tb.Data.Headers))
		for i, h := range tb.Data.Headers {
			if rich {
				hdrCells[i] = primitives.SanitizeTerminalEscapes(h)
			} else {
				hdrCells[i] = strings.ToUpper(primitives.StripANSI(h))
			}
		}
		line := formatTableCells(hdrCells, widths, func(cell string) string {
			if !rich || strings.Contains(cell, "\x1b") {
				return cell
			}
			return r.Bold(cell, cfg.HeaderColor)
		})
		r.WriteStdout("    " + line)
		emitTableRule(r, rich, cfg.BorderColor, cfg.HeaderLine)
	}

	for _, row := range tb.Data.Rows {
		line := formatTableCells(row, widths, func(cell string) string {
			if !rich {
				return primitives.StripANSI(cell)
			}
			safe := primitives.SanitizeTerminalEscapes(cell)
			if strings.Contains(safe, "\x1b") {
				return safe
			}
			return r.Color(safe, "default")
		})
		r.WriteStdout("    " + line)
	}

	emitTableRule(r, rich, cfg.BorderColor, cfg.BottomBorder)
	if rich {
		r.WriteStdout("")
	}
}

func computeColumnWidths(data TableData, termWidth int) []int {
	cols := len(data.Headers)
	for _, row := range data.Rows {
		if len(row) > cols {
			cols = len(row)
		}
	}
	if cols == 0 {
		return nil
	}

	maxW := make([]int, cols)
	for i := range maxW {
		maxW[i] = 4
	}
	for i, h := range data.Headers {
		if w := primitives.VisibleWidth(h); w > maxW[i] {
			maxW[i] = w
		}
	}
	for _, row := range data.Rows {
		for i := 0; i < cols && i < len(row); i++ {
			if w := primitives.VisibleWidth(row[i]); w > maxW[i] {
				maxW[i] = w
			}
		}
	}

	avail := termWidth - (6 + ((cols - 1) * 3))
	if avail < cols*6 {
		avail = cols * 6
	}
	total := 0
	for _, w := range maxW {
		total += w
	}
	if total <= avail {
		return maxW
	}
	for i, w := range maxW {
		scaled := (w * avail) / total
		if scaled < 6 {
			scaled = 6
		}
		maxW[i] = scaled
	}
	return maxW
}

func formatTableCells(cells []string, widths []int, paint func(string) string) string {
	last := len(widths) - 1
	var b strings.Builder
	for i, w := range widths {
		raw := ""
		if i < len(cells) {
			raw = cells[i]
		}
		if i == last {
			b.WriteString(paint(raw))
		} else {
			pad := w - primitives.VisibleWidth(raw)
			if pad < 0 {
				pad = 0
			}
			padded := raw + strings.Repeat(" ", pad) + "   "
			b.WriteString(paint(padded))
		}
	}
	return b.String()
}

func hasNonEmptyCells(cells []string) bool {
	for _, c := range cells {
		if strings.TrimSpace(c) != "" {
			return true
		}
	}
	return false
}
