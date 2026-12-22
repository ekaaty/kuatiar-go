# `.agents/project.md` — Project-Specific Governance & Architecture

> Keep this file concise and focused on repository-specific details not covered in [`AGENTS.md`](../AGENTS.md) or [`.agents/index.md`](index.md).

---

## 1. Project Identity
- **Project Name:** `kuatiar-go`
- **Module Path:** `github.com/ekaaty/kuatiar-go`
- **Primary Language(s) & Toolchain:** Go 1.23+ (`go.mod`, standard `go` toolchain)
- **Copyright Holder:** `2026 Christian Tosta`
- **SPDX License Identifier:** `Apache-2.0` (code/configs) & `CC-BY-4.0` (documentation)
- **Target Platforms:** Cross-platform (Linux / macOS / Headless CI environments)

---

## 2. Domain Architecture & Directory Layout
- **Core Purpose:** Semantic CLI rendering engine and terminal interface abstractor made primarily for Ekaaty applications, providing bottom-up grid primitives, reporter-agnostic widgets, `stdout`/`stderr` status routing, KDE/Konsole `.colors`/`.colorscheme` theme support (`~/.config/kuatiar/themerc`), and versioned JSONL streaming (`kuatiar.v1`).
- **Key Modules & Files:**
  - `kuatiar.go` — Public package facade re-exporting atomic primitives and widgets via Go type aliases
  - `internal/primitives/` — Reporter-agnostic terminal grid model with decoupled style descriptors:
    - `cell.go` (`Cell`, `CellStyle`) — Atomic terminal cell and SGR/OSC 8/WCAG 2.1 contrast style descriptor
    - `span.go` (`Span`, `SpanStyle`, `SpanRole`) — Inline styled text molecule (`Plain`, `Bold`, `Italic`, `Code`, `Kbd`, `Mark`, `Link`, `Token`)
    - `line.go` (`Line`, `LineStyle`, `LineSource`, `TextAlign`) — Horizontal cell sequence with alignment, indentation, and ANSI-safe rendering
    - `surface.go` (`Surface`, `SurfaceStyle`, `SurfaceSource`), `ansi.go`, `symbols.go` — Two-dimensional padded container with background tinting and left accent bar
  - `internal/widgets/` — Composed widgets implementing `Widget`:
    - `rule.go` (`Rule`), `title.go` (`Title`, `TitleOptions`), `listitem.go` (`ListItem`, `ListMarker`), `list.go` (`List`, `ListKind`)
    - `pill.go` (`Pill`), `flux.go` (`Flux`), `bar.go` (`Bar`, `BarOptions`, `BarDirection`, `BarStyle`), `progress.go` (`Progress`, `ProgressOptions`, `PercentPlacement`)
    - `textbox.go` (`TextBox`, `TextBoxOptions`), `blockquote.go` (`Blockquote`), `codebox.go` (`CodeBox`, `CodeBoxOptions`), `alert.go` (`Alert`, `AlertKind`)
    - `table.go` (`Table`, `TableData`, `TableStyleConfig`), `json_dump.go` (`JsonDump`)
  - `internal/core/` — Core engine, theme system, style parser, and protocol transport:
    - `reporter.go` (`ConsoleReporter`, `Reporter`, `Widget`), `options.go` (`ReporterOption`, `With*`, `TitleOptions`)
    - `defaults.go` (`DefaultPalette`, `StyleDefaults`), `style.go` (`ParseStyleExpr`, `ContrastForeground`, `StripANSI`, `VisibleWidth`, `WrapVisible`)
    - `theme.go` (`Theme`, `TintColor`, `TintBackground`, `SaveToThemerc`), `colorscheme.go` (`ListSchemes`, `ResolveSchemeFile`, `SchemeSearchDirs`)
    - `protocol.go` (`OutputMode`), `symbols.go` (structural glyphs, alert icons, and status markers)
  - `examples/showcase/main.go` — Server telemetry, disk I/O, systemd units, and container status dashboard (`--plain`, `--json`)
  - `cmd/testrunner/main.go` — Semantic Go test runner formatted using `kuatiar-go`
  - `tests/kuatiar_test.go` — Autonomous black-box headless unit test suite (`package kuatiar_test`)

---

## 3. Threat Model & Directory Permissions
- **Privilege Boundary:** Runs strictly as an unprivileged library inside the caller's process space; performs no privilege escalation, network I/O, or subprocess execution.
- **Critical Security Invariants:**
  - Never execute user-supplied strings or theme values in a shell (CWE-78).
  - Prevent path traversal (`..`, `/`, `\`) when resolving theme names (`ValidateSchemeName` / `ResolveSchemeFile`) and bound input sizes to `MaxThemeBytes` (64 KiB) when parsing untrusted INI files using a fail-closed posture on malformed syntax or invalid tokens (CWE-22, CWE-400).
  - Ensure zero telemetry and avoid logging or leaking sensitive caller payloads across `stdout`/`stderr` streams.
- **Path Modification Rules:**
  - **Safe to edit on request:** `*.go`, `internal/`, `tests/`, `examples/`, `cmd/`, `docs/`
  - **Restricted (requires explicit maintainer approval):** `.github/workflows/`, `go.mod`, `go.sum`, `REUSE.toml`, `LICENSES/`

---

## 4. Active Roadmap & Known Constraints
- **Current Focus / Milestones:** `v0.9.89 atomic primitives & widget parity with kuatiar (Rust) and kuatiar-py`
- **Architectural Constraints / Non-Goals:**
  - **Constructor & Composition Discipline:** Adhere to [`.agents/best-practices.md`](best-practices.md) — use parameterized `New...(source, style)` constructors, `Change(...)` mutators, and keep `internal/primitives/` independent of `Reporter`.
  - **Graceful Degradation:** Must function cleanly when `WithRich(false)`, `KUATIAR_OUTPUT=plain`, or `NO_COLOR=1` is set or in non-TTY headless environments, falling back to plain-text output without ANSI escape sequences.
  - **Zero-Config Breeze Fallback & Cache Priority:** Must work out-of-the-box without external files via `BuiltinDefaultTheme()`, while prioritizing `KUATIAR_THEME` and `~/.config/kuatiar/themerc`.
  - **Library Scope:** Must remain a pure presentation/UI abstraction layer without embedding application-specific business logic or CLI flag parsing inside the root package.

---

## 5. Project-Specific Verification Commands
Run these commands to validate changes before opening a PR to `devel`:
- **Format Check:** `test -z "$(gofmt -s -l .)"`
- **Static Analysis:** `go vet ./...`
- **Test Suite:** `go test -race -v ./...`
- **License Audit:** `reuse lint`
- **Visual / Headless Smoke Check:** `go run ./examples/showcase --plain`
