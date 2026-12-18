/**
 * @file symbols.go
 * @brief Isolated structural symbols and glyphs for terminal rendering.
 *
 * SPDX-FileCopyrightText: 2026 Christian Tosta
 * SPDX-License-Identifier: Apache-2.0
 */

package kuatiar

// Expander indicators.
const (
	ExpanderCollapsed string = "+"
	ExpanderExpanded  string = "-"
)

// Horizontal line glyphs.
const (
	LineCharUnderStrong  string = "▬"
	LineCharUnderThin    string = "▁"
	LineCharSolidStrong  string = "━"
	LineCharSolidThin    string = "─"
	LineCharDashedStrong string = "╍"
	LineCharDashedThin   string = "╌"
	LineCharDottedStrong string = "┉"
	LineCharDottedThin   string = "┄"
)

// Semantic status markers.
const (
	StatusGeneric  string = "▪"
	StatusHint     string = "⟡"
	StatusSuccess  string = "✔"
	StatusError    string = "✖"
	StatusCritical string = "▲"
	StatusWarning  string = "✱"
	StatusDebug    string = "❖"
)

// Highlight and miscellaneous glyphs.
const (
	HighlightStrong string = "▬"
	HighlightThin   string = "▁"
	MiscFlag        string = "⚑"
	MiscArrowRight  string = "🢂"
	MiscTerminal    string = "$"
	MiscNone        string = ""
)

// ItemBullets maps nesting levels (0..7) to bullet glyphs.
var ItemBullets = [8]string{"▪", "▫", "•", "◦", "‣", "▹", "⬥", "⬦"}

// TitleIndicators maps heading levels (0..5) to prefix glyphs.
var TitleIndicators = [6]string{"❱❱❱", "❱❱", "❱", "›››", "››", "›"}

// BulletForLevel returns the bullet glyph for a given nesting level, clamped to level 7.
func BulletForLevel(level int) string {
	if level < 0 {
		return ItemBullets[0]
	}
	if level >= len(ItemBullets) {
		return ItemBullets[len(ItemBullets)-1]
	}
	return ItemBullets[level]
}

// TitleIndicatorForLevel returns the title indicator glyph for a given level, clamped to level 5.
func TitleIndicatorForLevel(level int) string {
	if level < 0 {
		return TitleIndicators[len(TitleIndicators)-1]
	}
	if level >= len(TitleIndicators) {
		return TitleIndicators[len(TitleIndicators)-1]
	}
	return TitleIndicators[level]
}
