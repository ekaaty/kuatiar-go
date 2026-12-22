/**
 * @file json_dump.go
 * @brief Syntax-highlighted pretty JSON widget (JsonDump).
 *
 * SPDX-FileCopyrightText: 2026 Christian Tosta
 * SPDX-License-Identifier: Apache-2.0
 */

package widgets

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

const maxJSONDumpBytes int = 1 << 20

var jsonTokenRegex = regexp.MustCompile(`("(\\u[a-zA-Z0-9]{4}|\\[^u]|[^\\"])*"(\s*:)?|\b(true|false|null)\b|-?\d+(?:\.\d*)?(?:[eE][+\-]?\d+)?)`)

// JsonDump renders structured data as pretty-printed, syntax-highlighted JSON.
type JsonDump struct {
	Payload any
}

// NewJsonDump constructs a JsonDump widget.
func NewJsonDump(payload any) JsonDump {
	return JsonDump{Payload: payload}
}

// TryRender serializes and renders the JSON payload, returning any marshaling or size error.
func (jd JsonDump) TryRender(r Reporter) error {
	if r.IsJSON() {
		r.EmitEvent("json", map[string]any{
			"data": jd.Payload,
		})
		return nil
	}

	raw, err := json.MarshalIndent(jd.Payload, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal JSON payload: %w", err)
	}
	if len(raw) > maxJSONDumpBytes {
		return fmt.Errorf("JSON payload exceeds maximum dump size of %d bytes", maxJSONDumpBytes)
	}

	content := string(raw)
	if r.IsRich() {
		content = highlightJSONTokens(r, content)
	}

	for _, line := range strings.Split(content, "\n") {
		r.WriteStdout("    " + line)
	}
	return nil
}

// Render implements Widget for JsonDump.
func (jd JsonDump) Render(r Reporter) {
	_ = jd.TryRender(r)
}

func highlightJSONTokens(r Reporter, rawJSON string) string {
	return jsonTokenRegex.ReplaceAllStringFunc(rawJSON, func(match string) string {
		if strings.HasPrefix(match, `"`) {
			if strings.HasSuffix(match, ":") {
				key := strings.TrimSuffix(match, ":")
				return r.Bold(key, "info") + ":"
			}
			return r.Color(match, "success")
		}
		if match == "true" || match == "false" {
			return r.Color(match, "title_0")
		}
		if match == "null" {
			return r.Color(match, "gray")
		}
		return r.Color(match, "warning")
	})
}
