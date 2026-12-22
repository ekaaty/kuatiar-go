/**
 * @file span.go
 * @brief Inline styled text molecule (Span) and decoupled style descriptor (SpanStyle).
 *
 * SPDX-FileCopyrightText: 2026 Christian Tosta
 * SPDX-License-Identifier: Apache-2.0
 */

package primitives

import (
	"fmt"
	"strings"
)

// SpanRole identifies the semantic inline role of a Span.
type SpanRole string

const (
	SpanPlain         SpanRole = "plain"
	SpanBold          SpanRole = "bold"
	SpanItalic        SpanRole = "italic"
	SpanUnderline     SpanRole = "underline"
	SpanStrikethrough SpanRole = "strikethrough"
	SpanCode          SpanRole = "code"
	SpanKbd           SpanRole = "kbd"
	SpanMark          SpanRole = "mark"
	SpanLink          SpanRole = "link"
	SpanToken         SpanRole = "token"
)

// SpanStyle describes the cell styling, semantic role, and horizontal padding of a Span.
type SpanStyle struct {
	Cell CellStyle
	Role SpanRole
	Pad  int
	Arg  string
}

// NewSpanStyle constructs a SpanStyle for the given SpanRole and optional argument (URL or theme token).
func NewSpanStyle(role SpanRole, arg ...string) SpanStyle {
	var param string
	if len(arg) > 0 {
		param = arg[0]
	}

	var cell CellStyle
	pad := 0

	switch role {
	case SpanPlain:
	case SpanBold:
		cell.Bold = true
	case SpanItalic:
		cell.Italic = true
	case SpanUnderline:
		cell.Underline = true
	case SpanStrikethrough:
		cell.Strikethrough = true
	case SpanCode:
		cell = NewCellStyle("info", false)
		pad = 1
	case SpanKbd:
		cell = NewCellStyle("border", true)
		pad = 1
	case SpanMark:
		cell = NewCellStyle("warning", true)
		pad = 1
	case SpanLink:
		cell.FG = "link"
		cell.Underline = true
		cell.Link = param
	case SpanToken:
		cell = NewCellStyle(param, false)
	}

	return SpanStyle{
		Cell: cell,
		Role: role,
		Pad:  pad,
		Arg:  param,
	}
}

// Span represents an inline styled text segment.
type Span struct {
	Text  string
	Style SpanStyle
}

// NewSpan constructs a Span from text, role, and optional role argument (URL or theme token).
func NewSpan(text string, role SpanRole, arg ...string) Span {
	return Span{
		Text:  text,
		Style: NewSpanStyle(role, arg...),
	}
}

// Change updates the SpanRole and optional argument of an existing Span in place.
func (s *Span) Change(role SpanRole, arg ...string) {
	s.Style = NewSpanStyle(role, arg...)
}

// ToCells expands the Span into styled terminal Cells using the active theme.
func (s Span) ToCells(theme ThemeReader) []Cell {
	resolvedCell := s.Style.Cell
	if resolvedCell.BG != "" {
		bgHex := resolvedCell.BG
		if theme != nil {
			bgHex = theme.Color(resolvedCell.BG, resolvedCell.BG)
		}
		if s.Style.Role == SpanKbd || s.Style.Role == SpanMark {
			resolvedCell = NewCellStyle(bgHex, true)
		} else {
			resolvedCell.BG = bgHex
		}
	}
	margin := strings.Repeat(" ", s.Style.Pad)
	display := margin + s.Text + margin
	return NewLine(LineSource{
		Text:      display,
		CellStyle: resolvedCell,
	}, LineStyle{}).Cells
}

// Render formats the Span for rich ANSI output or plain-text fallback.
func (s Span) Render(theme ThemeReader, useRich bool) string {
	if !useRich {
		switch s.Style.Role {
		case SpanCode:
			return fmt.Sprintf("`%s`", s.Text)
		case SpanKbd:
			return fmt.Sprintf("[%s]", s.Text)
		case SpanLink:
			if s.Style.Arg != "" && s.Style.Arg != s.Text {
				return fmt.Sprintf("%s (%s)", s.Text, s.Style.Arg)
			}
			return s.Text
		default:
			return s.Text
		}
	}
	return NewLine(LineSource{
		Cells: s.ToCells(theme),
	}, LineStyle{}).Render(theme, true)
}

// VisibleWidth returns the visible terminal cell width of the rendered Span.
func (s Span) VisibleWidth(theme ThemeReader, useRich bool) int {
	return VisibleWidth(s.Render(theme, useRich))
}
