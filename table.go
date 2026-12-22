/**
 * @file table.go
 * @brief Dynamic N-column table styling and rendering helpers.
 *
 * SPDX-FileCopyrightText: 2026 Christian Tosta
 * SPDX-License-Identifier: Apache-2.0
 */

package kuatiar

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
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
		TitleLevel:   1,
		TitleColor:   "title_1",
		HeaderColor:  "title_1",
		HeaderLine:   "thin",
		BorderColor:  "border",
		TopBorder:    "strong",
		BottomBorder: "strong",
	}
}

// Table renders a structured N-column summary table preserving row order.
func (r *ConsoleReporter) Table(data TableData, styleCfg ...TableStyleConfig) {
	if len(data.Rows) == 0 && len(data.Headers) == 0 && data.Title == "" {
		return
	}

	if r.mode == OutputJSON {
		r.emitJSON(ProtocolEnvelope{
			Event:  "table",
			Text:   data.Title,
			Stream: "stdout",
			Data: map[string]any{
				"title":   data.Title,
				"headers": data.Headers,
				"rows":    data.Rows,
			},
		})
		return
	}

	cfg := DefaultTableStyle()
	if len(styleCfg) > 0 {
		cfg = styleCfg[0]
	}

	if data.Title != "" {
		lvl := cfg.TitleLevel
		if lvl <= 0 {
			lvl = 1
		}
		r.Title(data.Title, -lvl, TitleOptions{ColorToken: cfg.TitleColor})
	}

	colWidths := r.computeColumnWidths(data)
	if len(colWidths) == 0 {
		return
	}

	if !r.useRich {
		r.renderPlainTable(data, colWidths)
		return
	}
	r.renderRichTable(data, cfg, colWidths)
}

func (r *ConsoleReporter) computeColumnWidths(data TableData) []int {
	numCols := len(data.Headers)
	for _, row := range data.Rows {
		if len(row) > numCols {
			numCols = len(row)
		}
	}
	if numCols == 0 {
		return nil
	}

	widths := make([]int, numCols)
	for i, h := range data.Headers {
		if w := VisibleWidth(h); w > widths[i] {
			widths[i] = w
		}
	}
	for _, row := range data.Rows {
		for i := 0; i < numCols && i < len(row); i++ {
			if w := VisibleWidth(row[i]); w > widths[i] {
				widths[i] = w
			}
		}
	}

	const colPadding = 4
	totalWidth := r.TerminalWidth(1)
	usableWidth := totalWidth - ((numCols - 1) * colPadding)
	if usableWidth < numCols*4 {
		usableWidth = numCols * 4
	}

	sumNatural := 0
	for i := range widths {
		if widths[i] < 4 {
			widths[i] = 4
		}
		sumNatural += widths[i]
	}

	if sumNatural <= usableWidth {
		return widths
	}

	allocated := 0
	for i := 0; i < numCols; i++ {
		if i == numCols-1 {
			rem := usableWidth - allocated
			if rem < 4 {
				rem = 4
			}
			widths[i] = rem
		} else {
			w := (widths[i] * usableWidth) / sumNatural
			if w < 4 {
				w = 4
			}
			widths[i] = w
			allocated += w
		}
	}
	return widths
}

func (r *ConsoleReporter) renderRichTable(data TableData, cfg TableStyleConfig, colWidths []int) {
	if cfg.TopBorder != "" && cfg.TopBorder != "none" {
		r.Line(1, cfg.BorderColor, "solid", cfg.TopBorder)
	}

	numCols := len(colWidths)
	if hasNonEmptyCells(data.Headers) {
		hdrStyle := r.Theme.ResolveStyle(cfg.HeaderColor).Renderer(r.renderer).Bold(true)
		cells := make([]string, 0, numCols)
		for i := 0; i < numCols; i++ {
			val := cellAt(data.Headers, i)
			cell := padVisibleCell(hdrStyle.Render(val), colWidths[i])
			if i < numCols-1 {
				cell += strings.Repeat(" ", 3)
			}
			cells = append(cells, cell)
		}
		r.WriteStdout("    " + lipgloss.JoinHorizontal(lipgloss.Top, cells...))

		if cfg.HeaderLine != "" && cfg.HeaderLine != "none" {
			r.Line(1, cfg.BorderColor, "solid", cfg.HeaderLine)
		}
	}

	bodyStyle := r.Theme.ResolveStyle(cfg.BorderColor).Renderer(r.renderer)
	for _, row := range data.Rows {
		cells := make([]string, 0, numCols)
		for i := 0; i < numCols; i++ {
			val := cellAt(row, i)
			rendered := val
			if !strings.Contains(val, "\x1b") {
				rendered = bodyStyle.Render(val)
			}
			cell := padVisibleCell(rendered, colWidths[i])
			if i < numCols-1 {
				cell += strings.Repeat(" ", 3)
			}
			cells = append(cells, cell)
		}
		r.WriteStdout("    " + lipgloss.JoinHorizontal(lipgloss.Top, cells...))
	}

	if cfg.BottomBorder != "" && cfg.BottomBorder != "none" {
		r.Line(1, cfg.BorderColor, "solid", cfg.BottomBorder)
	}
	r.WriteStdout("")
}

func (r *ConsoleReporter) renderPlainTable(data TableData, colWidths []int) {
	r.WriteStdout("")
	numCols := len(colWidths)
	if hasNonEmptyCells(data.Headers) {
		parts := make([]string, 0, numCols)
		for i := 0; i < numCols; i++ {
			parts = append(parts, formatFixedCell(strings.ToUpper(cellAt(data.Headers, i)), colWidths[i]))
		}
		r.WriteStdout(r.FormatMessage(strings.Join(parts, "   "), 1, ""))
		r.Line(1, "", "", "thin")
	}

	for _, row := range data.Rows {
		parts := make([]string, 0, numCols)
		for i := 0; i < numCols; i++ {
			parts = append(parts, formatFixedCell(cellAt(row, i), colWidths[i]))
		}
		r.WriteStdout(r.FormatMessage(strings.Join(parts, "   "), 1, ""))
	}
	r.Line(1, "", "", "strong")
}

func hasNonEmptyCells(cells []string) bool {
	for _, c := range cells {
		if strings.TrimSpace(c) != "" {
			return true
		}
	}
	return false
}

func cellAt(row []string, idx int) string {
	if idx >= 0 && idx < len(row) {
		return row[idx]
	}
	return ""
}

func padVisibleCell(val string, width int) string {
	vw := VisibleWidth(val)
	if vw >= width {
		return val
	}
	return val + strings.Repeat(" ", width-vw)
}

func formatFixedCell(val string, width int) string {
	if VisibleWidth(val) > width && !strings.Contains(val, "\x1b") {
		runes := []rune(val)
		if len(runes) > width {
			return string(runes[:width])
		}
	}
	return padVisibleCell(val, width)
}

func indentBlock(block string, spaces int) string {
	prefix := strings.Repeat(" ", spaces)
	lines := strings.Split(block, "\n")
	for i, line := range lines {
		lines[i] = prefix + line
	}
	return strings.Join(lines, "\n")
}
