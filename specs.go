/**
 * @file specs.go
 * @brief Semantic status routing specifications and line glyph mappings for ConsoleReporter.
 *
 * SPDX-FileCopyrightText: 2026 Christian Tosta
 * SPDX-License-Identifier: Apache-2.0
 */

package kuatiar

import "strings"

type lineKey struct {
	lineType string
	style    string
}

var lineGlyphs = map[lineKey]string{
	{"under", "strong"}:  LineCharUnderStrong,
	{"under", "thin"}:    LineCharUnderThin,
	{"dashed", "strong"}: LineCharDashedStrong,
	{"dashed", "thin"}:   LineCharDashedThin,
	{"dotted", "strong"}: LineCharDottedStrong,
	{"dotted", "thin"}:   LineCharDottedThin,
	{"solid", "strong"}:  LineCharSolidStrong,
	{"solid", "thin"}:    LineCharSolidThin,
}

type statusSpec struct {
	symbol  string
	token   string
	isError bool
}

var statusMap = map[string]statusSpec{
	"completed": {StatusSuccess, "success", false},
	"done":      {StatusSuccess, "success", false},
	"success":   {StatusSuccess, "success", false},
	"succ":      {StatusSuccess, "success", false},
	"warning":   {StatusWarning, "warning", false},
	"warn":      {StatusWarning, "warning", false},
	"error":     {StatusError, "error", true},
	"critical":  {StatusCritical, "critical", true},
	"crit":      {StatusCritical, "critical", true},
	"debug":     {StatusDebug, "debug", false},
	"dbg":       {StatusDebug, "debug", false},
	"notice":    {StatusGeneric, "cyan", false},
	"noti":      {StatusGeneric, "cyan", false},
	"hint":      {StatusHint, "info", false},
	"info":      {StatusGeneric, "info", false},
	"none":      {MiscNone, "info", false},
}

var defaultStatusSpec = statusSpec{StatusGeneric, "gray", false}

func resolveLineGlyph(level int, lineType, style string) (string, string) {
	resolvedType := strings.ToLower(strings.TrimSpace(lineType))
	if resolvedType == "" {
		switch level {
		case 0:
			resolvedType = "under"
		case 1:
			resolvedType = "solid"
		case 2:
			resolvedType = "dashed"
		default:
			resolvedType = "dotted"
		}
	}

	resolvedStyle := strings.ToLower(strings.TrimSpace(style))
	if resolvedStyle == "" {
		if level == 0 || level == 1 {
			resolvedStyle = "strong"
		} else {
			resolvedStyle = "thin"
		}
	}

	glyph, ok := lineGlyphs[lineKey{resolvedType, resolvedStyle}]
	if !ok {
		glyph = LineCharSolidThin
	}
	return resolvedType, glyph
}
