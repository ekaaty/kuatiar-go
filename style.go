/**
 * @file style.go
 * @brief Terminal color expression parser, WCAG luminance contrast, and ANSI-aware width helpers.
 *
 * SPDX-FileCopyrightText: 2026 Christian Tosta
 * SPDX-License-Identifier: Apache-2.0
 */

package kuatiar

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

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
		case "strikethrough", "strike":
			style = style.Strikethrough(true)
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

// VisibleWidth computes the visible terminal cell width of text, ignoring CSI
// (\x1b[...m) and OSC (\x1b]...\x07 / \x1b]...\x1b\\) escape sequences.
func VisibleWidth(text string) int {
	width := 0
	rest := text

	for len(rest) > 0 {
		if rest[0] == 0x1b {
			rest = skipEscapeSequence(rest[1:])
			continue
		}
		r, size := utf8.DecodeRuneInString(rest)
		if r == utf8.RuneError && size == 1 {
			width++
			rest = rest[1:]
			continue
		}
		width += runeDisplayWidth(r)
		rest = rest[size:]
	}
	return width
}

// WrapVisible wraps text to maxWidth visible terminal columns without splitting
// ANSI/OSC sequences and preserving active SGR styles across line breaks.
func WrapVisible(text string, maxWidth int) []string {
	limit := maxWidth
	if limit < 1 {
		limit = 1
	}

	rawLines := strings.Split(text, "\n")
	out := make([]string, 0, len(rawLines))
	for _, rawLine := range rawLines {
		if rawLine == "" {
			out = append(out, "")
			continue
		}
		out = wrapSingleLine(rawLine, limit, out)
	}
	if len(out) == 0 {
		out = append(out, "")
	}
	return out
}

func wrapSingleLine(line string, limit int, out []string) []string {
	var current strings.Builder
	curWidth := 0
	var activeSGR []string
	rest := line

	for len(rest) > 0 {
		if rest[0] == 0x1b {
			nextRest := skipEscapeSequence(rest[1:])
			consumed := len(rest) - len(nextRest)
			seq := rest[:consumed]
			activeSGR = trackSGRState(seq, activeSGR)
			current.WriteString(seq)
			rest = nextRest
			continue
		}

		r, size := utf8.DecodeRuneInString(rest)
		if r == utf8.RuneError && size == 1 {
			r = utf8.RuneError
		}
		rw := runeDisplayWidth(r)

		if curWidth > 0 && curWidth+rw > limit {
			if len(activeSGR) > 0 {
				current.WriteString("\x1b[0m")
			}
			out = append(out, current.String())
			current.Reset()
			for _, s := range activeSGR {
				current.WriteString(s)
			}
			curWidth = 0
		}

		current.WriteRune(r)
		curWidth += rw
		rest = rest[size:]
	}

	return append(out, current.String())
}

func trackSGRState(seq string, activeSGR []string) []string {
	if !strings.HasPrefix(seq, "\x1b[") || !strings.HasSuffix(seq, "m") {
		return activeSGR
	}
	if seq == "\x1b[0m" || seq == "\x1b[m" {
		return activeSGR[:0]
	}
	return append(activeSGR, seq)
}

func skipEscapeSequence(afterEsc string) string {
	if len(afterEsc) == 0 {
		return ""
	}
	if afterEsc[0] == '[' {
		csi := afterEsc[1:]
		for i := 0; i < len(csi); i++ {
			b := csi[i]
			if b >= 0x40 && b <= 0x7e {
				return csi[i+1:]
			}
		}
		return ""
	}
	if afterEsc[0] == ']' {
		osc := afterEsc[1:]
		for i := 0; i < len(osc); i++ {
			if osc[i] == 0x07 {
				return osc[i+1:]
			}
			if osc[i] == 0x1b && i+1 < len(osc) && osc[i+1] == '\\' {
				return osc[i+2:]
			}
		}
		return ""
	}
	_, size := utf8.DecodeRuneInString(afterEsc)
	return afterEsc[size:]
}

func runeDisplayWidth(r rune) int {
	if r < 0x20 || r == 0x7f || (r >= 0x200b && r <= 0x200d) || (r >= 0xfe00 && r <= 0xfe0f) {
		return 0
	}
	if isWideRune(r) {
		return 2
	}
	return 1
}

func isWideRune(cp rune) bool {
	return (cp >= 0x1100 && cp <= 0x115f) ||
		(cp >= 0x2329 && cp <= 0x232a) ||
		(cp >= 0x2e80 && cp <= 0x303e) ||
		(cp >= 0x3040 && cp <= 0x33ff) ||
		(cp >= 0x3400 && cp <= 0x4dbf) ||
		(cp >= 0x4e00 && cp <= 0x9fff) ||
		(cp >= 0xa000 && cp <= 0xa4cf) ||
		(cp >= 0xac00 && cp <= 0xd7a3) ||
		(cp >= 0xf900 && cp <= 0xfaff) ||
		(cp >= 0xfe10 && cp <= 0xfe19) ||
		(cp >= 0xfe30 && cp <= 0xfe6f) ||
		(cp >= 0xff00 && cp <= 0xff60) ||
		(cp >= 0xffe0 && cp <= 0xffe6) ||
		(cp >= 0x1f300 && cp <= 0x1f64f) ||
		(cp >= 0x1f900 && cp <= 0x1f9ff) ||
		(cp >= 0x20000 && cp <= 0x2fffd) ||
		(cp >= 0x30000 && cp <= 0x3fffd)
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
