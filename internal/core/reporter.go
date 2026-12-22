/**
 * @file reporter.go
 * @brief Generic Reporter/Widget contracts and ConsoleReporter terminal implementation.
 *
 * SPDX-FileCopyrightText: 2026 Christian Tosta
 * SPDX-License-Identifier: Apache-2.0
 */

package core

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/ekaaty/kuatiar-go/internal/primitives"
	"github.com/ekaaty/kuatiar-go/internal/widgets"
	"golang.org/x/term"
)

// Widget represents any reporter-agnostic visual component.
type Widget = widgets.Widget

// Reporter defines the backend-agnostic semantic rendering interface.
type Reporter = widgets.Reporter

// ConsoleReporter is the semantic CLI rendering engine with dynamic indentation.
type ConsoleReporter struct {
	Theme          *Theme
	stdout         io.Writer
	stderr         io.Writer
	configuredMode OutputMode
	mode           OutputMode
	useRich        bool
	fixedWidth     int
}

// NewConsoleReporter constructs a ConsoleReporter with dependency injection and TTY auto-detection.
func NewConsoleReporter(opts ...ReporterOption) *ConsoleReporter {
	r := &ConsoleReporter{
		Theme:          DefaultTheme(),
		stdout:         os.Stdout,
		stderr:         os.Stderr,
		configuredMode: OutputAuto,
	}
	for _, opt := range opts {
		opt(r)
	}
	r.mode = ResolveOutputMode(r.configuredMode, r.stdout)
	r.useRich = r.mode == OutputRich
	return r
}

// Mode returns the resolved OutputMode active on this reporter.
func (r *ConsoleReporter) Mode() OutputMode { return r.mode }

// IsRich reports whether ANSI TrueColor rendering is active.
func (r *ConsoleReporter) IsRich() bool { return r.useRich }

// IsJSON reports whether JSONL event streaming mode is active.
func (r *ConsoleReporter) IsJSON() bool { return r.mode == OutputJSON }

func (r *ConsoleReporter) themeReader() primitives.ThemeReader {
	if r.Theme == nil {
		return BuiltinDefaultTheme()
	}
	return r.Theme
}

// Tab generates dynamic indentation spacing based on nesting level.
func Tab(level int) string {
	if level <= 0 {
		return ""
	}
	return strings.Repeat("  ", level)
}

func (r *ConsoleReporter) renderStyledText(text, token string, bold bool) string {
	st := primitives.NewCellStyle(token, false)
	st.Bold = bold
	return primitives.NewLine(primitives.LineSource{
		Text:      text,
		CellStyle: st,
	}, primitives.LineStyle{}).Render(r.themeReader(), r.useRich)
}

// Color renders text styled with a semantic theme token.
func (r *ConsoleReporter) Color(text, token string) string {
	return r.renderStyledText(text, token, false)
}

// Bold renders bold text styled with a semantic theme token.
func (r *ConsoleReporter) Bold(text, token string) string {
	return r.renderStyledText(text, token, true)
}

// FormatMessage formats text with indentation and optional semantic theme styling.
func (r *ConsoleReporter) FormatMessage(msg string, level int, colorToken string) string {
	cleaned := strings.TrimSpace(colorToken)
	if !r.useRich || cleaned == "" || strings.EqualFold(cleaned, "none") {
		return Tab(level) + msg
	}
	cellStyle := primitives.NewCellStyle(cleaned, false)
	lines := strings.Split(msg, "\n")
	out := make([]string, len(lines))
	for i, line := range lines {
		indent := 0
		if i == 0 {
			indent = level
		}
		out[i] = primitives.NewLine(primitives.LineSource{
			Text:      line,
			CellStyle: cellStyle,
		}, primitives.LineStyle{Indent: indent}).Render(r.themeReader(), true)
	}
	return strings.Join(out, "\n")
}

// WriteStdout writes a line to the configured standard output stream.
func (r *ConsoleReporter) WriteStdout(text string) { _, _ = fmt.Fprintln(r.stdout, text) }

// WriteStderr writes a line to the configured standard error stream.
func (r *ConsoleReporter) WriteStderr(text string) { _, _ = fmt.Fprintln(r.stderr, text) }

// TerminalWidth computes available horizontal line width adjusted for indentation level.
func (r *ConsoleReporter) TerminalWidth(level int) int {
	columns := 80
	if r.fixedWidth > 0 {
		columns = r.fixedWidth
	} else if f, ok := r.stdout.(*os.File); ok {
		if w, _, err := term.GetSize(int(f.Fd())); err == nil && w > 0 {
			columns = w
		}
	}
	if level < 0 {
		level = 0
	}
	if avail := columns - (level*2 + 4); avail >= 10 {
		return avail
	}
	return 10
}

// Render renders any Widget onto this ConsoleReporter.
func (r *ConsoleReporter) Render(w Widget) {
	if w != nil {
		w.Render(&reporterAdapter{r})
	}
}

type reporterAdapter struct{ *ConsoleReporter }

func (a *reporterAdapter) Theme() primitives.ThemeReader { return a.themeReader() }

func firstOrDefault[T any](opts []T, def T) T {
	if len(opts) > 0 {
		return opts[0]
	}
	return def
}

// Line draws a horizontal separator rule synchronized with terminal width.
func (r *ConsoleReporter) Line(level int, colorToken, lineType, style string) {
	r.Render(widgets.NewRule(level, colorToken, lineType, style))
}

// Title renders an uppercase section header with optional top and bottom rules.
func (r *ConsoleReporter) Title(text string, level int, opts ...TitleOptions) {
	r.Render(widgets.NewTitle(text, level, firstOrDefault(opts, TitleOptions{}).toWidgetOptions()))
}

// Item renders a progression list item with level-aware bullet glyphs.
func (r *ConsoleReporter) Item(msg string, level int, nested bool, customSymbol string) {
	r.Render(widgets.NewListItem(msg, level, widgets.ListMarker{
		Kind:   widgets.MarkerBullet,
		Nested: nested,
		Custom: customSymbol,
	}))
}

// Status renders a semantic status message routed automatically to stdout or stderr.
func (r *ConsoleReporter) Status(levelType, msg string, indentLevel int) {
	r.Render(widgets.NewListItem(msg, indentLevel, widgets.ListMarker{
		Kind:       widgets.MarkerStatus,
		StatusKind: levelType,
	}))
}

// Label renders a contrasting pill label.
func (r *ConsoleReporter) Label(text, bgToken string) { r.Render(widgets.NewPill(text, "", bgToken)) }

// Badge renders an icon-prefixed contrasting badge pill.
func (r *ConsoleReporter) Badge(icon, text, bgToken string) {
	r.Render(widgets.NewPill(text, icon, bgToken))
}

// FluxDiagram renders a two-line horizontal workflow pipeline with WCAG contrast badges.
func (r *ConsoleReporter) FluxDiagram(steps []string, label string) {
	r.Render(widgets.NewFlux(steps, label))
}

// TextBox renders wrapped text inside a padded Surface container.
func (r *ConsoleReporter) TextBox(content string, opts ...widgets.TextBoxOptions) {
	r.Render(widgets.NewTextBox(content, firstOrDefault(opts, widgets.DefaultTextBoxOptions())))
}

// CodeBox renders a fenced code block with optional language badge and line numbers.
func (r *ConsoleReporter) CodeBox(code string, opts ...widgets.CodeBoxOptions) {
	r.Render(widgets.NewCodeBox(code, firstOrDefault(opts, widgets.CodeBoxOptions{})))
}

// Blockquote renders indented text with a continuous left vertical accent bar.
func (r *ConsoleReporter) Blockquote(text string, level int) {
	r.Render(widgets.NewBlockquote(text, level))
}

// Alert renders a GitHub-Flavored Markdown semantic callout box.
func (r *ConsoleReporter) Alert(kind widgets.AlertKind, text string, compact bool) {
	r.Render(widgets.NewAlert(kind, text, compact))
}

// Bar renders a horizontal or vertical bar primitive.
func (r *ConsoleReporter) Bar(opts ...widgets.BarOptions) {
	r.Render(widgets.NewBar(firstOrDefault(opts, widgets.DefaultBarOptions())))
}

// Progress renders a percentage gauge with optional threshold bands.
func (r *ConsoleReporter) Progress(value float64, opts ...widgets.ProgressOptions) {
	r.Render(widgets.NewProgress(value, firstOrDefault(opts, widgets.DefaultProgressOptions())))
}

// Table renders a structured N-column summary table preserving row order.
func (r *ConsoleReporter) Table(data widgets.TableData, styleCfg ...widgets.TableStyleConfig) {
	r.Render(widgets.NewTable(data, firstOrDefault(styleCfg, widgets.DefaultTableStyle())))
}

// JSONDump serializes structured data as indented, syntax-highlighted JSON output.
func (r *ConsoleReporter) JSONDump(payload any) error {
	return widgets.NewJsonDump(payload).TryRender(&reporterAdapter{r})
}
