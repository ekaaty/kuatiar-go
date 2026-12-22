/**
 * @file symbols.go
 * @brief Re-exports isolated structural symbols and glyphs from internal/primitives.
 *
 * SPDX-FileCopyrightText: 2026 Christian Tosta
 * SPDX-License-Identifier: Apache-2.0
 */

package core

import "github.com/ekaaty/kuatiar-go/internal/primitives"

const (
	ExpanderCollapsed = primitives.ExpanderCollapsed
	ExpanderExpanded  = primitives.ExpanderExpanded

	LineCharUnderStrong  = primitives.LineCharUnderStrong
	LineCharUnderThin    = primitives.LineCharUnderThin
	LineCharSolidStrong  = primitives.LineCharSolidStrong
	LineCharSolidThin    = primitives.LineCharSolidThin
	LineCharDashedStrong = primitives.LineCharDashedStrong
	LineCharDashedThin   = primitives.LineCharDashedThin
	LineCharDottedStrong = primitives.LineCharDottedStrong
	LineCharDottedThin   = primitives.LineCharDottedThin

	BlockLeftBar   = primitives.BlockLeftBar
	BlockGutterSep = primitives.BlockGutterSep
	FluxArrow      = primitives.FluxArrow

	BarVertStrong = primitives.BarVertStrong
	BarVertThin   = primitives.BarVertThin

	StatusGeneric  = primitives.StatusGeneric
	StatusHint     = primitives.StatusHint
	StatusSuccess  = primitives.StatusSuccess
	StatusError    = primitives.StatusError
	StatusCritical = primitives.StatusCritical
	StatusWarning  = primitives.StatusWarning
	StatusDebug    = primitives.StatusDebug

	AlertNoteIcon      = primitives.AlertNoteIcon
	AlertTipIcon       = primitives.AlertTipIcon
	AlertImportantIcon = primitives.AlertImportantIcon
	AlertWarningIcon   = primitives.AlertWarningIcon
	AlertCautionIcon   = primitives.AlertCautionIcon

	HighlightStrong = primitives.HighlightStrong
	HighlightThin   = primitives.HighlightThin
	MiscFlag        = primitives.MiscFlag
	MiscArrowRight  = primitives.MiscArrowRight
	MiscTerminal    = primitives.MiscTerminal
	MiscNone        = primitives.MiscNone
)

var (
	BarHorizBlocks         = primitives.BarHorizBlocks
	BarVertBlocks          = primitives.BarVertBlocks
	ItemBullets            = primitives.ItemBullets
	TitleIndicators        = primitives.TitleIndicators
	BulletForLevel         = primitives.BulletForLevel
	TitleIndicatorForLevel = primitives.TitleIndicatorForLevel
)
