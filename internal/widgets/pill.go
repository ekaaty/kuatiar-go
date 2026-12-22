/**
 * @file pill.go
 * @brief Contrasting Pill widget (label and icon-prefixed badge) with automatic WCAG contrast.
 *
 * SPDX-FileCopyrightText: 2026 Christian Tosta
 * SPDX-License-Identifier: Apache-2.0
 */

package widgets

import (
	"fmt"
	"strings"

	"github.com/ekaaty/kuatiar-go/internal/primitives"
)

// Pill renders a padded contrasting label or icon-prefixed badge.
type Pill struct {
	Text    string
	Icon    string
	BGToken string
}

// NewPill constructs a Pill widget.
func NewPill(text, icon, bgToken string) Pill {
	if strings.TrimSpace(bgToken) == "" {
		bgToken = "info"
	}
	return Pill{
		Text:    text,
		Icon:    icon,
		BGToken: bgToken,
	}
}

// FormatInline renders the Pill as an inline ANSI or plain-text string without trailing newlines.
func (p Pill) FormatInline(theme primitives.ThemeReader, useRich bool) string {
	combined := p.Text
	if ic := strings.TrimSpace(p.Icon); ic != "" {
		combined = ic + " " + p.Text
	}
	if !useRich {
		return fmt.Sprintf("[ %s ]", combined)
	}
	bgHex := p.BGToken
	if theme != nil {
		bgHex = theme.Color(p.BGToken, p.BGToken)
	}
	return primitives.NewLine(primitives.LineSource{
		Text:      "  " + combined + "  ",
		CellStyle: primitives.NewCellStyle(bgHex, true),
	}, primitives.LineStyle{}).Render(theme, true)
}

// Render emits the Pill to the given Reporter.
func (p Pill) Render(r Reporter) {
	if r.IsJSON() {
		ev := "label"
		if strings.TrimSpace(p.Icon) != "" {
			ev = "badge"
		}
		r.EmitEvent(ev, map[string]any{
			"icon":  nullableString(p.Icon),
			"text":  p.Text,
			"token": p.BGToken,
		})
		return
	}
	rendered := p.FormatInline(r.Theme(), r.IsRich())
	r.WriteStdout("  " + rendered)
}
