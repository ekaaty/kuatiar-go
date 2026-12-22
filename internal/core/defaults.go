/**
 * @file defaults.go
 * @brief Built-in Breeze fallback palette, typographic modifiers, and KDE color mappings.
 *
 * SPDX-FileCopyrightText: 2026 Christian Tosta
 * SPDX-License-Identifier: Apache-2.0
 */

package core

type colorMappingRule struct {
	tokens   []string
	iniKeys  []string
	fallback string
}

var kdeColorRules = []colorMappingRule{
	{
		tokens:   []string{"default", "file", "white"},
		iniKeys:  []string{"Colors:View.ForegroundNormal", "Foreground.Color"},
		fallback: "#fcfcfc",
	},
	{
		tokens:   []string{"bg_normal"},
		iniKeys:  []string{"Colors:View.BackgroundNormal", "Background.Color"},
		fallback: "#232629",
	},
	{
		tokens:   []string{"bg_alt"},
		iniKeys:  []string{"Colors:View.BackgroundAlternate", "BackgroundIntense.Color"},
		fallback: "#31363b",
	},
	{
		tokens:   []string{"gray", "muted", "title_5"},
		iniKeys:  []string{"Colors:View.ForegroundInactive", "Color0Intense.Color"},
		fallback: "#a1a9b1",
	},
	{
		tokens:   []string{"border"},
		iniKeys:  []string{"Colors:Window.ForegroundInactive", "Colors:View.ForegroundInactive"},
		fallback: "#6c737a",
	},
	{
		tokens:   []string{"title_0", "title_1", "title_3", "title_4", "highlight", "cyan"},
		iniKeys:  []string{"Colors:View.DecorationFocus", "Color6.Color"},
		fallback: "#3daee9",
	},
	{
		tokens:   []string{"title_2", "info", "link", "folder", "blue"},
		iniKeys:  []string{"Colors:View.ForegroundLink", "Color4.Color"},
		fallback: "#1d99f3",
	},
	{
		tokens:   []string{"success", "green"},
		iniKeys:  []string{"Colors:View.ForegroundPositive", "Color2.Color"},
		fallback: "#27ae60",
	},
	{
		tokens:   []string{"warning", "object", "yellow"},
		iniKeys:  []string{"Colors:View.ForegroundNeutral", "Color3.Color"},
		fallback: "#f67400",
	},
	{
		tokens:   []string{"error", "critical", "red"},
		iniKeys:  []string{"Colors:View.ForegroundNegative", "Color1.Color"},
		fallback: "#da4453",
	},
	{
		tokens:   []string{"debug", "magenta"},
		iniKeys:  []string{"Colors:View.ForegroundVisited", "Color5.Color"},
		fallback: "#9b59b6",
	},
}

// StyleDefaults defines the default typographic modifier for semantic tokens.
var StyleDefaults = map[string]string{
	"border":    "none",
	"critical":  "bold",
	"debug":     "italic",
	"default":   "none",
	"error":     "bold",
	"file":      "none",
	"folder":    "none",
	"gray":      "none",
	"highlight": "bold",
	"info":      "none",
	"link":      "bold",
	"muted":     "none",
	"object":    "none",
	"success":   "bold",
	"title_0":   "bold",
	"title_1":   "bold",
	"title_2":   "bold",
	"title_3":   "dim",
	"title_4":   "dim",
	"title_5":   "dim",
	"warning":   "bold",
}

// DefaultPalette returns a fresh copy of the built-in Breeze color tokens.
func DefaultPalette() map[string]string {
	out := make(map[string]string, 30)
	for _, rule := range kdeColorRules {
		for _, tok := range rule.tokens {
			out[tok] = rule.fallback
		}
	}
	return out
}

// DefaultStyleModifiers returns a fresh copy of the default typographic modifiers.
func DefaultStyleModifiers() map[string]string {
	out := make(map[string]string, len(StyleDefaults))
	for k, v := range StyleDefaults {
		out[k] = v
	}
	return out
}
