/**
 * @file flux.go
 * @brief Horizontal forward workflow Flux widget composing contrasting Pill items.
 *
 * SPDX-FileCopyrightText: 2026 Christian Tosta
 * SPDX-License-Identifier: Apache-2.0
 */

package widgets

import (
	"fmt"
	"strings"

	"github.com/ekaaty/kuatiar-go/internal/primitives"
)

// Flux renders a labeled horizontal workflow diagram of contrasting Pill stages.
type Flux struct {
	Steps []string
	Label string
}

// NewFlux constructs a Flux workflow diagram widget.
func NewFlux(steps []string, label string) Flux {
	return Flux{
		Steps: steps,
		Label: label,
	}
}

// Render emits the Flux diagram to the given Reporter.
func (f Flux) Render(r Reporter) {
	if len(f.Steps) == 0 {
		return
	}
	if r.IsJSON() {
		r.EmitEvent("flux", map[string]any{
			"label": f.Label,
			"steps": f.Steps,
		})
		return
	}

	isRich := r.IsRich()
	pills := make([]string, 0, len(f.Steps))
	for _, step := range f.Steps {
		pills = append(pills, NewPill(strings.TrimSpace(step), "", "title_0").FormatInline(r.Theme(), isRich))
	}

	arrow := fmt.Sprintf(" %s ", r.Color(primitives.FluxArrow, "success"))
	if trimmedLabel := strings.TrimSpace(f.Label); trimmedLabel != "" {
		NewListItem(trimmedLabel, 1, ListMarker{
			Kind:       MarkerStatus,
			StatusKind: "info",
		}).Render(r)
	}

	leadingNewline := ""
	if isRich {
		leadingNewline = "\n"
	}
	r.WriteStdout(fmt.Sprintf("%s    %s\n", leadingNewline, strings.Join(pills, arrow)))
}
