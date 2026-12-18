/**
 * @file widgets.go
 * @brief Specialized visual widgets (2-line WCAG flux diagrams and syntax-highlighted JSON dumps).
 *
 * SPDX-FileCopyrightText: 2026 Christian Tosta
 * SPDX-License-Identifier: Apache-2.0
 */

package kuatiar

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var jsonTokenRegex = regexp.MustCompile(`("(\\u[a-zA-Z0-9]{4}|\\[^u]|[^\\"])*"(\s*:)?|\b(true|false|null)\b|-?\d+(?:\.\d*)?(?:[eE][+\-]?\d+)?)`)

// FluxDiagram renders a two-line horizontal workflow pipeline with WCAG contrast badges.
func (r *ConsoleReporter) FluxDiagram(steps []string, label string) {
	if len(steps) == 0 {
		return
	}
	if label == "" {
		label = "Flux Diagram:"
	}

	if r.mode == OutputJSON {
		r.emitJSON(ProtocolEnvelope{
			Event:  "flux_diagram",
			Level:  1,
			Text:   strings.TrimSpace(label),
			Stream: "stdout",
			Data:   steps,
		})
		return
	}

	bgHex := r.Theme.Color("title_0", "#3daee9")
	fgHex := ContrastForeground(bgHex)

	badgeStyle := lipgloss.NewStyle().
		Renderer(r.renderer).
		Foreground(lipgloss.Color(fgHex)).
		Background(lipgloss.Color(bgHex)).
		Bold(true).
		Padding(0, 2)

	arrowStyle := r.Theme.ResolveStyle("link").
		Renderer(r.renderer).
		Bold(true)

	renderedSteps := make([]string, 0, len(steps))
	for _, step := range steps {
		cleaned := strings.TrimSpace(step)
		if r.useRich {
			renderedSteps = append(renderedSteps, badgeStyle.Render(cleaned))
		} else {
			renderedSteps = append(renderedSteps, "[ "+cleaned+" ]")
		}
	}

	sep := " ➔ "
	if r.useRich {
		sep = " " + arrowStyle.Render("➔") + " "
	}

	r.Status("info", strings.TrimSpace(label), 1)
	r.WriteStdout("")
	r.WriteStdout(Tab(2) + strings.Join(renderedSteps, sep))
	r.WriteStdout("")
}

// JSONDump serializes structured data as indented, syntax-highlighted JSON output.
func (r *ConsoleReporter) JSONDump(payload any) error {
	if r.mode == OutputJSON {
		r.emitJSON(ProtocolEnvelope{
			Event:  "json_dump",
			Level:  1,
			Stream: "stdout",
			Data:   payload,
		})
		return nil
	}

	raw, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal JSON payload: %w", err)
	}

	content := string(raw)
	if r.useRich {
		content = r.highlightJSON(content)
	}

	indented := indentBlock(content, 3)
	r.WriteStdout("\n" + indented + "\n")
	return nil
}

func (r *ConsoleReporter) highlightJSON(rawJSON string) string {
	braceStyle := r.Theme.ResolveStyle("default").Renderer(r.renderer)
	keyStyle := r.Theme.ResolveStyle("info").Renderer(r.renderer)
	strStyle := r.Theme.ResolveStyle("green").Renderer(r.renderer)
	numStyle := r.Theme.ResolveStyle("cyan").Renderer(r.renderer)
	boolStyle := r.Theme.ResolveStyle("info").Renderer(r.renderer).Italic(true)

	highlighted := jsonTokenRegex.ReplaceAllStringFunc(rawJSON, func(match string) string {
		if strings.HasPrefix(match, `"`) {
			if strings.HasSuffix(match, ":") {
				key := strings.TrimSuffix(match, ":")
				return keyStyle.Render(key) + ":"
			}
			return strStyle.Render(match)
		}
		if match == "true" || match == "false" || match == "null" {
			return boolStyle.Render(match)
		}
		return numStyle.Render(match)
	})

	highlighted = strings.ReplaceAll(highlighted, "{", braceStyle.Render("{"))
	highlighted = strings.ReplaceAll(highlighted, "}", braceStyle.Render("}"))
	return highlighted
}
