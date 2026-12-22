/**
 * @file kuatiar_test.go
 * @brief Comprehensive headless unit tests for primitives, widgets, themes, and output modes.
 *
 * SPDX-FileCopyrightText: 2026 Christian Tosta
 * SPDX-License-Identifier: Apache-2.0
 */

package kuatiar_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ekaaty/kuatiar-go"
)

func plainReporter(width int) (*kuatiar.ConsoleReporter, *bytes.Buffer, *bytes.Buffer) {
	var out, err bytes.Buffer
	ui := kuatiar.NewConsoleReporter(
		kuatiar.WithWriters(&out, &err),
		kuatiar.WithRich(false),
		kuatiar.WithWidth(width),
	)
	return ui, &out, &err
}

func richReporter(width int) (*kuatiar.ConsoleReporter, *bytes.Buffer, *bytes.Buffer) {
	var out, err bytes.Buffer
	ui := kuatiar.NewConsoleReporter(
		kuatiar.WithWriters(&out, &err),
		kuatiar.WithRich(true),
		kuatiar.WithWidth(width),
	)
	return ui, &out, &err
}

func jsonReporter(width int) (*kuatiar.ConsoleReporter, *bytes.Buffer, *bytes.Buffer) {
	var out, err bytes.Buffer
	ui := kuatiar.NewConsoleReporter(
		kuatiar.WithWriters(&out, &err),
		kuatiar.WithOutputMode(kuatiar.OutputJSON),
		kuatiar.WithWidth(width),
	)
	return ui, &out, &err
}

func TestThemeDefaultsTintAndSecurity(t *testing.T) {
	def := kuatiar.BuiltinDefaultTheme()
	if def.Name != "Default" {
		t.Fatalf("expected Default theme, got %q", def.Name)
	}
	if got := def.Color("title_0", ""); got != "#3daee9" {
		t.Errorf("expected title_0 '#3daee9', got %q", got)
	}
	if got := def.Color("bg_normal", ""); got != "#232629" {
		t.Errorf("expected bg_normal '#232629', got %q", got)
	}
	if got := def.Color("bg_alt", ""); got != "#31363b" {
		t.Errorf("expected bg_alt '#31363b', got %q", got)
	}
	if got := def.Color("nonexistent", "#123456"); got != "#123456" {
		t.Errorf("expected fallback '#123456', got %q", got)
	}

	if got := def.TintBackground("info", 0.0); got != "#232629" {
		t.Errorf("expected alpha 0.0 '#232629', got %q", got)
	}
	if got := def.TintBackground("info", 1.0); got != "#1d99f3" {
		t.Errorf("expected alpha 1.0 '#1d99f3', got %q", got)
	}
	tinted := def.TintBackground("info", 0.16)
	if !strings.HasPrefix(tinted, "#") || len(tinted) != 7 || tinted == "#232629" {
		t.Errorf("unexpected tinted hex %q", tinted)
	}

	if got := kuatiar.ContrastForeground("#ffffff"); got != "#181a1c" {
		t.Errorf("expected '#181a1c' on white, got %q", got)
	}
	if got := kuatiar.ContrastForeground("#27ae60"); got != "#181a1c" {
		t.Errorf("expected '#181a1c' on green, got %q", got)
	}
	if got := kuatiar.ContrastForeground("#000000"); got != "#ffffff" {
		t.Errorf("expected '#ffffff' on black, got %q", got)
	}
	if norm, ok := kuatiar.NormalizeColorValue("10, 200, 30"); !ok || norm != "#0ac81e" {
		t.Errorf("expected '#0ac81e', got %q (ok=%v)", norm, ok)
	}

	if _, err := kuatiar.LoadTheme("../secret"); err == nil {
		t.Fatal("expected error on path traversal")
	}

	tmpDir := t.TempDir()
	oversized := filepath.Join(tmpDir, "oversized.colors")
	if err := os.WriteFile(oversized, bytes.Repeat([]byte("a"), kuatiar.MaxThemeBytes+1), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := kuatiar.ThemeFromFile(oversized); err == nil {
		t.Fatal("expected error on oversized theme")
	}

	customPath := filepath.Join(tmpDir, "Custom.colors")
	content := "[General]\nName=CustomScheme\n[Colors:View]\nForegroundPositive=10,200,30\nBackgroundNormal=16,18,20\n[Kuatiar:Styles]\nsuccess=italic\n"
	if err := os.WriteFile(customPath, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	loaded, err := kuatiar.ThemeFromFile(customPath)
	if err != nil {
		t.Fatalf("failed to load custom .colors: %v", err)
	}
	if loaded.Name != "CustomScheme" || loaded.Color("success", "") != "#0ac81e" || loaded.Color("bg_normal", "") != "#101214" {
		t.Errorf("unexpected loaded theme values: name=%q success=%q bg=%q", loaded.Name, loaded.Color("success", ""), loaded.Color("bg_normal", ""))
	}
}

func TestANSIWidthStripAndWrapping(t *testing.T) {
	esc := "\x1b"
	bel := "\x07"
	uri := "file:///docs"
	oscST := esc + "]8;;" + uri + esc + "\\Docs" + esc + "]8;;" + esc + "\\"
	oscBEL := esc + "]8;;" + uri + bel + "Docs" + esc + "]8;;" + bel

	if got := kuatiar.StripANSI("\x1b[1;32mactive\x1b[0m"); got != "active" {
		t.Errorf("expected 'active', got %q", got)
	}
	if got := kuatiar.StripANSI(oscST); got != "Docs" {
		t.Errorf("expected 'Docs', got %q", got)
	}
	if got := kuatiar.StripANSI(oscBEL); got != "Docs" {
		t.Errorf("expected 'Docs', got %q", got)
	}

	if got := kuatiar.VisibleWidth("\x1b[1;32mactive\x1b[0m"); got != 6 {
		t.Errorf("expected 6, got %d", got)
	}
	if got := kuatiar.VisibleWidth(oscST); got != 4 {
		t.Errorf("expected 4, got %d", got)
	}
	if got := kuatiar.VisibleWidth(oscBEL); got != 4 {
		t.Errorf("expected 4, got %d", got)
	}
	if got := kuatiar.VisibleWidth("✔ OK"); got != 4 {
		t.Errorf("expected 4, got %d", got)
	}
	if got := kuatiar.VisibleWidth("漢字"); got != 4 {
		t.Errorf("expected 4, got %d", got)
	}

	styled := "\x1b[1;32mabcdefghij\x1b[0m"
	wrapped := kuatiar.WrapVisible(styled, 4)
	if len(wrapped) != 3 {
		t.Fatalf("expected 3 lines, got %d", len(wrapped))
	}
	if kuatiar.VisibleWidth(wrapped[0]) != 4 || kuatiar.VisibleWidth(wrapped[1]) != 4 || kuatiar.VisibleWidth(wrapped[2]) != 2 {
		t.Errorf("unexpected wrapped widths: %v", wrapped)
	}
	if !strings.HasSuffix(wrapped[0], "\x1b[0m") || !strings.HasPrefix(wrapped[1], "\x1b[1;32m") {
		t.Errorf("SGR state not preserved across line wrap: %v", wrapped)
	}
}

func TestPrimitivesCellSpanLineAndSurface(t *testing.T) {
	theme := kuatiar.BuiltinDefaultTheme()

	cell := kuatiar.NewCell('A', kuatiar.NewCellStyle("info", false))
	if cell.Width != 1 {
		t.Errorf("expected cell width 1, got %d", cell.Width)
	}
	cell.Change(kuatiar.NewCellStyle("success", false))
	if cell.Style.FG != "success" {
		t.Errorf("expected FG 'success', got %q", cell.Style.FG)
	}

	span := kuatiar.NewSpan("Ctrl+C", kuatiar.SpanKbd)
	if got := span.Render(theme, false); got != "[Ctrl+C]" {
		t.Errorf("expected '[Ctrl+C]', got %q", got)
	}
	if got := span.VisibleWidth(theme, true); got != 8 {
		t.Errorf("expected visible width 8, got %d", got)
	}
	span.Change(kuatiar.SpanCode)
	if got := span.Render(theme, false); got != "`Ctrl+C`" {
		t.Errorf("expected '`Ctrl+C`', got %q", got)
	}

	linkSpan := kuatiar.NewSpan("Docs", kuatiar.SpanLink, "file:///docs")
	richLink := linkSpan.Render(theme, true)
	if !strings.Contains(richLink, "\x1b]8;;file:///docs\x1b\\") || kuatiar.VisibleWidth(richLink) != 4 {
		t.Errorf("unexpected rich link rendering: %q", richLink)
	}

	line := kuatiar.NewLine(kuatiar.LineSource{
		Text: "OK",
	}, kuatiar.NewLineStyle(1, kuatiar.AlignCenter, 6, kuatiar.CellStyle{}))
	if got := line.Render(theme, false); got != "    OK  " {
		t.Errorf("expected '    OK  ', got %q", got)
	}
	line.Change(kuatiar.NewLineStyle(0, kuatiar.AlignRight, 5, kuatiar.CellStyle{}))
	if got := line.Render(theme, false); got != "   OK" {
		t.Errorf("expected '   OK', got %q", got)
	}

	surface := kuatiar.NewSurface(kuatiar.SurfaceSource{
		WrappedText: "Grid",
		MaxWidth:    20,
	}, kuatiar.SurfaceStyle{
		Width:    12,
		PadLeft:  1,
		PadRight: 1,
		Line:     kuatiar.LineStyle{Indent: 1},
	})
	rendered := surface.Render(theme, false, 20)
	if len(rendered) != 1 || kuatiar.VisibleWidth(rendered[0]) != 14 {
		t.Errorf("unexpected surface rendering: %v", rendered)
	}
	surface.Change(kuatiar.SurfaceStyle{
		Width:    16,
		PadLeft:  2,
		PadRight: 2,
		Line:     kuatiar.LineStyle{Indent: 1},
	})
	if got := kuatiar.VisibleWidth(surface.Render(theme, false, 20)[0]); got != 18 {
		t.Errorf("expected width 18 after Change, got %d", got)
	}
}

func TestTitlesRulesListsAndStatusRouting(t *testing.T) {
	ui, out, errBuf := plainReporter(50)

	ui.Title("Root Section", 0)
	ui.Title("Unruled Heading", 2, kuatiar.TitleOptions{
		NoRuleAfter: true,
		NoUppercase: true,
	})
	ui.Line(1, "", "dashed", "thin")
	ui.Item("Top bullet", 1, false, "")
	ui.Item("Nested bullet", 1, true, "")
	ui.Item("Flagged item", 1, false, "⚑")
	ui.Render(kuatiar.NewList([]string{"First", "Second"}, kuatiar.ListOrdered, 1, ""))

	ui.Status("info", "Info on stdout", 1)
	ui.Status("hint", "Hint on stdout", 1)
	ui.Status("success", "Success on stdout", 1)
	ui.Status("warning", "Warning on stdout", 1)
	ui.Status("error", "Error on stderr", 1)
	ui.Status("critical", "Critical on stderr", 1)

	stdoutStr := out.String()
	stderrStr := errBuf.String()

	for _, expected := range []string{
		"❱❱❱ ROOT SECTION",
		"❱ Unruled Heading",
		"▫ Top bullet",
		"• Nested bullet",
		"⚑ Flagged item",
		"1. First",
		"2. Second",
		"▪ Info on stdout",
		"⟡ Hint on stdout",
		"✔ Success on stdout",
		"✱ Warning on stdout",
	} {
		if !strings.Contains(stdoutStr, expected) {
			t.Errorf("missing %q in stdout:\n%s", expected, stdoutStr)
		}
	}

	if !strings.Contains(stderrStr, "✖ Error on stderr") {
		t.Errorf("missing error on stderr:\n%s", stderrStr)
	}
	if !strings.Contains(stderrStr, "▲ Critical on stderr") {
		t.Errorf("missing critical on stderr:\n%s", stderrStr)
	}
}

func TestSurfacesTextBoxCodeBoxBlockquoteAndAlerts(t *testing.T) {
	richUI, richOut, _ := richReporter(48)

	richUI.TextBox("Wrapped rectangular container content", kuatiar.TextBoxOptions{
		Level:     1,
		Width:     30,
		PadLeft:   2,
		PadRight:  2,
		BGToken:   "info",
		TintAlpha: 0.16,
		HasTint:   true,
	})
	richUI.CodeBox("fn main() {}\nlet x = 1;", kuatiar.CodeBoxOptions{
		Language:    "rust",
		LineNumbers: true,
	})
	richUI.Blockquote("Quoted architectural note.", 1)
	richUI.Alert(kuatiar.AlertWarning, "Check disk space before upgrade.", false)
	richUI.Alert(kuatiar.AlertTip, "Inline tip message.", true)

	out := richOut.String()
	for _, want := range []string{"rust", "1 │ ", "fn main() {}", "Quoted architectural note.", "WARNING", "TIP"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in rich surface output:\n%s", want, out)
		}
	}

	for _, line := range strings.Split(out, "\n") {
		if strings.Contains(line, "Wrapped") || strings.Contains(line, "rectangular") {
			if w := kuatiar.VisibleWidth(line); w != 32 {
				t.Errorf("expected padded width 32, got %d (%q)", w, line)
			}
		}
	}

	plainUI, plainOut, _ := plainReporter(48)
	plainUI.Render(kuatiar.NewTextBox("Plain box", kuatiar.DefaultTextBoxOptions()))
	plainUI.Render(kuatiar.NewAlert(kuatiar.AlertNote, "Plain alert", true))
	plainStr := plainOut.String()
	if !strings.Contains(plainStr, "Plain box") || !strings.Contains(plainStr, "[NOTE] Plain alert") || strings.Contains(plainStr, "\x1b") {
		t.Errorf("unexpected plain surface output:\n%s", plainStr)
	}
}

func TestPillsFluxBarsAndProgressModes(t *testing.T) {
	ui, out, _ := plainReporter(60)
	soft := 70.0
	hard := 90.0

	ui.Label("BETA", "info")
	ui.Badge("✔", "READY", "success")
	ui.FluxDiagram([]string{"Init", "Verify", "Done"}, "Pipeline:")

	ui.Bar(kuatiar.BarOptions{
		Direction: kuatiar.BarHorizontal,
		Style:     kuatiar.BarFractional,
		Length:    10,
		FillRatio: 0.5,
	})
	ui.Bar(kuatiar.BarOptions{
		Direction: kuatiar.BarVertical,
		Style:     kuatiar.BarStrong,
		Length:    3,
		FillRatio: 0.67,
	})

	ui.Progress(85.0, kuatiar.ProgressOptions{
		Max:           100.0,
		Label:         "Disk",
		SoftThreshold: &soft,
		HardThreshold: &hard,
	})
	ui.Render(kuatiar.NewProgress(50.0, kuatiar.ProgressOptions{
		Width:            12,
		PercentPlacement: kuatiar.PercentInside,
		Embedded:         true,
	}))
	ui.Render(kuatiar.NewProgress(25.0, kuatiar.ProgressOptions{
		Width:            8,
		PercentPlacement: kuatiar.PercentHidden,
		Thresholds: []kuatiar.ThresholdBand{
			{Percent: 0.0, Token: "info"},
			{Percent: 50.0, Token: "warning"},
		},
	}))

	s := out.String()
	for _, want := range []string{
		"[ BETA ]",
		"[ ✔ READY ]",
		"[ Init ] ➔ [ Verify ] ➔ [ Done ]",
		"█████     ",
		"Disk [████████████████████▌   ]  85%",
		"50%",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %q in output:\n%s", want, s)
		}
	}
}

func TestTableRichAndPlainANSISanitization(t *testing.T) {
	data := kuatiar.TableData{
		Title:   "Services",
		Headers: []string{"Service", "State"},
		Rows: [][]string{
			{"sshd", "\x1b[1;32mactive\x1b[0m"},
			{"firewalld", "active"},
		},
	}

	richUI, richOut, _ := richReporter(60)
	richUI.Render(kuatiar.NewTable(data, kuatiar.DefaultTableStyle()))
	var richLines []string
	for _, l := range strings.Split(richOut.String(), "\n") {
		if strings.Contains(l, "active") {
			richLines = append(richLines, l)
		}
	}
	if len(richLines) != 2 {
		t.Fatalf("expected 2 active rows, got %d", len(richLines))
	}
	if kuatiar.VisibleWidth(richLines[0]) != kuatiar.VisibleWidth(richLines[1]) {
		t.Errorf("styled and plain rows misaligned: %d vs %d",
			kuatiar.VisibleWidth(richLines[0]), kuatiar.VisibleWidth(richLines[1]))
	}

	plainUI, plainOut, _ := plainReporter(60)
	plainUI.Table(data)
	plainStr := plainOut.String()
	if !strings.Contains(plainStr, "SERVICE") || !strings.Contains(plainStr, "active") || strings.Contains(plainStr, "\x1b") {
		t.Errorf("unexpected plain table output:\n%s", plainStr)
	}
}

func TestJSONModeAndJSONLProtocolEvents(t *testing.T) {
	if kuatiar.ParseOutputMode("RICH") != kuatiar.OutputRich ||
		kuatiar.ParseOutputMode("text") != kuatiar.OutputPlain ||
		kuatiar.ParseOutputMode("jsonl") != kuatiar.OutputJSON ||
		kuatiar.ParseOutputMode("unknown") != kuatiar.OutputAuto {
		t.Fatal("unexpected ParseOutputMode mapping")
	}

	ui, out, errBuf := jsonReporter(80)
	ui.Title("Build", 0)
	ui.Status("error", "Boom", 1)
	ui.Item("Task", 1, false, "")
	ui.Label("TAG", "info")
	ui.Badge("✔", "OK", "success")
	ui.FluxDiagram([]string{"A", "B"}, "Flow")
	ui.TextBox("Box")
	ui.CodeBox("let x = 1;", kuatiar.CodeBoxOptions{Language: "rust"})
	ui.Blockquote("Quote", 1)
	ui.Alert(kuatiar.AlertCaution, "Danger", true)
	ui.Bar(kuatiar.BarOptions{Length: 10, Style: kuatiar.BarStrong, ColorToken: "info"})
	ui.Progress(40.0, kuatiar.ProgressOptions{Max: 100.0, Label: "Load"})
	ui.Render(kuatiar.NewRule(1, "", "", ""))
	ui.Table(kuatiar.TableData{
		Title:   "T",
		Headers: []string{"K"},
		Rows:    [][]string{{"V"}},
	})
	if err := ui.JSONDump(map[string]any{"component": "core", "ok": true}); err != nil {
		t.Fatal(err)
	}

	combined := strings.TrimSpace(out.String() + errBuf.String())
	rawLines := strings.Split(combined, "\n")
	if len(rawLines) != 15 {
		t.Fatalf("expected 15 JSONL events, got %d:\n%s", len(rawLines), combined)
	}

	for _, raw := range rawLines {
		var ev map[string]any
		if err := json.Unmarshal([]byte(raw), &ev); err != nil {
			t.Fatalf("invalid JSONL line %q: %v", raw, err)
		}
		if int(ev["version"].(float64)) != int(kuatiar.ProtocolSchemaVersion) {
			t.Errorf("unexpected version in %v", ev)
		}
		if _, ok := ev["event"].(string); !ok {
			t.Errorf("missing event name in %v", ev)
		}
	}
}
