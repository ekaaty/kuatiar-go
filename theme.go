/**
 * @file theme.go
 * @brief INI theme parser for .colors/.colorscheme files, themerc cache, and Lip Gloss styles.
 *
 * SPDX-FileCopyrightText: 2026 Christian Tosta
 * SPDX-License-Identifier: Apache-2.0
 */

package kuatiar

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// MaxThemeBytes enforces an upper bound on theme file size (CWE-400).
const MaxThemeBytes int = 65536

// Theme represents a semantic color and typographic modifier palette.
type Theme struct {
	Name   string
	colors map[string]string
	styles map[string]string
}

// Get returns the combined style expression (modifier + color) or raw color for a semantic key.
func (t *Theme) Get(token, fallback string) string {
	if t == nil {
		return fallback
	}
	if colorVal, ok := t.colors[token]; ok {
		mod := t.styles[token]
		if mod != "" && mod != "none" {
			return mod + " " + colorVal
		}
		return colorVal
	}
	if styleVal, ok := t.styles[token]; ok {
		return styleVal
	}
	if colorVal, ok := t.colors[fallback]; ok {
		mod := t.styles[fallback]
		if mod != "" && mod != "none" {
			return mod + " " + colorVal
		}
		return colorVal
	}
	return fallback
}

// Color returns the raw hex color for a semantic token, falling back to fallback if absent.
func (t *Theme) Color(token, fallback string) string {
	if t == nil {
		return fallback
	}
	if val, ok := t.colors[token]; ok && val != "" {
		return val
	}
	return fallback
}

// ToMapping returns a shallow copy of all semantic token-to-style expressions.
func (t *Theme) ToMapping() map[string]string {
	out := make(map[string]string, len(t.colors))
	for k := range t.colors {
		out[k] = t.Get(k, "")
	}
	return out
}

// ResolveStyle compiles a semantic token or style expression into a Lip Gloss Style.
func (t *Theme) ResolveStyle(tokenOrExpr string) lipgloss.Style {
	expr := t.Get(tokenOrExpr, tokenOrExpr)
	return ParseStyleExpr(expr)
}

// BuiltinDefaultTheme constructs the in-memory Breeze fallback theme without disk I/O.
func BuiltinDefaultTheme() *Theme {
	return &Theme{
		Name:   "Default",
		colors: DefaultPalette(),
		styles: DefaultStyleModifiers(),
	}
}

// ThemeFromBytes parses a KDE .colors, Konsole .colorscheme, or compiled themerc INI payload.
func ThemeFromBytes(raw []byte, sourceName string) (*Theme, error) {
	if len(raw) > MaxThemeBytes {
		return nil, fmt.Errorf("theme %q exceeds maximum size of %d bytes", sourceName, MaxThemeBytes)
	}

	sections, err := parseINISections(raw, sourceName)
	if err != nil {
		return nil, err
	}

	themeName := sourceName
	if gen, ok := sections["General"]; ok {
		if n := strings.TrimSpace(gen["Name"]); n != "" {
			themeName = n
		}
	}

	colors := DefaultPalette()
	styles := DefaultStyleModifiers()

	// Format 1: Compiled cache (~/.config/kuatiar/themerc) with flat [Colors] and [Styles].
	if flatColors, hasFlat := sections["Colors"]; hasFlat {
		for k, v := range flatColors {
			key := strings.ToLower(strings.TrimSpace(k))
			if norm, ok := NormalizeColorValue(v); ok {
				colors[key] = norm
			}
		}
		if flatStyles, hasStyles := sections["Styles"]; hasStyles {
			for k, v := range flatStyles {
				styles[strings.ToLower(strings.TrimSpace(k))] = strings.ToLower(strings.TrimSpace(v))
			}
		}
		return &Theme{Name: themeName, colors: colors, styles: styles}, nil
	}

	// Format 2: KDE .colors ([Colors:*]) or Konsole .colorscheme ([Foreground], [ColorN]).
	for _, rule := range kdeColorRules {
		for _, iniKey := range rule.iniKeys {
			secName, propName, hasDot := strings.Cut(iniKey, ".")
			if !hasDot {
				continue
			}
			sec, ok := sections[secName]
			if !ok {
				continue
			}
			rawVal, exists := sec[propName]
			if !exists {
				continue
			}
			if norm, valid := NormalizeColorValue(rawVal); valid {
				for _, tok := range rule.tokens {
					colors[tok] = norm
				}
				break
			}
		}
	}

	if customStyles, ok := sections["Kuatiar:Styles"]; ok {
		for k, v := range customStyles {
			styles[strings.ToLower(strings.TrimSpace(k))] = strings.ToLower(strings.TrimSpace(v))
		}
	}

	return &Theme{
		Name:   themeName,
		colors: colors,
		styles: styles,
	}, nil
}

// ThemeFromFile loads and parses an INI theme file from disk with bounded size reading.
func ThemeFromFile(path string) (*Theme, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("unable to stat theme file %q: %w", path, err)
	}
	if info.Size() > int64(MaxThemeBytes) {
		return nil, fmt.Errorf("theme file %q exceeds maximum size of %d bytes", path, MaxThemeBytes)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("unable to read theme file %q: %w", path, err)
	}

	stem := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	return ThemeFromBytes(raw, stem)
}

// LoadTheme resolves a named theme or direct file path as an in-memory override.
func LoadTheme(name string) (*Theme, error) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return DefaultTheme(), nil
	}

	if isDirectThemePath(trimmed) {
		return ThemeFromFile(trimmed)
	}

	if err := ValidateSchemeName(trimmed); err != nil {
		return nil, err
	}

	if path, err := ResolveSchemeFile(trimmed); err == nil {
		return ThemeFromFile(path)
	}

	if strings.EqualFold(trimmed, "default") {
		return BuiltinDefaultTheme(), nil
	}

	return nil, fmt.Errorf("theme %q not found", name)
}

// DefaultTheme resolves the active theme using the priority chain:
// 1. KUATIAR_THEME environment variable (scheme name or direct file path)
// 2. Compiled cache (~/.config/kuatiar/themerc)
// 3. Discovered "Default" scheme or built-in Breeze fallback
func DefaultTheme() *Theme {
	if envTheme := strings.TrimSpace(os.Getenv("KUATIAR_THEME")); envTheme != "" {
		if t, err := LoadTheme(envTheme); err == nil {
			return t
		}
	}

	if cachePath := ThemeCachePath(); cachePath != "" {
		if _, err := os.Stat(cachePath); err == nil {
			if t, loadErr := ThemeFromFile(cachePath); loadErr == nil {
				return t
			}
		}
	}

	if path, err := ResolveSchemeFile("Default"); err == nil {
		if t, loadErr := ThemeFromFile(path); loadErr == nil {
			return t
		}
	}

	return BuiltinDefaultTheme()
}

func isDirectThemePath(candidate string) bool {
	if filepath.IsAbs(candidate) || strings.HasPrefix(candidate, "./") || strings.HasPrefix(candidate, "../") {
		return true
	}
	lower := strings.ToLower(candidate)
	if strings.HasSuffix(lower, ".colors") || strings.HasSuffix(lower, ".colorscheme") || filepath.Base(candidate) == "themerc" {
		if _, err := os.Stat(candidate); err == nil {
			return true
		}
	}
	return false
}

func parseINISections(raw []byte, sourceName string) (map[string]map[string]string, error) {
	sections := make(map[string]map[string]string)
	currentSection := ""
	sections[currentSection] = make(map[string]string)

	scanner := bufio.NewScanner(bytes.NewReader(raw))
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}

		if strings.HasPrefix(line, "[") {
			if !strings.HasSuffix(line, "]") {
				return nil, fmt.Errorf("malformed section header at line %d in %q", lineNum, sourceName)
			}
			currentSection = strings.TrimSpace(line[1 : len(line)-1])
			if _, exists := sections[currentSection]; !exists {
				sections[currentSection] = make(map[string]string)
			}
			continue
		}

		eqIdx := strings.IndexByte(line, '=')
		if eqIdx <= 0 {
			return nil, fmt.Errorf("malformed key-value entry at line %d in %q", lineNum, sourceName)
		}
		key := strings.TrimSpace(line[:eqIdx])
		val := strings.TrimSpace(line[eqIdx+1:])
		sections[currentSection][key] = val
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error scanning INI theme %q: %w", sourceName, err)
	}
	return sections, nil
}
