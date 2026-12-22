/**
 * @file alert.go
 * @brief GitHub-Flavored Markdown semantic callout Alert composed atop Surface.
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

// AlertKind identifies the semantic category of a GitHub-Flavored Markdown callout alert.
type AlertKind string

const (
	AlertNote      AlertKind = "note"
	AlertTip       AlertKind = "tip"
	AlertImportant AlertKind = "important"
	AlertWarning   AlertKind = "warning"
	AlertCaution   AlertKind = "caution"
)

// ParseAlertKind normalizes a string alert type name into an AlertKind.
func ParseAlertKind(name string) AlertKind {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "tip":
		return AlertTip
	case "important":
		return AlertImportant
	case "warning", "warn":
		return AlertWarning
	case "caution", "danger", "error":
		return AlertCaution
	default:
		return AlertNote
	}
}

// Label returns the uppercase header text for the AlertKind.
func (k AlertKind) Label() string {
	switch k {
	case AlertTip:
		return "TIP"
	case AlertImportant:
		return "IMPORTANT"
	case AlertWarning:
		return "WARNING"
	case AlertCaution:
		return "CAUTION"
	default:
		return "NOTE"
	}
}

// Icon returns the semantic Unicode glyph for the AlertKind.
func (k AlertKind) Icon() string {
	switch k {
	case AlertTip:
		return primitives.AlertTipIcon
	case AlertImportant:
		return primitives.AlertImportantIcon
	case AlertWarning:
		return primitives.AlertWarningIcon
	case AlertCaution:
		return primitives.AlertCautionIcon
	default:
		return primitives.AlertNoteIcon
	}
}

// Token returns the semantic theme color token for the AlertKind.
func (k AlertKind) Token() string {
	switch k {
	case AlertTip:
		return "success"
	case AlertImportant:
		return "debug"
	case AlertWarning:
		return "warning"
	case AlertCaution:
		return "error"
	default:
		return "info"
	}
}

// Alert renders a tinted GFM semantic callout box in block or compact layout.
type Alert struct {
	Kind    AlertKind
	Text    string
	Compact bool
}

// NewAlert constructs an Alert widget.
func NewAlert(kind AlertKind, text string, compact bool) Alert {
	if kind == "" {
		kind = AlertNote
	}
	return Alert{
		Kind:    kind,
		Text:    text,
		Compact: compact,
	}
}

// Render emits the Alert to the given Reporter.
func (a Alert) Render(r Reporter) {
	if r.IsJSON() {
		r.EmitEvent("alert", map[string]any{
			"kind":    string(a.Kind),
			"text":    a.Text,
			"compact": a.Compact,
		})
		return
	}

	token := a.Kind.Token()
	fallbackWidth := r.TerminalWidth(1)
	style := primitives.SurfaceStyle{
		PadLeft:      2,
		PadRight:     2,
		PadTop:       1,
		PadBottom:    1,
		BGToken:      token,
		TintAlpha:    0.16,
		HasTint:      true,
		LeftBarChar:  primitives.BlockLeftBar,
		LeftBarToken: token,
		Line: primitives.LineStyle{
			Indent: 1,
		},
	}

	headerLabel := fmt.Sprintf("[%s]", a.Kind.Label())
	if r.IsRich() {
		headerLabel = fmt.Sprintf("%s %s", a.Kind.Icon(), a.Kind.Label())
	}
	headerSpan := primitives.NewSpan(headerLabel, primitives.SpanToken, token)
	headerSpan.Style.Cell.Bold = true

	innerW := style.InnerWidth(fallbackWidth)
	theme := r.Theme()
	lines := make([]primitives.Line, 0, style.PadTop+style.PadBottom+4)
	for i := 0; i < style.PadTop; i++ {
		lines = append(lines, primitives.Line{})
	}

	if a.Compact {
		prefix := headerSpan.Text + " "
		for idx, raw := range primitives.WrapVisible(prefix+a.Text, innerW) {
			if idx == 0 {
				spans := []primitives.Span{
					headerSpan,
					primitives.NewSpan(" "+strings.TrimPrefix(raw, prefix), primitives.SpanPlain),
				}
				lines = append(lines, primitives.NewLine(primitives.LineSource{
					Spans: spans,
					Theme: theme,
				}, primitives.LineStyle{}))
			} else {
				lines = append(lines, primitives.NewLine(primitives.LineSource{
					Text: raw,
				}, primitives.LineStyle{}))
			}
		}
	} else {
		lines = append(lines, primitives.NewLine(primitives.LineSource{
			Spans: []primitives.Span{headerSpan},
			Theme: theme,
		}, primitives.LineStyle{}))
		lines = append(lines, primitives.Line{})
		for _, raw := range primitives.WrapVisible(a.Text, innerW) {
			lines = append(lines, primitives.NewLine(primitives.LineSource{
				Text: raw,
			}, primitives.LineStyle{}))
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
