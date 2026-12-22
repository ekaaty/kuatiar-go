/**
 * @file title.go
 * @brief Hierarchical section Title widget with automatic indicator and optional horizontal rules.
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

// TitleOptions customizes optional header borders, color overrides, and casing.
type TitleOptions struct {
	RuleBefore  string
	RuleAfter   string
	NoRuleAfter bool
	ColorToken  string
	NoUppercase bool
}

// DefaultTitleOptions returns the default TitleOptions (uppercase enabled).
func DefaultTitleOptions() TitleOptions {
	return TitleOptions{}
}

// Title renders a hierarchical section header with indicator glyphs and rules.
type Title struct {
	Text    string
	Level   int
	Options TitleOptions
}

// NewTitle constructs a Title widget.
func NewTitle(text string, level int, opts TitleOptions) Title {
	return Title{
		Text:    text,
		Level:   level,
		Options: opts,
	}
}

// Render emits the Title to the given Reporter.
func (t Title) Render(r Reporter) {
	uppercase := !t.Options.NoUppercase

	if r.IsJSON() {
		r.EmitEvent("title", map[string]any{
			"text":          t.Text,
			"level":         t.Level,
			"color":         nullableString(t.Options.ColorToken),
			"no_rule_after": t.Options.NoRuleAfter,
			"uppercase":     uppercase,
		})
		return
	}

	indicator := primitives.TitleIndicatorForLevel(t.Level)
	if t.Options.RuleBefore != "" {
		NewRule(t.Level, t.Options.ColorToken, "", t.Options.RuleBefore).Render(r)
	}

	displayLevel := t.Level
	if t.Level < 0 {
		displayLevel = 1
	}

	resolvedColor := strings.TrimSpace(t.Options.ColorToken)
	if resolvedColor == "" {
		if t.Level >= 0 && t.Level <= 5 {
			resolvedColor = fmt.Sprintf("title_%d", t.Level)
		} else {
			resolvedColor = "default"
		}
	}

	heading := t.Text
	if uppercase {
		heading = strings.ToUpper(t.Text)
	}
	header := r.FormatMessage(fmt.Sprintf("%s %s", indicator, heading), displayLevel, resolvedColor)
	r.WriteStdout("\n " + header)

	if !t.Options.NoRuleAfter {
		NewRule(t.Level, t.Options.ColorToken, "", t.Options.RuleAfter).Render(r)
	}
}
