/**
 * @file list.go
 * @brief Container List widget composing ListItem elements.
 *
 * SPDX-FileCopyrightText: 2026 Christian Tosta
 * SPDX-License-Identifier: Apache-2.0
 */

package widgets

// ListKind specifies ordered or unordered list rendering.
type ListKind string

const (
	ListUnordered ListKind = "unordered"
	ListOrdered   ListKind = "ordered"
)

// List renders a collection of strings as ordered or unordered ListItem entries.
type List struct {
	Items        []string
	Kind         ListKind
	Level        int
	CustomSymbol string
}

// NewList constructs a List widget.
func NewList(items []string, kind ListKind, level int, customSymbol string) List {
	if kind == "" {
		kind = ListUnordered
	}
	return List{
		Items:        items,
		Kind:         kind,
		Level:        level,
		CustomSymbol: customSymbol,
	}
}

// Render emits every item in the List to the given Reporter.
func (l List) Render(r Reporter) {
	for idx, text := range l.Items {
		var marker ListMarker
		if l.Kind == ListOrdered {
			marker = ListMarker{
				Kind:  MarkerOrdered,
				Index: idx + 1,
			}
		} else {
			marker = ListMarker{
				Kind:   MarkerBullet,
				Custom: l.CustomSymbol,
			}
		}
		NewListItem(text, l.Level, marker).Render(r)
	}
}
