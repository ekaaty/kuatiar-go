/**
 * @file richtext.go
 * @brief Structured inline text spans (RichText / TextSpan) with ANSI, OSC 8, and plain rendering.
 *
 * SPDX-FileCopyrightText: 2026 Christian Tosta
 * SPDX-License-Identifier: Apache-2.0
 */

package kuatiar

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/charmbracelet/lipgloss"
)

// SpanKind identifies the semantic inline role of a TextSpan.
type SpanKind string

const (
	SpanPlain         SpanKind = "plain"
	SpanBold          SpanKind = "bold"
	SpanItalic        SpanKind = "italic"
	SpanUnderline     SpanKind = "underline"
	SpanStrikethrough SpanKind = "strikethrough"
	SpanCode          SpanKind = "code"
	SpanKbd           SpanKind = "kbd"
	SpanMark          SpanKind = "mark"
	SpanLink          SpanKind = "link"
	SpanStyled        SpanKind = "styled"
)

// TextSpan represents an atomic inline styled segment within RichText.
type TextSpan struct {
	Text      string
	Kind      SpanKind
	URL       string
	StyleExpr string
}

// PlainSpan creates an unstyled text span.
func PlainSpan(text string) TextSpan { return TextSpan{Text: text, Kind: SpanPlain} }

// BoldSpan creates a bold inline span.
func BoldSpan(text string) TextSpan { return TextSpan{Text: text, Kind: SpanBold} }

// ItalicSpan creates an italic inline span.
func ItalicSpan(text string) TextSpan { return TextSpan{Text: text, Kind: SpanItalic} }

// UnderlineSpan creates an underlined inline span.
func UnderlineSpan(text string) TextSpan { return TextSpan{Text: text, Kind: SpanUnderline} }

// StrikethroughSpan creates a strikethrough inline span.
func StrikethroughSpan(text string) TextSpan { return TextSpan{Text: text, Kind: SpanStrikethrough} }

// CodeSpan creates an inline code span.
func CodeSpan(text string) TextSpan { return TextSpan{Text: text, Kind: SpanCode} }

// KbdSpan creates a keyboard keycap span.
func KbdSpan(text string) TextSpan { return TextSpan{Text: text, Kind: SpanKbd} }

// MarkSpan creates a highlighted mark span.
func MarkSpan(text string) TextSpan { return TextSpan{Text: text, Kind: SpanMark} }

// LinkSpan creates an OSC 8 terminal hyperlink span.
func LinkSpan(text, url string) TextSpan { return TextSpan{Text: text, Kind: SpanLink, URL: url} }

// StyledSpan creates a span styled with a custom theme token or style expression.
func StyledSpan(text, styleExpr string) TextSpan {
	return TextSpan{Text: text, Kind: SpanStyled, StyleExpr: styleExpr}
}

// Render formats the TextSpan for rich ANSI output or plain-text fallback.
func (s TextSpan) Render(theme *Theme, useRich bool) string {
	if theme == nil {
		theme = BuiltinDefaultTheme()
	}

	if !useRich {
		switch s.Kind {
		case SpanCode:
			return fmt.Sprintf("`%s`", s.Text)
		case SpanKbd:
			return fmt.Sprintf("[%s]", s.Text)
		case SpanLink:
			if s.URL != "" && s.URL != s.Text {
				return fmt.Sprintf("%s (%s)", s.Text, s.URL)
			}
			return s.Text
		default:
			return s.Text
		}
	}

	switch s.Kind {
	case SpanPlain:
		return s.Text
	case SpanBold:
		return lipgloss.NewStyle().Bold(true).Render(s.Text)
	case SpanItalic:
		return lipgloss.NewStyle().Italic(true).Render(s.Text)
	case SpanUnderline:
		return lipgloss.NewStyle().Underline(true).Render(s.Text)
	case SpanStrikethrough:
		return lipgloss.NewStyle().Strikethrough(true).Render(s.Text)
	case SpanCode:
		return theme.ResolveStyle("info").Render(" " + s.Text + " ")
	case SpanKbd:
		bg := theme.Color("border", "#6c737a")
		fg := ContrastForeground(bg)
		return ParseStyleExpr(fmt.Sprintf("bold %s on %s", fg, bg)).Render(" " + s.Text + " ")
	case SpanMark:
		bg := theme.Color("warning", "#f67400")
		fg := ContrastForeground(bg)
		return ParseStyleExpr(fmt.Sprintf("bold %s on %s", fg, bg)).Render(" " + s.Text + " ")
	case SpanLink:
		styled := theme.ResolveStyle("link").Underline(true).Render(s.Text)
		safeURL := sanitizeOSC8URL(s.URL)
		return fmt.Sprintf("\x1b]8;;%s\x1b\\%s\x1b]8;;\x1b\\", safeURL, styled)
	case SpanStyled:
		return theme.ResolveStyle(s.StyleExpr).Render(s.Text)
	default:
		return s.Text
	}
}

// RichText holds an ordered sequence of semantic inline TextSpan items.
type RichText struct {
	Spans []TextSpan
}

// NewRichText constructs a RichText sequence from optional initial spans.
func NewRichText(spans ...TextSpan) RichText {
	out := make([]TextSpan, len(spans))
	copy(out, spans)
	return RichText{Spans: out}
}

// Push appends a TextSpan and returns the updated RichText for fluent chaining.
func (rt RichText) Push(span TextSpan) RichText {
	rt.Spans = append(rt.Spans, span)
	return rt
}

// PlainText concatenates the raw text of all spans without markup or ANSI codes.
func (rt RichText) PlainText() string {
	var b strings.Builder
	for _, s := range rt.Spans {
		b.WriteString(s.Text)
	}
	return b.String()
}

// Render renders all spans into a single terminal string.
func (rt RichText) Render(theme *Theme, useRich bool) string {
	var b strings.Builder
	for _, s := range rt.Spans {
		b.WriteString(s.Render(theme, useRich))
	}
	return b.String()
}

// VisibleWidth returns the visible terminal cell width of the rendered RichText.
func (rt RichText) VisibleWidth(theme *Theme, useRich bool) int {
	return VisibleWidth(rt.Render(theme, useRich))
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
