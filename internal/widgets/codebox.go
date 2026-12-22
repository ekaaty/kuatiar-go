/**
 * @file codebox.go
 * @brief Syntax-labeled fenced code block container (CodeBox) composed atop Surface.
 *
 * SPDX-FileCopyrightText: 2026 Christian Tosta
 * SPDX-License-Identifier: Apache-2.0
 */

package widgets

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/ekaaty/kuatiar-go/internal/primitives"
)

// CodeBoxOptions configures language badge, line numbers, indentation, and width for a CodeBox.
type CodeBoxOptions struct {
	Language    string
	LineNumbers bool
	Level       int
	Width       int
}

// CodeBox renders a fenced code block with optional top-right language label and line gutter.
type CodeBox struct {
	Code    string
	Options CodeBoxOptions
}

// NewCodeBox constructs a CodeBox widget.
func NewCodeBox(code string, opts CodeBoxOptions) CodeBox {
	return CodeBox{
		Code:    code,
		Options: opts,
	}
}

// Render emits the CodeBox to the given Reporter.
func (cb CodeBox) Render(r Reporter) {
	opts := cb.Options
	if r.IsJSON() {
		r.EmitEvent("codebox", map[string]any{
			"code":         cb.Code,
			"language":     nullableString(opts.Language),
			"line_numbers": opts.LineNumbers,
			"level":        opts.Level,
		})
		return
	}

	fallbackWidth := r.TerminalWidth(opts.Level)
	lang := strings.TrimSpace(opts.Language)
	padTop := 1
	if lang != "" {
		padTop = 0
	}

	style := primitives.SurfaceStyle{
		Width:        opts.Width,
		PadLeft:      2,
		PadRight:     0,
		PadTop:       padTop,
		PadBottom:    1,
		BGToken:      "bg_alt",
		LeftBarChar:  primitives.BlockLeftBar,
		LeftBarToken: "border",
		Line: primitives.LineStyle{
			Indent: opts.Level,
		},
	}

	innerW := style.InnerWidth(fallbackWidth)
	codeAreaW := innerW - 2
	if codeAreaW < 1 {
		codeAreaW = 1
	}

	theme := r.Theme()
	rawLines := strings.Split(strings.TrimRight(cb.Code, "\n"), "\n")
	numWidth := len(strconv.Itoa(maxInt(len(rawLines), 1)))

	lines := make([]primitives.Line, 0, padTop+len(rawLines)+3)
	for i := 0; i < padTop; i++ {
		lines = append(lines, primitives.Line{})
	}

	if lang != "" {
		tagText := " " + lang + " "
		tagBG := "#1e2124"
		if theme != nil {
			tagBG = theme.TintColor("bg_alt", "#000000", 0.15)
		}
		tagStyle := primitives.CellStyle{
			FG: "muted",
			BG: tagBG,
		}
		tagW := primitives.VisibleWidth(tagText)
		fillLen := innerW - tagW
		if fillLen < 0 {
			fillLen = 0
		}
		leftFill := strings.Repeat(" ", fillLen)
		cells := primitives.NewLine(primitives.LineSource{
			Text: leftFill,
		}, primitives.LineStyle{}).Cells
		cells = append(cells, primitives.NewLine(primitives.LineSource{
			Text:      tagText,
			CellStyle: tagStyle,
		}, primitives.LineStyle{}).Cells...)
		lines = append(lines, primitives.NewLine(primitives.LineSource{
			Cells: cells,
		}, primitives.LineStyle{}))
	}

	for idx, codeLine := range rawLines {
		if opts.LineNumbers {
			gutterStr := fmt.Sprintf("%*d │ ", numWidth, idx+1)
			gutterW := len([]rune(gutterStr))
			codeW := codeAreaW - gutterW
			if codeW < 1 {
				codeW = 1
			}
			blankGutter := strings.Repeat(" ", gutterW)
			for wrapIdx, segment := range primitives.WrapVisible(codeLine, codeW) {
				prefix := blankGutter
				if wrapIdx == 0 {
					prefix = gutterStr
				}
				spans := []primitives.Span{
					primitives.NewSpan(prefix, primitives.SpanToken, "muted"),
					primitives.NewSpan(segment, primitives.SpanPlain),
				}
				lines = append(lines, primitives.NewLine(primitives.LineSource{
					Spans: spans,
					Theme: theme,
				}, primitives.LineStyle{}))
			}
		} else {
			for _, segment := range primitives.WrapVisible(codeLine, codeAreaW) {
				lines = append(lines, primitives.NewLine(primitives.LineSource{
					Text: segment,
				}, primitives.LineStyle{}))
			}
		}
	}

	for i := 0; i < style.PadBottom; i++ {
		lines = append(lines, primitives.Line{})
	}

	surf := primitives.NewSurface(primitives.SurfaceSource{
		Lines: lines,
	}, style)
	for _, line := range surf.Render(theme, r.IsRich(), fallbackWidth) {
		r.WriteStdout(line)
	}
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
