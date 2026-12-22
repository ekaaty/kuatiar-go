/**
 * @file kuatiar.go
 * @brief Public root facade re-exporting core engine, atomic primitives, and widgets.
 *
 * SPDX-FileCopyrightText: 2026 Christian Tosta
 * SPDX-License-Identifier: Apache-2.0
 */

package kuatiar

import (
	"github.com/ekaaty/kuatiar-go/internal/core"
	"github.com/ekaaty/kuatiar-go/internal/primitives"
	"github.com/ekaaty/kuatiar-go/internal/widgets"
)

// Core engine and theme types.
type (
	ConsoleReporter = core.ConsoleReporter
	ReporterOption  = core.ReporterOption
	TitleOptions    = core.TitleOptions
	Theme           = core.Theme
	SchemeEntry     = core.SchemeEntry
	OutputMode      = core.OutputMode
	Widget          = core.Widget
	Reporter        = core.Reporter
)

// Protocol and OutputMode constants.
const (
	ProtocolVersion       = core.ProtocolVersion
	ProtocolSchemaVersion = core.ProtocolSchemaVersion

	OutputAuto  = core.OutputAuto
	OutputRich  = core.OutputRich
	OutputPlain = core.OutputPlain
	OutputJSON  = core.OutputJSON
)

// Theme and security constants.
const (
	MaxThemeBytes = core.MaxThemeBytes
)

// Symbol constants.
const (
	ExpanderCollapsed = core.ExpanderCollapsed
	ExpanderExpanded  = core.ExpanderExpanded

	LineCharUnderStrong  = core.LineCharUnderStrong
	LineCharUnderThin    = core.LineCharUnderThin
	LineCharSolidStrong  = core.LineCharSolidStrong
	LineCharSolidThin    = core.LineCharSolidThin
	LineCharDashedStrong = core.LineCharDashedStrong
	LineCharDashedThin   = core.LineCharDashedThin
	LineCharDottedStrong = core.LineCharDottedStrong
	LineCharDottedThin   = core.LineCharDottedThin

	BlockLeftBar   = core.BlockLeftBar
	BlockGutterSep = core.BlockGutterSep
	FluxArrow      = core.FluxArrow

	BarVertStrong = core.BarVertStrong
	BarVertThin   = core.BarVertThin

	StatusGeneric  = core.StatusGeneric
	StatusHint     = core.StatusHint
	StatusSuccess  = core.StatusSuccess
	StatusError    = core.StatusError
	StatusCritical = core.StatusCritical
	StatusWarning  = core.StatusWarning
	StatusDebug    = core.StatusDebug

	AlertNoteIcon      = core.AlertNoteIcon
	AlertTipIcon       = core.AlertTipIcon
	AlertImportantIcon = core.AlertImportantIcon
	AlertWarningIcon   = core.AlertWarningIcon
	AlertCautionIcon   = core.AlertCautionIcon

	HighlightStrong = core.HighlightStrong
	HighlightThin   = core.HighlightThin
	MiscFlag        = core.MiscFlag
	MiscArrowRight  = core.MiscArrowRight
	MiscTerminal    = core.MiscTerminal
	MiscNone        = core.MiscNone
)

// Core variables, symbol tables, constructors, and helpers.
var (
	StyleDefaults   = core.StyleDefaults
	BarHorizBlocks  = core.BarHorizBlocks
	BarVertBlocks   = core.BarVertBlocks
	ItemBullets     = core.ItemBullets
	TitleIndicators = core.TitleIndicators

	NewConsoleReporter = core.NewConsoleReporter
	WithTheme          = core.WithTheme
	WithWriters        = core.WithWriters
	WithRich           = core.WithRich
	WithOutputMode     = core.WithOutputMode
	WithWidth          = core.WithWidth
	Tab                = core.Tab

	ParseOutputMode   = core.ParseOutputMode
	ResolveOutputMode = core.ResolveOutputMode

	DefaultPalette        = core.DefaultPalette
	DefaultStyleModifiers = core.DefaultStyleModifiers
	BuiltinDefaultTheme   = core.BuiltinDefaultTheme
	ThemeFromBytes        = core.ThemeFromBytes
	ThemeFromFile         = core.ThemeFromFile
	LoadTheme             = core.LoadTheme
	DefaultTheme          = core.DefaultTheme

	ValidateSchemeName = core.ValidateSchemeName
	ThemeCachePath     = core.ThemeCachePath
	SchemeSearchDirs   = core.SchemeSearchDirs
	ListSchemes        = core.ListSchemes
	ResolveSchemeFile  = core.ResolveSchemeFile

	ParseStyleExpr      = core.ParseStyleExpr
	StripANSI           = core.StripANSI
	VisibleWidth        = core.VisibleWidth
	WrapVisible         = core.WrapVisible
	NormalizeColorValue = core.NormalizeColorValue
	ContrastForeground  = core.ContrastForeground

	BulletForLevel         = core.BulletForLevel
	TitleIndicatorForLevel = core.TitleIndicatorForLevel
)

// Primitive type re-exports.
type (
	ThemeReader   = primitives.ThemeReader
	CellStyle     = primitives.CellStyle
	Cell          = primitives.Cell
	SpanRole      = primitives.SpanRole
	SpanStyle     = primitives.SpanStyle
	Span          = primitives.Span
	TextAlign     = primitives.TextAlign
	LineStyle     = primitives.LineStyle
	LineSource    = primitives.LineSource
	Line          = primitives.Line
	SurfaceStyle  = primitives.SurfaceStyle
	SurfaceSource = primitives.SurfaceSource
	Surface       = primitives.Surface
)

// SpanRole constants.
const (
	SpanPlain         = primitives.SpanPlain
	SpanBold          = primitives.SpanBold
	SpanItalic        = primitives.SpanItalic
	SpanUnderline     = primitives.SpanUnderline
	SpanStrikethrough = primitives.SpanStrikethrough
	SpanCode          = primitives.SpanCode
	SpanKbd           = primitives.SpanKbd
	SpanMark          = primitives.SpanMark
	SpanLink          = primitives.SpanLink
	SpanToken         = primitives.SpanToken
)

// TextAlign constants.
const (
	AlignLeft   = primitives.AlignLeft
	AlignCenter = primitives.AlignCenter
	AlignRight  = primitives.AlignRight
)

// Primitive constructors.
var (
	NewCellStyle        = primitives.NewCellStyle
	NewCell             = primitives.NewCell
	GlyphCells          = primitives.GlyphCells
	NewSpanStyle        = primitives.NewSpanStyle
	NewSpan             = primitives.NewSpan
	NewLineStyle        = primitives.NewLineStyle
	NewLine             = primitives.NewLine
	DefaultSurfaceStyle = primitives.DefaultSurfaceStyle
	NewSurface          = primitives.NewSurface
)

// Widget type re-exports.
type (
	Rule             = widgets.Rule
	Title            = widgets.Title
	ListMarkerKind   = widgets.ListMarkerKind
	ListMarker       = widgets.ListMarker
	ListItem         = widgets.ListItem
	ListKind         = widgets.ListKind
	List             = widgets.List
	Pill             = widgets.Pill
	Flux             = widgets.Flux
	BarDirection     = widgets.BarDirection
	BarStyle         = widgets.BarStyle
	BarOptions       = widgets.BarOptions
	Bar              = widgets.Bar
	PercentPlacement = widgets.PercentPlacement
	ThresholdBand    = widgets.ThresholdBand
	ProgressOptions  = widgets.ProgressOptions
	Progress         = widgets.Progress
	TextBoxOptions   = widgets.TextBoxOptions
	TextBox          = widgets.TextBox
	Blockquote       = widgets.Blockquote
	CodeBoxOptions   = widgets.CodeBoxOptions
	CodeBox          = widgets.CodeBox
	AlertKind        = widgets.AlertKind
	Alert            = widgets.Alert
	TableData        = widgets.TableData
	TableStyleConfig = widgets.TableStyleConfig
	Table            = widgets.Table
	JsonDump         = widgets.JsonDump
)

// Widget enum constants.
const (
	MarkerBullet  = widgets.MarkerBullet
	MarkerOrdered = widgets.MarkerOrdered
	MarkerStatus  = widgets.MarkerStatus

	ListUnordered = widgets.ListUnordered
	ListOrdered   = widgets.ListOrdered

	BarHorizontal = widgets.BarHorizontal
	BarVertical   = widgets.BarVertical
	BarStrong     = widgets.BarStrong
	BarThin       = widgets.BarThin
	BarFractional = widgets.BarFractional

	PercentSide   = widgets.PercentSide
	PercentInside = widgets.PercentInside
	PercentHidden = widgets.PercentHidden

	AlertNote      = widgets.AlertNote
	AlertTip       = widgets.AlertTip
	AlertImportant = widgets.AlertImportant
	AlertWarning   = widgets.AlertWarning
	AlertCaution   = widgets.AlertCaution
)

// Widget constructors and helpers.
var (
	NewRule                = widgets.NewRule
	NewTitle               = core.NewTitle
	NewListItem            = widgets.NewListItem
	NewList                = widgets.NewList
	NewPill                = widgets.NewPill
	NewFlux                = widgets.NewFlux
	DefaultBarOptions      = widgets.DefaultBarOptions
	NewBar                 = widgets.NewBar
	DefaultProgressOptions = widgets.DefaultProgressOptions
	NewProgress            = widgets.NewProgress
	DefaultTextBoxOptions  = widgets.DefaultTextBoxOptions
	NewTextBox             = widgets.NewTextBox
	NewBlockquote          = widgets.NewBlockquote
	NewCodeBox             = widgets.NewCodeBox
	ParseAlertKind         = widgets.ParseAlertKind
	NewAlert               = widgets.NewAlert
	DefaultTableStyle      = widgets.DefaultTableStyle
	NewTable               = widgets.NewTable
	NewJsonDump            = widgets.NewJsonDump
)
