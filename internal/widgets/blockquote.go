/**
 * @file blockquote.go
 * @brief Indented vertical-accent Blockquote widget composed atop TextBox.
 *
 * SPDX-FileCopyrightText: 2026 Christian Tosta
 * SPDX-License-Identifier: Apache-2.0
 */

package widgets

import "github.com/ekaaty/kuatiar-go/internal/primitives"

// Blockquote renders indented text with a continuous left vertical accent bar.
type Blockquote struct {
	Text  string
	Level int
}

// NewBlockquote constructs a Blockquote widget.
func NewBlockquote(text string, level int) Blockquote {
	return Blockquote{
		Text:  text,
		Level: level,
	}
}

// Render emits the Blockquote to the given Reporter.
func (bq Blockquote) Render(r Reporter) {
	if r.IsJSON() {
		r.EmitEvent("blockquote", map[string]any{
			"text":  bq.Text,
			"level": bq.Level,
		})
		return
	}

	NewTextBox(bq.Text, TextBoxOptions{
		Level:        bq.Level,
		PadLeft:      1,
		PadRight:     1,
		LeftBarChar:  primitives.BlockLeftBar,
		LeftBarToken: "border",
	}).Render(r)
}
