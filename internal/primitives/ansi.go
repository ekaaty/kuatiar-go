/**
 * @file ansi.go
 * @brief Zero-dependency ANSI/OSC escape parser, WCAG 2.1 sRGB contrast, and safe line wrapping.
 *
 * SPDX-FileCopyrightText: 2026 Christian Tosta
 * SPDX-License-Identifier: Apache-2.0
 */

package primitives

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/charmbracelet/lipgloss"
)

var ansiColorCodes = map[string]string{
	"black": "0", "red": "1", "green": "2", "yellow": "3",
	"blue": "4", "magenta": "5", "cyan": "6", "white": "7",
	"bright_black": "8", "bright_red": "9", "bright_green": "10", "bright_yellow": "11",
	"bright_blue": "12", "bright_magenta": "13", "bright_cyan": "14", "bright_white": "15",
}

// ParseColorToken resolves a "#rgb", "#rrggbb", or ANSI named color token into a lipgloss.Color.
func ParseColorToken(tok string) (lipgloss.Color, bool) {
	lower := strings.ToLower(strings.TrimSpace(tok))
	if strings.HasPrefix(lower, "#") && (len(lower) == 4 || len(lower) == 7) {
		return lipgloss.Color(lower), true
	}
	if code, ok := ansiColorCodes[lower]; ok {
		return lipgloss.Color(code), true
	}
	return "", false
}

// ContrastForeground selects "#181a1c" or "#ffffff" based on WCAG 2.1 sRGB relative luminance.
func ContrastForeground(bgHex string) string {
	cleaned := strings.TrimSpace(bgHex)
	if !strings.HasPrefix(cleaned, "#") {
		return "#181a1c"
	}
	hex := cleaned[1:]
	if len(hex) == 3 {
		hex = fmt.Sprintf("%c%c%c%c%c%c", hex[0], hex[0], hex[1], hex[1], hex[2], hex[2])
	}
	if len(hex) != 6 {
		return "#181a1c"
	}
	r, errR := strconv.ParseUint(hex[0:2], 16, 8)
	g, errG := strconv.ParseUint(hex[2:4], 16, 8)
	b, errB := strconv.ParseUint(hex[4:6], 16, 8)
	if errR != nil || errG != nil || errB != nil {
		return "#181a1c"
	}
	linear := func(c uint64) float64 {
		s := float64(c) / 255.0
		if s <= 0.04045 {
			return s / 12.92
		}
		return math.Pow((s+0.055)/1.055, 2.4)
	}
	if 0.2126*linear(r)+0.7152*linear(g)+0.0722*linear(b) > 0.179 {
		return "#181a1c"
	}
	return "#ffffff"
}

// SanitizeTerminalEscapes strips dangerous control sequences (OSC 52 clipboard, cursor movement,
// screen clear) while preserving SGR (\x1b[...m) and OSC 8 hyperlinks.
func SanitizeTerminalEscapes(text string) string {
	if !strings.ContainsRune(text, 0x1b) {
		return text
	}
	var b strings.Builder
	b.Grow(len(text))
	for rest := text; len(rest) > 0; {
		if rest[0] == 0x1b {
			nextRest := skipEscapeSequence(rest[1:])
			seq := rest[:len(rest)-len(nextRest)]
			if (strings.HasPrefix(seq, "\x1b[") && strings.HasSuffix(seq, "m")) || strings.HasPrefix(seq, "\x1b]8;;") {
				b.WriteString(seq)
			}
			rest = nextRest
			continue
		}
		r, size := utf8.DecodeRuneInString(rest)
		if !(r == utf8.RuneError && size == 1) {
			b.WriteRune(r)
		}
		rest = rest[size:]
	}
	return b.String()
}

func walkVisibleRunes(text string, fn func(r rune)) {
	for rest := text; len(rest) > 0; {
		if rest[0] == 0x1b {
			rest = skipEscapeSequence(rest[1:])
			continue
		}
		r, size := utf8.DecodeRuneInString(rest)
		fn(r)
		rest = rest[size:]
	}
}

// StripANSI removes all CSI (\x1b[...) and OSC (\x1b]...\x07 / \x1b]...\x1b\\) escape sequences.
func StripANSI(text string) string {
	if !strings.ContainsRune(text, 0x1b) {
		return text
	}
	var b strings.Builder
	b.Grow(len(text))
	walkVisibleRunes(text, func(r rune) {
		if r != utf8.RuneError {
			b.WriteRune(r)
		}
	})
	return b.String()
}

// VisibleWidth computes the visible terminal cell width of text, ignoring CSI and OSC escapes.
func VisibleWidth(text string) int {
	width := 0
	walkVisibleRunes(text, func(r rune) {
		width += runeDisplayWidth(r)
	})
	return width
}

// WrapVisible wraps text to maxWidth visible terminal columns preserving active SGR styles.
func WrapVisible(text string, maxWidth int) []string {
	if maxWidth < 1 {
		maxWidth = 1
	}
	rawLines := strings.Split(text, "\n")
	out := make([]string, 0, len(rawLines))
	for _, rawLine := range rawLines {
		if rawLine == "" {
			out = append(out, "")
		} else {
			out = wrapSingleLine(rawLine, maxWidth, out)
		}
	}
	if len(out) == 0 {
		return []string{""}
	}
	return out
}

func wrapSingleLine(line string, limit int, out []string) []string {
	var current strings.Builder
	curWidth := 0
	var activeSGR []string

	for rest := line; len(rest) > 0; {
		if rest[0] == 0x1b {
			nextRest := skipEscapeSequence(rest[1:])
			seq := rest[:len(rest)-len(nextRest)]
			if strings.HasPrefix(seq, "\x1b[") && strings.HasSuffix(seq, "m") {
				if seq == "\x1b[0m" || seq == "\x1b[m" {
					activeSGR = activeSGR[:0]
				} else {
					activeSGR = append(activeSGR, seq)
				}
			}
			current.WriteString(seq)
			rest = nextRest
			continue
		}

		r, size := utf8.DecodeRuneInString(rest)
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

func skipEscapeSequence(afterEsc string) string {
	if len(afterEsc) == 0 {
		return ""
	}
	if afterEsc[0] == '[' {
		for i := 1; i < len(afterEsc); i++ {
			if afterEsc[i] >= 0x40 && afterEsc[i] <= 0x7e {
				return afterEsc[i+1:]
			}
		}
		return ""
	}
	if afterEsc[0] == ']' {
		for i := 1; i < len(afterEsc); i++ {
			if afterEsc[i] == 0x07 {
				return afterEsc[i+1:]
			}
			if afterEsc[i] == 0x1b && i+1 < len(afterEsc) && afterEsc[i+1] == '\\' {
				return afterEsc[i+2:]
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
	if unicode.In(r, unicode.Han, unicode.Hangul, unicode.Hiragana, unicode.Katakana) ||
		(r >= 0xff00 && r <= 0xff60) ||
		(r >= 0xffe0 && r <= 0xffe6) ||
		(r >= 0x1f300 && r <= 0x1f9ff) {
		return 2
	}
	return 1
}

// RepeatSpaces returns n ASCII space characters.
func RepeatSpaces(n int) string {
	if n <= 0 {
		return ""
	}
	return strings.Repeat(" ", n)
}
