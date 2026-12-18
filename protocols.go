/**
 * @file protocol.go
 * @brief Output mode resolution (auto, rich, plain, json) and kuatiar.v1 JSONL streaming.
 *
 * SPDX-FileCopyrightText: 2026 Christian Tosta
 * SPDX-License-Identifier: Apache-2.0
 */

package kuatiar

import (
	"encoding/json"
	"os"
	"strings"

	"golang.org/x/term"
)

// ProtocolVersion identifies the structured JSONL event schema.
const ProtocolVersion string = "kuatiar.v1"

// OutputMode defines how ConsoleReporter formats and emits output.
type OutputMode string

const (
	OutputAuto  OutputMode = "auto"
	OutputRich  OutputMode = "rich"
	OutputPlain OutputMode = "plain"
	OutputJSON  OutputMode = "json"
)

// ProtocolEnvelope represents a single JSONL record emitted in OutputJSON mode.
type ProtocolEnvelope struct {
	Protocol string `json:"protocol"`
	Event    string `json:"event"`
	Level    int    `json:"level,omitempty"`
	Status   string `json:"status,omitempty"`
	Text     string `json:"text,omitempty"`
	Symbol   string `json:"symbol,omitempty"`
	Stream   string `json:"stream,omitempty"`
	Data     any    `json:"data,omitempty"`
}

// ParseOutputMode normalizes a string mode identifier, defaulting to OutputAuto.
func ParseOutputMode(raw string) OutputMode {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "rich":
		return OutputRich
	case "plain":
		return OutputPlain
	case "json":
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

func (r *ConsoleReporter) emitJSON(env ProtocolEnvelope) {
	env.Protocol = ProtocolVersion
	encoded, err := json.Marshal(env)
	if err != nil {
		return
	}
	if env.Stream == "stderr" {
		r.WriteStderr(string(encoded))
		return
	}
	r.WriteStdout(string(encoded))
}
