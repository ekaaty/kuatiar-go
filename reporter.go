/**
 * @file reporter.go
 * @brief Core CLI rendering engine with Lip Gloss styling, plain-text fallback, and JSONL mode.
 *
 * SPDX-FileCopyrightText: 2026 Christian Tosta
 * SPDX-License-Identifier: Apache-2.0
 */

package kuatiar

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
	"golang.org/x/term"
)

type lineKey struct {
	lineType string
	style    string
}

var lineGlyphs = map[lineKey]string{
	{"under", "strong"}:  LineCharUnderStrong,
	{"under", "thin"}:    LineCharUnderThin,
	{"dashed", "strong"}: LineCharDashedStrong,
	{"dashed", "thin"}:   LineCharDashedThin,
	{"dotted", "strong"}: LineCharDottedStrong,
	{"dotted", "thin"}:   LineCharDottedThin,
	{"solid", "strong"}:  LineCharSolidStrong,
	{"solid", "thin"}:    LineCharSolidThin,
}

type statusSpec struct {
	symbol  string
	token   string
	isError bool
}

var statusMap = map[string]statusSpec{
	"completed": {StatusSuccess, "success", false},
	"done":      {StatusSuccess, "success", false},
	"success":   {StatusSuccess, "success", false},
	"succ":      {StatusSuccess, "success", false},
	"warning":   {StatusWarning, "warning", false},
	"warn":      {StatusWarning, "warning", false},
	"error":     {StatusError, "error", true},
	"critical":  {StatusCritical, "critical", true},
	"crit":      {StatusCritical, "critical", true},
	"debug":     {StatusDebug, "debug", false},
	"dbg":       {StatusDebug, "debug", false},
	"notice":    {StatusGeneric, "cyan", false},
	"noti":      {StatusGeneric, "cyan", false},
	"hint":      {StatusHint, "info", false},
	"info":      {StatusGeneric, "info", false},
	"none":      {MiscNone, "info", false},
}

// ConsoleReporter is the semantic CLI rendering engine with dynamic indentation.
type ConsoleReporter struct {
	Theme          *Theme
	stdout         io.Writer
	stderr         io.Writer
	configuredMode OutputMode
	mode           OutputMode
	useRich        bool
	fixedWidth     int
	renderer       *lipgloss.Renderer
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

	if !r.useRich {
		r.renderer = lipgloss.NewRenderer(r.stdout, termenv.WithProfile(termenv.Ascii))
	} else {
		r.renderer = lipgloss.NewRenderer(r.stdout, termenv.WithProfile(termenv.TrueColor))
	}
	return r
}

// Mode returns the resolved OutputMode active on this reporter.
func (r *ConsoleReporter) Mode() OutputMode {
	return r.mode
}

// Tab generates dynamic indentation spacing based on nesting level.
func Tab(level int) string {
	if level <= 0 {
		return ""
	}
	return strings.Repeat("  ", level)
}

// FormatMessage formats text with indentation and optional semantic theme styling.
func (r *ConsoleReporter) FormatMessage(msg string, level int, colorToken string) string {
	indent := Tab(level)
	cleaned := strings.TrimSpace(colorToken)
	if !r.useRich || cleaned == "" || strings.EqualFold(cleaned, "none") {
		return indent + msg
	}
	style := r.Theme.ResolveStyle(cleaned).Renderer(r.renderer)
	lines := strings.Split(msg, "\n")
	for i, line := range lines {
		if line != "" {
			lines[i] = style.Render(line)
		}
	}
	return indent + strings.Join(lines, "\n")
}

// WriteStdout writes a line to the configured standard output stream.
func (r *ConsoleReporter) WriteStdout(text string) {
	_, _ = fmt.Fprintln(r.stdout, text)
}

// WriteStderr writes a line to the configured standard error stream.
func (r *ConsoleReporter) WriteStderr(text string) {
	_, _ = fmt.Fprintln(r.stderr, text)
}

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
	avail := columns - (level*2 + 4)
	if avail < 10 {
		return 10
	}
	return avail
}

// Line draws a horizontal separator rule synchronized with terminal width.
func (r *ConsoleReporter) Line(level int, colorToken, lineType, style string) {
	if level < 0 {
		return
	}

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

	if r.mode == OutputJSON {
		r.emitJSON(ProtocolEnvelope{
			Event:  "line",
			Level:  level,
			Status: resolvedType,
			Stream: "stdout",
		})
		return
	}

	resolvedColor := colorToken
	if resolvedColor == "" {
		resolvedColor = r.Theme.Get(fmt.Sprintf("title_%d", level), "default")
	}

	glyph, ok := lineGlyphs[lineKey{resolvedType, resolvedStyle}]
	if !ok {
		glyph = LineCharSolidThin
	}

	renderedLine := " " + strings.Repeat(glyph, r.TerminalWidth(level))
	r.WriteStdout(r.FormatMessage(renderedLine, level, resolvedColor))
}

// Title renders an uppercase section header with optional top and bottom rules.
func (r *ConsoleReporter) Title(text string, level int, opts ...TitleOptions) {
	var opt TitleOptions
	if len(opts) > 0 {
		opt = opts[0]
	}

	if r.mode == OutputJSON {
		r.emitJSON(ProtocolEnvelope{
			Event:  "title",
			Level:  level,
			Text:   text,
			Stream: "stdout",
		})
		return
	}

	indicator := TitleIndicatorForLevel(level)
	if opt.UpLine != "" {
		r.Line(level, opt.ColorToken, "", opt.UpLine)
	}

	displayLevel := level
	if level < 0 {
		displayLevel = 1
	}

	resolvedColor := opt.ColorToken
	if resolvedColor == "" {
		clamped := level
		if clamped < 0 {
			clamped = 0
		} else if clamped > 5 {
			clamped = 5
		}
		resolvedColor = fmt.Sprintf("title_%d", clamped)
	}

	header := r.FormatMessage(fmt.Sprintf("%s %s", indicator, strings.ToUpper(text)), displayLevel, resolvedColor)
	r.WriteStdout("\n " + header)

	if opt.NoSubLine {
		return
	}
	r.Line(level, opt.ColorToken, "", opt.SubLine)
}

// Item renders a progression list item with level-aware bullet glyphs.
func (r *ConsoleReporter) Item(msg string, level int, nested bool, customSymbol string) {
	targetLevel := level
	if nested {
		targetLevel++
	}
	bullet := customSymbol
	if bullet == "" {
		bullet = BulletForLevel(targetLevel)
	}

	if r.mode == OutputJSON {
		r.emitJSON(ProtocolEnvelope{
			Event:  "item",
			Level:  targetLevel,
			Text:   msg,
			Symbol: bullet,
			Stream: "stdout",
		})
		return
	}

	if !r.useRich {
		r.WriteStdout(Tab(targetLevel) + bullet + " " + msg)
		return
	}

	baseStyle := r.Theme.ResolveStyle("gray").Renderer(r.renderer)
	bulletRendered := baseStyle.Bold(true).Render(bullet)
	msgRendered := baseStyle.Render(" " + msg)
	r.WriteStdout(Tab(targetLevel) + bulletRendered + msgRendered)
}

// Status renders a semantic status message routed automatically to stdout or stderr.
func (r *ConsoleReporter) Status(levelType, msg string, indentLevel int) {
	normalized := strings.ToLower(strings.TrimSpace(levelType))
	spec, ok := statusMap[normalized]
	if !ok {
		spec = statusSpec{StatusGeneric, "gray", false}
	}

	if r.mode == OutputJSON {
		stream := "stdout"
		if spec.isError {
			stream = "stderr"
		}
		r.emitJSON(ProtocolEnvelope{
			Event:  "status",
			Level:  indentLevel,
			Status: normalized,
			Text:   msg,
			Symbol: spec.symbol,
			Stream: stream,
		})
		return
	}

	var formatted string
	if !r.useRich {
		if spec.symbol == MiscNone {
			formatted = Tab(indentLevel) + " " + msg
		} else {
			formatted = Tab(indentLevel) + spec.symbol + " " + msg
		}
	} else {
		baseStyle := r.Theme.ResolveStyle(spec.token).Renderer(r.renderer)
		if spec.symbol == MiscNone {
			formatted = Tab(indentLevel) + " " + msg
		} else {
			symRendered := baseStyle.Bold(true).Render(spec.symbol)
			msgRendered := baseStyle.Render(" " + msg)
			formatted = Tab(indentLevel) + symRendered + msgRendered
		}
	}

	if spec.isError {
		r.WriteStderr(formatted)
		return
	}
	r.WriteStdout(formatted)
}
