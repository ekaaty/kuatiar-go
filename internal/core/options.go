/**
 * @file options.go
 * @brief Functional configuration options and builder methods for ConsoleReporter.
 *
 * SPDX-FileCopyrightText: 2026 Christian Tosta
 * SPDX-License-Identifier: Apache-2.0
 */

package core

import (
	"io"

	"github.com/ekaaty/kuatiar-go/internal/widgets"
)

// ReporterOption configures a ConsoleReporter instance via functional options.
type ReporterOption func(*ConsoleReporter)

// WithTheme sets the semantic Theme on the reporter.
func WithTheme(t *Theme) ReporterOption {
	return func(r *ConsoleReporter) {
		if t != nil {
			r.Theme = t
		}
	}
}

// WithWriters injects custom stdout and stderr writers for testing or redirection.
func WithWriters(stdout, stderr io.Writer) ReporterOption {
	return func(r *ConsoleReporter) {
		if stdout != nil {
			r.stdout = stdout
		}
		if stderr != nil {
			r.stderr = stderr
		}
	}
}

// WithRich toggles ANSI color/style rendering (false forces plain-text headless mode).
func WithRich(enabled bool) ReporterOption {
	return func(r *ConsoleReporter) {
		if enabled {
			r.configuredMode = OutputRich
		} else {
			r.configuredMode = OutputPlain
		}
	}
}

// WithOutputMode explicitly configures the reporter output mode (auto, rich, plain, json).
func WithOutputMode(mode OutputMode) ReporterOption {
	return func(r *ConsoleReporter) {
		r.configuredMode = mode
	}
}

// WithWidth overrides automatic terminal width detection.
func WithWidth(columns int) ReporterOption {
	return func(r *ConsoleReporter) {
		r.fixedWidth = columns
	}
}

// WithTheme chains a Theme override on an existing ConsoleReporter.
func (r *ConsoleReporter) WithTheme(t *Theme) *ConsoleReporter {
	if t != nil {
		r.Theme = t
	}
	return r
}

// WithWriters chains custom stdout/stderr writers on an existing ConsoleReporter.
func (r *ConsoleReporter) WithWriters(stdout, stderr io.Writer) *ConsoleReporter {
	if stdout != nil {
		r.stdout = stdout
	}
	if stderr != nil {
		r.stderr = stderr
	}
	return r
}

// WithRich chains ANSI rich rendering mode on an existing ConsoleReporter.
func (r *ConsoleReporter) WithRich(enabled bool) *ConsoleReporter {
	r.useRich = enabled
	if enabled {
		r.mode = OutputRich
	} else if r.mode != OutputJSON {
		r.mode = OutputPlain
	}
	return r
}

// WithWidth chains a fixed terminal column width on an existing ConsoleReporter.
func (r *ConsoleReporter) WithWidth(columns int) *ConsoleReporter {
	r.fixedWidth = columns
	return r
}

// WithJSON chains JSONL protocol streaming mode on an existing ConsoleReporter.
func (r *ConsoleReporter) WithJSON(enabled bool) *ConsoleReporter {
	if enabled {
		r.mode = OutputJSON
		r.useRich = false
	} else {
		r.mode = ResolveOutputMode(OutputAuto, r.stdout)
		r.useRich = r.mode == OutputRich
	}
	return r
}

// TitleOptions customizes optional header borders, color overrides, and casing.
type TitleOptions struct {
	UpLine      string
	SubLine     string
	NoSubLine   bool
	RuleBefore  string
	RuleAfter   string
	NoRuleAfter bool
	ColorToken  string
	NoUppercase bool
}

func (o TitleOptions) toWidgetOptions() widgets.TitleOptions {
	before := o.RuleBefore
	if before == "" {
		before = o.UpLine
	}
	after := o.RuleAfter
	if after == "" {
		after = o.SubLine
	}
	return widgets.TitleOptions{
		RuleBefore:  before,
		RuleAfter:   after,
		NoRuleAfter: o.NoRuleAfter || o.NoSubLine,
		ColorToken:  o.ColorToken,
		NoUppercase: o.NoUppercase,
	}
}

// NewTitle constructs a Title widget from public TitleOptions.
func NewTitle(text string, level int, opts ...TitleOptions) widgets.Title {
	var opt TitleOptions
	if len(opts) > 0 {
		opt = opts[0]
	}
	return widgets.NewTitle(text, level, opt.toWidgetOptions())
}
