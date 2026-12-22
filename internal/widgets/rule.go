/**
 * @file rule.go
 * @brief Horizontal separator Rule widget across indentation levels and stroke styles.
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

// Reporter defines the minimal rendering sink contract required by all widgets.
type Reporter interface {
	Theme() primitives.ThemeReader
	IsRich() bool
	IsJSON() bool
	TerminalWidth(level int) int
	WriteStdout(text string)
	WriteStderr(text string)
	EmitEvent(event string, payload map[string]any)
	Color(text, token string) string
	Bold(text, token string) string
	FormatMessage(msg string, level int, colorToken string) string
}

// Widget represents any reporter-agnostic visual component.
type Widget interface {
	Render(r Reporter)
}

// Rule draws a horizontal separator rule synchronized with terminal width.
type Rule struct {
	Level      int
	ColorToken string
	LineType   string
	Style      string
}

// NewRule constructs a Rule widget.
func NewRule(level int, colorToken, lineType, style string) Rule {
	return Rule{
		Level:      level,
		ColorToken: colorToken,
		LineType:   lineType,
		Style:      style,
	}
}

// Render emits the Rule to the given Reporter.
func (ru Rule) Render(r Reporter) {
	if r.IsJSON() {
		r.EmitEvent("line", map[string]any{
			"level":     ru.Level,
			"color":     nullableString(ru.ColorToken),
			"line_type": nullableString(ru.LineType),
			"style":     nullableString(ru.Style),
		})
		return
	}
	if ru.Level < 0 {
		return
	}

	resolvedColor := strings.TrimSpace(ru.ColorToken)
	if resolvedColor == "" {
		defaultKey := fmt.Sprintf("title_%d", ru.Level)
		if th := r.Theme(); th != nil {
			resolvedColor = th.Color(defaultKey, "default")
		} else {
			resolvedColor = "default"
		}
	}

	glyph := resolveLineGlyph(ru.Level, ru.LineType, ru.Style)
	renderedLine := " " + strings.Repeat(glyph, r.TerminalWidth(ru.Level))
	r.WriteStdout(r.FormatMessage(renderedLine, ru.Level, resolvedColor))
}

func resolveLineGlyph(level int, lineType, style string) string {
	resolvedType := strings.ToLower(strings.TrimSpace(lineType))
	if resolvedType == "" {
		switch level {
		case 0:
			resolvedType = "under"
		case 1:
			resolvedType = "solid"
		case 2:
			resolvedType = "dashed"
		default:
			resolvedType = "dotted"
		}
	}

	resolvedStyle := strings.ToLower(strings.TrimSpace(style))
	if resolvedStyle == "" {
		if level == 0 || level == 1 {
			resolvedStyle = "strong"
		} else {
			resolvedStyle = "thin"
		}
	}

	switch resolvedType + ":" + resolvedStyle {
	case "under:strong":
		return primitives.LineCharUnderStrong
	case "under:thin":
		return primitives.LineCharUnderThin
	case "dashed:strong":
		return primitives.LineCharDashedStrong
	case "dashed:thin":
		return primitives.LineCharDashedThin
	case "dotted:strong":
		return primitives.LineCharDottedStrong
	case "dotted:thin":
		return primitives.LineCharDottedThin
	case "solid:strong":
		return primitives.LineCharSolidStrong
	default:
		return primitives.LineCharSolidThin
	}
}

func nullableString(val string) any {
	if strings.TrimSpace(val) == "" {
		return nil
	}
	return val
}
