/**
 * @file style.go
 * @brief Terminal color expression parser, color normalization, and ANSI-aware width delegates.
 *
 * SPDX-FileCopyrightText: 2026 Christian Tosta
 * SPDX-License-Identifier: Apache-2.0
 */

package core

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/ekaaty/kuatiar-go/internal/primitives"
)

// ParseStyleExpr converts a style expression (e.g. "bold #3daee9 on black") into a Lip Gloss Style.
func ParseStyleExpr(expr string) lipgloss.Style {
	style := lipgloss.NewStyle()
	tokens := strings.Fields(strings.ToLower(strings.TrimSpace(expr)))

	expectBg := false
	for _, tok := range tokens {
		if tok == "on" {
			expectBg = true
			continue
		}
		if expectBg {
			if col, ok := primitives.ParseColorToken(tok); ok {
				style = style.Background(col)
			}
			expectBg = false
			continue
		}

		switch tok {
		case "bold":
			style = style.Bold(true)
		case "dim":
			style = style.Faint(true)
		case "italic":
			style = style.Italic(true)
		case "underline":
			style = style.Underline(true)
		case "strikethrough", "strike":
			style = style.Strikethrough(true)
		case "default", "none":
			// Inherit terminal default foreground.
		default:
			if col, ok := primitives.ParseColorToken(tok); ok {
				style = style.Foreground(col)
			}
		}
	}
	return style
}

// StripANSI removes CSI (\x1b[...) and OSC (\x1b]...\x07 / \x1b]...\x1b\\) escape sequences from text.
func StripANSI(text string) string {
	return primitives.StripANSI(text)
}

// VisibleWidth computes the visible terminal cell width of text, ignoring CSI and OSC escapes.
func VisibleWidth(text string) int {
	return primitives.VisibleWidth(text)
}

// WrapVisible wraps text to maxWidth visible terminal columns preserving active SGR styles.
func WrapVisible(text string, maxWidth int) []string {
	return primitives.WrapVisible(text, maxWidth)
}

// NormalizeColorValue converts KDE RGB triplets ("R,G,B") or hex strings into "#rrggbb".
func NormalizeColorValue(raw string) (string, bool) {
	cleaned := strings.TrimSpace(raw)
	if cleaned == "" {
		return "", false
	}

	if strings.HasPrefix(cleaned, "#") {
		hex := strings.ToLower(cleaned)
		if len(hex) == 4 {
			if _, err := strconv.ParseUint(hex[1:], 16, 16); err == nil {
				return fmt.Sprintf("#%c%c%c%c%c%c", hex[1], hex[1], hex[2], hex[2], hex[3], hex[3]), true
			}
		}
		if len(hex) == 7 {
			if _, err := strconv.ParseUint(hex[1:], 16, 32); err == nil {
				return hex, true
			}
		}
		return "", false
	}

	parts := strings.Split(cleaned, ",")
	if len(parts) < 3 {
		return "", false
	}
	r, errR := strconv.Atoi(strings.TrimSpace(parts[0]))
	g, errG := strconv.Atoi(strings.TrimSpace(parts[1]))
	b, errB := strconv.Atoi(strings.TrimSpace(parts[2]))
	if errR != nil || errG != nil || errB != nil {
		return "", false
	}
	if r < 0 || r > 255 || g < 0 || g > 255 || b < 0 || b > 255 {
		return "", false
	}
	return fmt.Sprintf("#%02x%02x%02x", r, g, b), true
}

func parseHexRGB(hexStr string) (uint8, uint8, uint8, bool) {
	norm, ok := NormalizeColorValue(hexStr)
	if !ok {
		return 0, 0, 0, false
	}
	r, _ := strconv.ParseUint(norm[1:3], 16, 8)
	g, _ := strconv.ParseUint(norm[3:5], 16, 8)
	b, _ := strconv.ParseUint(norm[5:7], 16, 8)
	return uint8(r), uint8(g), uint8(b), true
}

// ContrastForeground selects "#181a1c" or "#ffffff" based on WCAG 2.1 sRGB relative luminance.
func ContrastForeground(bgHex string) string {
	return primitives.ContrastForeground(bgHex)
}
