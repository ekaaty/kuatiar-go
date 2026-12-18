/**
 * @file options.go
 * @brief Functional configuration options for ConsoleReporter and section titles.
 *
 * SPDX-FileCopyrightText: 2026 Christian Tosta
 * SPDX-License-Identifier: Apache-2.0
 */

package kuatiar

import "io"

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

// TitleOptions customizes optional header borders and color overrides.
type TitleOptions struct {
	UpLine     string
	SubLine    string
	NoSubLine  bool
	ColorToken string
}
