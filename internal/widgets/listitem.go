/**
 * @file listitem.go
 * @brief Semantic ListItem widget supporting bullets, ordered indices, and status routing.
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

// ListMarkerKind distinguishes bulleted, ordered, and semantic status list items.
type ListMarkerKind string

const (
	MarkerBullet  ListMarkerKind = "bullet"
	MarkerOrdered ListMarkerKind = "ordered"
	MarkerStatus  ListMarkerKind = "status"
)

// ListMarker configures the prefix glyph and routing semantics of a ListItem.
type ListMarker struct {
	Kind       ListMarkerKind
	Nested     bool
	Custom     string
	Index      int
	StatusKind string
}

// ListItem represents a single indented list entry or semantic status line.
type ListItem struct {
	Level    int
	Marker   string
	Message  string
	Token    string
	ToStderr bool
	Kind     ListMarker
}

type statusSpec struct {
	symbol  string
	token   string
	isError bool
}

var statusSpecs = map[string]statusSpec{
	"completed": {primitives.StatusSuccess, "success", false},
	"done":      {primitives.StatusSuccess, "success", false},
	"success":   {primitives.StatusSuccess, "success", false},
	"succ":      {primitives.StatusSuccess, "success", false},
	"warning":   {primitives.StatusWarning, "warning", false},
	"warn":      {primitives.StatusWarning, "warning", false},
	"error":     {primitives.StatusError, "error", true},
	"critical":  {primitives.StatusCritical, "critical", true},
	"crit":      {primitives.StatusCritical, "critical", true},
	"debug":     {primitives.StatusDebug, "debug", false},
	"dbg":       {primitives.StatusDebug, "debug", false},
	"notice":    {primitives.StatusGeneric, "cyan", false},
	"noti":      {primitives.StatusGeneric, "cyan", false},
	"info":      {primitives.StatusGeneric, "info", false},
	"hint":      {primitives.StatusHint, "info", false},
	"none":      {primitives.MiscNone, "info", false},
}

// NewListItem constructs a ListItem widget.
func NewListItem(message string, level int, kind ListMarker) ListItem {
	switch kind.Kind {
	case MarkerOrdered:
		return ListItem{
			Level:   level,
			Marker:  fmt.Sprintf("%d.", kind.Index),
			Message: message,
			Token:   "gray",
			Kind:    kind,
		}
	case MarkerStatus:
		spec, ok := statusSpecs[strings.ToLower(strings.TrimSpace(kind.StatusKind))]
		if !ok {
			spec = statusSpec{symbol: primitives.StatusGeneric, token: "gray", isError: false}
		}
		return ListItem{
			Level:    level,
			Marker:   spec.symbol,
			Message:  message,
			Token:    spec.token,
			ToStderr: spec.isError,
			Kind:     kind,
		}
	default:
		targetLevel := level
		if kind.Nested {
			targetLevel++
		}
		marker := kind.Custom
		if marker == "" {
			marker = primitives.BulletForLevel(targetLevel)
		}
		return ListItem{
			Level:   targetLevel,
			Marker:  marker,
			Message: message,
			Token:   "gray",
			Kind:    kind,
		}
	}
}

// Render emits the ListItem to the given Reporter.
func (li ListItem) Render(r Reporter) {
	if r.IsJSON() {
		switch li.Kind.Kind {
		case MarkerStatus:
			r.EmitEvent("status", map[string]any{
				"kind":    strings.ToLower(strings.TrimSpace(li.Kind.StatusKind)),
				"message": li.Message,
				"level":   li.Level,
				"stderr":  li.ToStderr,
				"stream":  streamName(li.ToStderr),
			})
		case MarkerOrdered:
			r.EmitEvent("item", map[string]any{
				"message": li.Message,
				"level":   li.Level,
				"index":   li.Kind.Index,
				"symbol":  li.Marker,
			})
		default:
			origLevel := li.Level
			if li.Kind.Nested && origLevel > 0 {
				origLevel--
			}
			r.EmitEvent("item", map[string]any{
				"message": li.Message,
				"level":   origLevel,
				"nested":  li.Kind.Nested,
				"symbol":  li.Marker,
			})
		}
		return
	}

	if li.Marker == "" {
		formatted := primitives.RepeatSpaces(li.Level*2) + " " + li.Message
		writeStream(r, li.ToStderr, formatted)
		return
	}

	markerSpan := primitives.NewSpan(li.Marker, primitives.SpanToken, li.Token)
	markerSpan.Style.Cell.Bold = true
	msgSpan := primitives.NewSpan(" "+li.Message, primitives.SpanToken, li.Token)

	rendered := primitives.NewLine(primitives.LineSource{
		Spans: []primitives.Span{markerSpan, msgSpan},
		Theme: r.Theme(),
	}, primitives.LineStyle{
		Indent: li.Level,
	}).Render(r.Theme(), r.IsRich())

	writeStream(r, li.ToStderr, rendered)
}

func streamName(toStderr bool) string {
	if toStderr {
		return "stderr"
	}
	return "stdout"
}

func writeStream(r Reporter, toStderr bool, line string) {
	if toStderr {
		r.WriteStderr(line)
		return
	}
	r.WriteStdout(line)
}
