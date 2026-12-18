# `.agents/project.md` — Project-Specific Governance & Architecture

> Keep this file concise and focused on repository-specific details not covered in [`AGENTS.md`](../AGENTS.md) or [`.agents/index.md`](index.md).

---

## 1. Project Identity
- **Project Name:** `kuatiar-go`
- **Module Path:** `gh-golang/ekaaty/kuatiar-go`
- **Primary Language(s) & Toolchain:** Go 1.23+ (`go.mod`, standard `go` toolchain)
- **Copyright Holder:** `2026 Christian Tosta`
- **SPDX License Identifier:** `Apache-2.0` (code/configs) & `CC-BY-4.0` (documentation)
- **Target Platforms:** Cross-platform (Linux / macOS / Headless CI environments)

---

## 2. Domain Architecture & Directory Layout
- **Core Purpose:** Semantic CLI rendering engine and terminal interface abstractor made primarily for Ekaaty applications, providing structured hierarchy formatting, `stdout`/`stderr` status routing, KDE/Konsole `.colors`/`.colorscheme` theme support (`~/.config/kuatiar/themerc`), and versioned JSONL streaming (`kuatiar.v1`).
- **Key Modules & Files:**
  - `reporter.go` — Core `ConsoleReporter` rendering engine, functional options, status routing (`info`, `notice`, `hint`, `success`, `warning`, `error`, `critical`, `debug`), and TTY/headless fallback
  - `defaults.go` — Built-in Breeze fallback palette (`DefaultPalette`), typographic modifiers (`StyleDefaults`), and KDE color key mappings
  - `style.go` — Terminal color/modifier expression parser (`ParseStyleExpr`) and WCAG luminance contrast helper (`ContrastForeground`)
  - `theme.go` — Native INI theme parser (`.colors`, `.colorscheme`, `themerc`), `KUATIAR_THEME` resolver, and Lip Gloss style adapter
  - `colorscheme.go` — Dynamic FHS and XDG theme discovery (`XDG_CONFIG_HOME`, `XDG_DATA_HOME`, `XDG_DATA_DIRS`, `KUATIAR_SYSCONFDIR`, `KUATIAR_PREFIX`)
  - `protocol.go` — `OutputMode` resolution (`auto`, `rich`, `plain`, `json`), `KUATIAR_OUTPUT`/`NO_COLOR` handling, and `kuatiar.v1` JSONL envelope
  - `symbols.go` — Isolated structural glyphs, horizontal line characters, and status markers (including `StatusHint = "⟡"`)
  - `table.go` — Dynamic N-column table renderer (`TableData`, `TableStyleConfig`)
  - `widgets.go` — Specialized visual components (two-line WCAG `FluxDiagram` and syntax-highlighted `JSONDump`)
  - `examples/showcase/main.go` — Interactive, `--plain`, and `--json` visual demonstration binary
  - `tests/kuatiar_test.go` — Autonomous black-box headless unit test suite (`package kuatiar_test`)
- **State & Configuration Paths:**
  - **System-wide themes (resolved dynamically):** `$KUATIAR_SYSCONFDIR/kuatiar/themes/`, `$KUATIAR_PREFIX/share/{kuatiar/themes,color-schemes,konsole}/`, and `$XDG_DATA_DIRS/{kuatiar/themes,color-schemes,konsole}/`
  - **User themes & compiled cache:** `~/.config/kuatiar/themes/`, `~/.local/share/{color-schemes,konsole}/`, and `~/.config/kuatiar/themerc`

---

## 3. Threat Model & Directory Permissions
- **Privilege Boundary:** Runs strictly as an unprivileged library inside the caller's process space; performs no privilege escalation, network I/O, or subprocess execution.
- **Critical Security Invariants:**
  - Never execute user-supplied strings or theme values in a shell (CWE-78).
  - Prevent path traversal (`..`, `/`, `\`) when resolving theme names (`ValidateSchemeName` / `ResolveSchemeFile`) and bound input sizes to `MaxThemeBytes` (64 KiB) when parsing untrusted INI files using a fail-closed posture on malformed syntax or invalid tokens (CWE-22, CWE-400).
  - Ensure zero telemetry and avoid logging or leaking sensitive caller payloads across `stdout`/`stderr` streams.
- **Path Modification Rules:**
  - **Safe to edit on request:** `*.go`, `tests/`, `examples/`, `docs/`
  - **Restricted (requires explicit maintainer approval):** `.github/workflows/`, `go.mod`, `go.sum`, `REUSE.toml`, `LICENSES/`

---

## 4. Active Roadmap & Known Constraints
- **Current Focus / Milestones:** `v0.9.87 release parity with kuatiar (Rust) and kuatiar-py`
- **Architectural Constraints / Non-Goals:**
  - **Graceful Degradation:** Must function cleanly when `WithRich(false)`, `KUATIAR_OUTPUT=plain`, or `NO_COLOR=1` is set or in non-TTY headless environments, falling back to plain-text output without ANSI escape sequences.
  - **Zero-Config Breeze Fallback & Cache Priority:** Must work out-of-the-box without external files via `BuiltinDefaultTheme()`, while prioritizing `~/.config/kuatiar/themerc` and `KUATIAR_THEME`.
  - **Library Scope:** Must remain a pure presentation/UI abstraction layer without embedding application-specific business logic or CLI flag parsing inside the root package.

---

## 5. Project-Specific Verification Commands
Run these commands to validate changes before opening a PR to `devel`:
- **Format Check:** `test -z "$(gofmt -s -l .)"`
- **Static Analysis:** `go vet ./...`
- **Test Suite:** `go test -race -v ./...`
- **License Audit:** `reuse lint`
- **Visual / Headless Smoke Check:** `go run ./examples/showcase --plain`
