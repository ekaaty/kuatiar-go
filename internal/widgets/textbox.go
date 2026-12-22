/**
 * @file textbox.go
 * @brief Rectangular padded container widget (TextBox) composed atop the Surface primitive.
 *
 * SPDX-FileCopyrightText: 2026 Christian Tosta
 * SPDX-License-Identifier: Apache-2.0
 */

package widgets

import "github.com/ekaaty/kuatiar-go/internal/primitives"

// TextBoxOptions configures padding, width, background tinting, and left accent bar for a TextBox.
type TextBoxOptions struct {
	Level        int
	Width        int
	PadLeft      int
	PadRight     int
	PadTop       int
	PadBottom    int
	ZeroPadding  bool
	BGToken      string
	TintAlpha    float64
	HasTint      bool
	LeftBarChar  string
	LeftBarToken string
}

// DefaultTextBoxOptions returns baseline TextBoxOptions with 2-column horizontal padding at level 1.
func DefaultTextBoxOptions() TextBoxOptions {
	return TextBoxOptions{
		Level:    1,
		PadLeft:  2,
		PadRight: 2,
	}
}

// TextBox renders wrapped text inside a padded Surface container.
type TextBox struct {
	Content string
	Options TextBoxOptions
}

// NewTextBox constructs a TextBox widget.
func NewTextBox(content string, opts TextBoxOptions) TextBox {
	if !opts.ZeroPadding && opts.PadLeft == 0 && opts.PadRight == 0 {
		opts.PadLeft = 2
		opts.PadRight = 2
	}
	return TextBox{
		Content: content,
		Options: opts,
	}
}

// Render emits the TextBox to the given Reporter.
func (tb TextBox) Render(r Reporter) {
	opts := tb.Options
	if r.IsJSON() {
		var tint any
		if opts.HasTint {
			tint = opts.TintAlpha
		}
		r.EmitEvent("textbox", map[string]any{
			"content":    tb.Content,
			"level":      opts.Level,
			"bg_token":   nullableString(opts.BGToken),
			"tint_alpha": tint,
		})
		return
	}

	fallbackWidth := r.TerminalWidth(opts.Level)
	style := primitives.SurfaceStyle{
		Width:        opts.Width,
		PadLeft:      opts.PadLeft,
		PadRight:     opts.PadRight,
		PadTop:       opts.PadTop,
		PadBottom:    opts.PadBottom,
		BGToken:      opts.BGToken,
		TintAlpha:    opts.TintAlpha,
		HasTint:      opts.HasTint,
		LeftBarChar:  opts.LeftBarChar,
		LeftBarToken: opts.LeftBarToken,
		Line: primitives.LineStyle{
			Indent: opts.Level,
		},
	}

	surf := primitives.NewSurface(primitives.SurfaceSource{
		WrappedText: tb.Content,
		MaxWidth:    fallbackWidth,
	}, style)
	for _, line := range surf.Render(r.Theme(), r.IsRich(), fallbackWidth) {
		r.WriteStdout(line)
	}
}
