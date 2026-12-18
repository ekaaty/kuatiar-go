/**
 * @file main.go
 * @brief Interactive showcase of Kuatiar terminal formatting components.
 *
 * SPDX-FileCopyrightText: 2026 Christian Tosta
 * SPDX-License-Identifier: Apache-2.0
 */

package main

import (
	"flag"
	"os"

	"github.com/ekaaty/kuatiar-go"
)

func runShowcase(mode kuatiar.OutputMode) {
	theme := kuatiar.DefaultTheme()

	opts := []kuatiar.ReporterOption{kuatiar.WithTheme(theme)}
	if mode != kuatiar.OutputAuto {
		opts = append(opts, kuatiar.WithOutputMode(mode))
	}

	ui := kuatiar.NewConsoleReporter(opts...)

	// 1. Section Titles Hierarchy
	ui.Title("Kuatiar Visual Engine Showcase", 0)
	ui.Title("Subsystem Initialization", 1)
	ui.Title("Local Module Context", 2)

	// 2. Progression Items & Nested Bullets (aligned under level 2 context)
	ui.Item("Loading semantic colorscheme palette ("+theme.Name+")", 3, false, "")
	ui.Item("Resolving terminal dimensions and indentation", 3, true, "")
	ui.Item("Checking optional Lip Gloss backend availability", 4, true, "")
	ui.Item("Custom glyph item marker", 3, false, kuatiar.MiscFlag)

	// 3. Semantic Status Messages (aligned under level 1 section)
	ui.Title("Semantic Status Engine", 1)
	ui.Status("info", "Connected to local workspace context.", 2)
	ui.Status("hint", "Hint: Run with KUATIAR_OUTPUT=json for structured JSONL events.", 2)
	ui.Status("notice", "Configuration file loaded from XDG directory.", 2)
	ui.Status("success", "All static type checks and unit tests passed.", 2)
	ui.Status("warning", "Optional dependency cache is older than 7 days.", 2)
	ui.Status("debug", "Active theme tokens loaded.", 2)
	ui.Status("error", "Simulated recoverable I/O warning on stderr.", 2)
	ui.Status("critical", "Simulated fatal boundary alert on stderr.", 2)

	// 4. Structured N-Column Summary Table
	backend := "Plain-Text Fallback"
	if ui.Mode() == kuatiar.OutputRich {
		backend = "Lip Gloss Console"
	} else if ui.Mode() == kuatiar.OutputJSON {
		backend = "kuatiar.v1 JSONL Stream"
	}

	payload := kuatiar.TableData{
		Title:   "Repository Health Summary",
		Headers: []string{"Component", "Current Status", "Compliance"},
		Rows: [][]string{
			{"Active Theme", theme.Name, "KDE .colors / themerc"},
			{"License Audit", "SPDX Apache-2.0", "REUSE 3.2"},
			{"Go Standard", "Go 1.23 / gofmt / go vet", "Zero External Parsers"},
			{"Rendering Backend", backend, "kuatiar.v1 Parity"},
		},
	}

	style := kuatiar.TableStyleConfig{
		TitleLevel:   2,
		TitleColor:   "title_1",
		HeaderColor:  "title_1",
		HeaderLine:   "thin",
		BorderColor:  "border",
		TopBorder:    "strong",
		BottomBorder: "strong",
	}
	ui.Table(payload, style)

	// 5. Two-Line Horizontal Workflow Pipeline with WCAG Contrast
	ui.FluxDiagram(
		[]string{"Discover", "Validate", "Build", "Audit", "Publish"},
		"Release Pipeline:",
	)

	// 6. Structured JSON Output
	ui.Title("JSON Payload Inspection", 1)
	type showcaseMeta struct {
		Library    string `json:"library"`
		Version    string `json:"version"`
		Theme      string `json:"theme"`
		OutputMode string `json:"output_mode"`
	}

	if err := ui.JSONDump(showcaseMeta{
		Library:    "kuatiar-go",
		Version:    "0.9.87",
		Theme:      theme.Name,
		OutputMode: string(ui.Mode()),
	}); err != nil {
		os.Exit(1)
	}
}

func main() {
	plain := flag.Bool("plain", false, "Disable Lip Gloss rendering and preview plain-text fallback output.")
	jsonOut := flag.Bool("json", false, "Emit structured kuatiar.v1 JSONL output.")
	flag.Parse()

	mode := kuatiar.OutputAuto
	if *jsonOut {
		mode = kuatiar.OutputJSON
	} else if *plain {
		mode = kuatiar.OutputPlain
	}

	runShowcase(mode)
}
