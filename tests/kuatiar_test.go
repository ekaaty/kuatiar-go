/**
 * @file kuatiar_test.go
 * @brief Autonomous headless unit tests for ConsoleReporter, INI themes, WCAG contrast, and kuatiar.v1.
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

func TestBuiltinDefaultTheme(t *testing.T) {
	theme := kuatiar.BuiltinDefaultTheme()
	if theme.Name != "Default" {
		t.Errorf("expected built-in theme name 'Default', got %q", theme.Name)
	}
	if got := theme.Color("title_0", ""); got != "#3daee9" {
		t.Errorf("expected Breeze title_0 '#3daee9', got %q", got)
	}
	if got := theme.Get("success", ""); got != "bold #27ae60" {
		t.Errorf("expected success style 'bold #27ae60', got %q", got)
	}
}

func TestParseKDEColorsAndStyles(t *testing.T) {
	rawINI := []byte(`
	[General]
	Name=VinylDark

	[Colors:View]
	ForegroundNormal=239,240,241
	DecorationFocus=#00bcd4
	ForegroundPositive=39,174,96

	[Kuatiar:Styles]
	info=italic
	`)
	theme, err := kuatiar.ThemeFromBytes(rawINI, "VinylDark")
	if err != nil {
		t.Fatalf("failed to parse KDE .colors INI: %v", err)
	}
	if theme.Name != "VinylDark" {
		t.Errorf("expected theme name 'VinylDark', got %q", theme.Name)
	}
	if got := theme.Color("default", ""); got != "#eff0f1" {
		t.Errorf("expected RGB triplet converted to '#eff0f1', got %q", got)
	}
	if got := theme.Color("title_0", ""); got != "#00bcd4" {
		t.Errorf("expected title_0 '#00bcd4', got %q", got)
	}
	if got := theme.Get("info", ""); got != "italic #1d99f3" {
		t.Errorf("expected custom style 'italic #1d99f3', got %q", got)
	}
}

func TestThemercCachePriorityAndKuatiarThemeEnv(t *testing.T) {
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)
	cfgDir := filepath.Join(tmpHome, ".config")
	t.Setenv("XDG_CONFIG_HOME", cfgDir)

	kuatiarDir := filepath.Join(cfgDir, "kuatiar")
	themesDir := filepath.Join(kuatiarDir, "themes")
	if err := os.MkdirAll(themesDir, 0o750); err != nil {
		t.Fatalf("failed to create themes dir: %v", err)
	}

	themercContent := []byte("[General]\nName=CachedTheme\n[Colors]\ntitle_0=#112233\n[Styles]\ntitle_0=bold\n")
	if err := os.WriteFile(filepath.Join(kuatiarDir, "themerc"), themercContent, 0o600); err != nil {
		t.Fatalf("failed to write themerc: %v", err)
	}

	cached := kuatiar.DefaultTheme()
	if cached.Name != "CachedTheme" || cached.Color("title_0", "") != "#112233" {
		t.Errorf("expected DefaultTheme to prioritize themerc, got %q (%q)", cached.Name, cached.Color("title_0", ""))
	}

	customScheme := []byte("[General]\nName=EnvScheme\n[Colors:View]\nDecorationFocus=#ff00aa\n")
	schemePath := filepath.Join(themesDir, "EnvScheme.colors")
	if err := os.WriteFile(schemePath, customScheme, 0o600); err != nil {
		t.Fatalf("failed to write EnvScheme.colors: %v", err)
	}

	t.Setenv("KUATIAR_THEME", "EnvScheme")
	overridden := kuatiar.DefaultTheme()
	if overridden.Name != "EnvScheme" || overridden.Color("title_0", "") != "#ff00aa" {
		t.Errorf("expected KUATIAR_THEME to override themerc, got %q (%q)", overridden.Name, overridden.Color("title_0", ""))
	}
}

func TestThemePathTraversalBlocked(t *testing.T) {
	if _, err := kuatiar.LoadTheme("..secret"); err == nil {
		t.Fatal("expected error for '..' path traversal attempt, got nil")
	}
	if _, err := kuatiar.ResolveSchemeFile("subdir/theme"); err == nil {
		t.Fatal("expected error for slash in scheme name, got nil")
	}
}

func TestThemeMaxBytesLimit(t *testing.T) {
	oversized := bytes.Repeat([]byte("a"), kuatiar.MaxThemeBytes+1)
	if _, err := kuatiar.ThemeFromBytes(oversized, "oversized"); err == nil {
		t.Fatal("expected error for oversized INI payload, got nil")
	}
}

func TestWCAGContrastForeground(t *testing.T) {
	if got := kuatiar.ContrastForeground("#ffffff"); got != "#000000" {
		t.Errorf("expected black text on white background, got %q", got)
	}
	if got := kuatiar.ContrastForeground("#3daee9"); got != "#000000" {
		t.Errorf("expected black text on Breeze cyan (#3daee9), got %q", got)
	}
	if got := kuatiar.ContrastForeground("#1a1a1a"); got != "#ffffff" {
		t.Errorf("expected white text on dark background, got %q", got)
	}
}

func TestStatusRoutingHintAndStreams(t *testing.T) {
	var outBuf, errBuf bytes.Buffer
	ui := kuatiar.NewConsoleReporter(
		kuatiar.WithWriters(&outBuf, &errBuf),
		kuatiar.WithRich(false),
		kuatiar.WithWidth(60),
	)

	ui.Status("info", "informational message", 1)
	ui.Status("hint", "helpful tip", 1)
	ui.Status("error", "failure message", 1)

	if !strings.Contains(outBuf.String(), "▪ informational message") {
		t.Errorf("expected info message on stdout, got: %q", outBuf.String())
	}
	if !strings.Contains(outBuf.String(), "⟡ helpful tip") {
		t.Errorf("expected hint message with ⟡ on stdout, got: %q", outBuf.String())
	}
	if !strings.Contains(errBuf.String(), "✖ failure message") {
		t.Errorf("expected error message on stderr, got: %q", errBuf.String())
	}
}

func TestJSONLProtocolAndNoColor(t *testing.T) {
	var outBuf, errBuf bytes.Buffer
	ui := kuatiar.NewConsoleReporter(
		kuatiar.WithWriters(&outBuf, &errBuf),
		kuatiar.WithOutputMode(kuatiar.OutputJSON),
	)

	ui.Status("hint", "structured hint", 1)
	var env kuatiar.ProtocolEnvelope
	if err := json.Unmarshal(outBuf.Bytes(), &env); err != nil {
		t.Fatalf("failed to decode JSONL envelope: %v", err)
	}
	if env.Protocol != "kuatiar.v1" || env.Event != "status" || env.Status != "hint" || env.Symbol != "⟡" {
		t.Errorf("unexpected JSONL envelope: %+v", env)
	}

	t.Setenv("NO_COLOR", "1")
	plainUI := kuatiar.NewConsoleReporter(
		kuatiar.WithWriters(&outBuf, &errBuf),
		kuatiar.WithOutputMode(kuatiar.OutputRich),
	)
	if plainUI.Mode() != kuatiar.OutputPlain {
		t.Errorf("expected NO_COLOR=1 to downgrade OutputRich to OutputPlain, got %q", plainUI.Mode())
	}
}

func TestHeadlessRenderingHierarchyNColumnTableAndFluxDiagram(t *testing.T) {
	var outBuf, errBuf bytes.Buffer
	ui := kuatiar.NewConsoleReporter(
		kuatiar.WithWriters(&outBuf, &errBuf),
		kuatiar.WithRich(false),
		kuatiar.WithWidth(72),
	)

	ui.Title("System Check", 0)
	ui.Item("Step one", 1, false, "")
	ui.Item("Sub-step", 1, true, "")
	ui.FluxDiagram([]string{"Init", "Verify", "Done"}, "Pipeline:")
	ui.Table(kuatiar.TableData{
		Title:   "Summary",
		Headers: []string{"Component", "State", "Notes"},
		Rows: [][]string{
			{"Kernel", "OK", "6.12 LTS"},
			{"Network", "READY", "Link Up"},
		},
	})

	output := outBuf.String()
	for _, expected := range []string{
		"❱❱❱ SYSTEM CHECK",
		"▫ Step one",
		"• Sub-step",
		"▪ Pipeline:\n\n    [ Init ] ➔ [ Verify ] ➔ [ Done ]",
		"Kernel",
		"6.12 LTS",
		"Network",
	} {
		if !strings.Contains(output, expected) {
			t.Errorf("expected output to contain %q, got:\n%s", expected, output)
		}
	}
}

func TestVisibleWidthIgnoresCSIAndOSC8(t *testing.T) {
	esc := "\x1b"
	bel := "\x07"
	uri := "file:///docs"
	oscST := esc + "]8;;" + uri + esc + "\\Docs" + esc + "]8;;" + esc + "\\"
	oscBEL := esc + "]8;;" + uri + bel + "Docs" + esc + "]8;;" + bel

	if got := kuatiar.VisibleWidth("\x1b[1;32mactive\x1b[0m"); got != 6 {
		t.Errorf("expected visible width 6 for ANSI text, got %d", got)
	}
	if got := kuatiar.VisibleWidth(oscST); got != 4 {
		t.Errorf("expected visible width 4 for OSC 8 ST link, got %d", got)
	}
	if got := kuatiar.VisibleWidth(oscBEL); got != 4 {
		t.Errorf("expected visible width 4 for OSC 8 BEL link, got %d", got)
	}
	if got := kuatiar.VisibleWidth("✔ OK"); got != 4 {
		t.Errorf("expected visible width 4 for '✔ OK', got %d", got)
	}
	if got := kuatiar.VisibleWidth("漢字"); got != 4 {
		t.Errorf("expected visible width 4 for CJK '漢字', got %d", got)
	}

	linkRendered := kuatiar.LinkSpan("Docs", uri).Render(kuatiar.BuiltinDefaultTheme(), true)
	if got := kuatiar.VisibleWidth(linkRendered); got != 4 {
		t.Errorf("expected visible width 4 for LinkSpan, got %d", got)
	}
}

func TestWrapVisiblePreservesANSI(t *testing.T) {
	styled := "\x1b[1;32mabcdefghij\x1b[0m"
	wrapped := kuatiar.WrapVisible(styled, 4)
	if len(wrapped) != 3 {
		t.Fatalf("expected 3 wrapped lines, got %d", len(wrapped))
	}
	for i, wantW := range []int{4, 4, 2} {
		if gotW := kuatiar.VisibleWidth(wrapped[i]); gotW != wantW {
			t.Errorf("line %d: expected visible width %d, got %d (%q)", i, wantW, gotW, wrapped[i])
		}
	}
	if !strings.HasSuffix(wrapped[0], "\x1b[0m") {
		t.Errorf("expected first wrapped line to close SGR, got %q", wrapped[0])
	}
	if !strings.HasPrefix(wrapped[1], "\x1b[1;32m") {
		t.Errorf("expected second wrapped line to reopen SGR, got %q", wrapped[1])
	}
}

func TestRichTextAndStyledTableAlignment(t *testing.T) {
	theme := kuatiar.BuiltinDefaultTheme()
	rt := kuatiar.NewRichText().
		Push(kuatiar.BoldSpan("State: ")).
		Push(kuatiar.LinkSpan("Docs", "file:///docs"))

	if got := rt.VisibleWidth(theme, true); got != 11 {
		t.Errorf("expected RichText visible width 11, got %d", got)
	}
	if got := rt.Render(theme, false); got != "State: Docs (file:///docs)" {
		t.Errorf("unexpected plain RichText rendering: %q", got)
	}

	var outBuf, errBuf bytes.Buffer
	ui := kuatiar.NewConsoleReporter(
		kuatiar.WithWriters(&outBuf, &errBuf),
		kuatiar.WithRich(true),
		kuatiar.WithWidth(60),
	)

	ui.Table(kuatiar.TableData{
		Headers: []string{"Service", "State"},
		Rows: [][]string{
			{"sshd", "\x1b[1;32mactive\x1b[0m"},
			{"firewalld", "active"},
		},
	})

	var activeLines []string
	for _, line := range strings.Split(outBuf.String(), "\n") {
		if strings.Contains(line, "active") {
			activeLines = append(activeLines, line)
		}
	}
	if len(activeLines) != 2 {
		t.Fatalf("expected 2 active rows, got %d", len(activeLines))
	}
	if kuatiar.VisibleWidth(activeLines[0]) != kuatiar.VisibleWidth(activeLines[1]) {
		t.Errorf("styled and plain rows misaligned: %d vs %d",
			kuatiar.VisibleWidth(activeLines[0]), kuatiar.VisibleWidth(activeLines[1]))
	}
}
