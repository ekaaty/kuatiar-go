/**
 * @file symbols.go
 * @brief Single source of truth for all structural terminal glyphs, markers, and block characters.
 *
 * SPDX-FileCopyrightText: 2026 Christian Tosta
 * SPDX-License-Identifier: Apache-2.0
 */

package primitives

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

// Block, gutter, and diagram glyphs.
const (
	BlockLeftBar   string = "▎"
	BlockGutterSep string = "│"
	FluxArrow      string = "➔"
)

// Vertical and fractional bar glyphs.
const (
	BarVertStrong string = "┃"
	BarVertThin   string = "│"
)

// BarHorizBlocks maps eighth-cell horizontal fill levels (0..7).
var BarHorizBlocks = [8]string{"▏", "▎", "▍", "▌", "▋", "▊", "▉", "█"}

// BarVertBlocks maps eighth-cell vertical fill levels (0..7).
var BarVertBlocks = [8]string{"▁", "▂", "▃", "▄", "▅", "▆", "▇", "█"}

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

// GitHub-Flavored Markdown alert icons.
const (
	AlertNoteIcon      string = "ℹ"
	AlertTipIcon       string = "✦"
	AlertImportantIcon string = "⚑"
	AlertWarningIcon   string = "▲"
	AlertCautionIcon   string = "✖"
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
	if level < 0 || level >= len(TitleIndicators) {
		return TitleIndicators[len(TitleIndicators)-1]
	}
	return TitleIndicators[level]
}
