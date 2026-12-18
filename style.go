/**
 * @file style.go
 * @brief Terminal color expression parser and WCAG luminance contrast helpers.
 *
 * SPDX-FileCopyrightText: 2026 Christian Tosta
 * SPDX-License-Identifier: Apache-2.0
 */

package kuatiar

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var ansiColorMap = map[string]string{
	"black":          "0",
	"red":            "1",
	"green":          "2",
	"yellow":         "3",
	"blue":           "4",
	"magenta":        "5",
	"cyan":           "6",
	"white":          "7",
	"bright_black":   "8",
	"bright_red":     "9",
	"bright_green":   "10",
	"bright_yellow":  "11",
	"bright_blue":    "12",
	"bright_magenta": "13",
	"bright_cyan":    "14",
	"bright_white":   "15",
}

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
			if col, ok := parseColorToken(tok); ok {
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
		case "default", "none":
			// Inherit terminal default foreground.
		default:
			if col, ok := parseColorToken(tok); ok {
				style = style.Foreground(col)
			}
		}
	}
	return style
}

func parseColorToken(tok string) (lipgloss.Color, bool) {
	if strings.HasPrefix(tok, "#") && (len(tok) == 4 || len(tok) == 7) {
		return lipgloss.Color(tok), true
	}
	if code, ok := ansiColorMap[tok]; ok {
		return lipgloss.Color(code), true
	}
	return "", false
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
			return fmt.Sprintf("#%c%c%c%c%c%c", hex[1], hex[1], hex[2], hex[2], hex[3], hex[3]), true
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

// ContrastForeground selects "#000000" or "#ffffff" based on WCAG perceived brightness.
func ContrastForeground(bgHex string) string {
	norm, ok := NormalizeColorValue(bgHex)
	if !ok {
		return "#000000"
	}
	r, _ := strconv.ParseInt(norm[1:3], 16, 64)
	g, _ := strconv.ParseInt(norm[3:5], 16, 64)
	b, _ := strconv.ParseInt(norm[5:7], 16, 64)

	luminance := (299*r + 587*g + 114*b) / 1000
	if luminance >= 128 {
		return "#000000"
	}
	return "#ffffff"
}
