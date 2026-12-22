/**
 * @file protocol.go
 * @brief Output mode resolution (auto, rich, plain, json) and kuatiar.v1 JSONL streaming.
 *
 * SPDX-FileCopyrightText: 2026 Christian Tosta
 * SPDX-License-Identifier: Apache-2.0
 */

package core

import (
	"encoding/json"
	"os"
	"strings"

	"golang.org/x/term"
)

// ProtocolVersion identifies the structured JSONL event schema.
const ProtocolVersion string = "kuatiar.v1"

// ProtocolSchemaVersion is the numeric JSONL envelope version matching Rust PROTOCOL_VERSION.
const ProtocolSchemaVersion uint8 = 1

// OutputMode defines how ConsoleReporter formats and emits output.
type OutputMode string

const (
	OutputAuto  OutputMode = "auto"
	OutputRich  OutputMode = "rich"
	OutputPlain OutputMode = "plain"
	OutputJSON  OutputMode = "json"
)

// ParseOutputMode normalizes a string mode identifier, defaulting to OutputAuto.
func ParseOutputMode(raw string) OutputMode {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "rich", "ansi":
		return OutputRich
	case "plain", "text":
		return OutputPlain
	case "json", "jsonl", "gui":
		return OutputJSON
	default:
		return OutputAuto
	}
}

// ResolveOutputMode determines the effective OutputMode from explicit settings,
// KUATIAR_OUTPUT, NO_COLOR, and stdout TTY status.
func ResolveOutputMode(configured OutputMode, stdout any) OutputMode {
	mode := configured
	if mode == "" || mode == OutputAuto {
		if envOut := strings.TrimSpace(os.Getenv("KUATIAR_OUTPUT")); envOut != "" {
			mode = ParseOutputMode(envOut)
		}
	}

	if mode == OutputJSON || mode == OutputPlain {
		return mode
	}

	if _, hasNoColor := os.LookupEnv("NO_COLOR"); hasNoColor {
		return OutputPlain
	}

	if mode == OutputRich {
		return OutputRich
	}

	if f, ok := stdout.(*os.File); ok {
		if term.IsTerminal(int(f.Fd())) {
			return OutputRich
		}
	}
	return OutputPlain
}

// EmitEvent serializes a structured kuatiar.v1 JSONL payload to stdout or stderr.
func (r *ConsoleReporter) EmitEvent(event string, payload map[string]any) {
	record := make(map[string]any, len(payload)+3)
	record["version"] = ProtocolSchemaVersion
	record["protocol"] = ProtocolVersion
	record["event"] = event
	for k, v := range payload {
		record[k] = v
	}
	encoded, err := json.Marshal(record)
	if err != nil {
		return
	}
	if stream, ok := payload["stream"].(string); ok && stream == "stderr" {
		r.WriteStderr(string(encoded))
		return
	}
	r.WriteStdout(string(encoded))
}
