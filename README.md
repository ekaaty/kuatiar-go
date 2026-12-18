# Kuatiar Go

Semantic CLI rendering engine and terminal interface abstractor for native Go applications.

## Features

- **Structured Hierarchy:** Multi-level section headers (`Title`), dynamic terminal-width horizontal rules (`Line`), and level-aware progression bullets (`Item`).
- **Semantic Status Engine:** Standardized status markers (`info`, `notice`, `hint`, `success`, `warning`, `error`, `critical`, `debug`) with automatic `stdout`/`stderr` stream routing.
- **Native KDE & Konsole Theme System:** Built-in Breeze fallback palette with zero-dependency INI parsing for KDE `.colors`, Konsole `.colorscheme`, and compiled `themerc` caches (`~/.config/kuatiar/themerc`).
- **Rich, Plain & JSONL Output Modes:** Renders TrueColor terminal layouts via Lip Gloss, degrades cleanly to ASCII plain text in non-TTY/headless environments (or when `NO_COLOR` is set), and streams versioned JSONL events (`kuatiar.v1`) for automation.
- **Rich Terminal Widgets:** Built-in N-column summary tables (`Table`), two-line workflow pipelines with WCAG contrast badges (`FluxDiagram`), and syntax-highlighted JSON output (`JSONDump`).

## Installation

Add `kuatiar-go` to your Go module:

```bash
go get github.com/ekaaty/kuatiar-go@latest
```

## Development Setup

This project targets **Go 1.23+** and uses standard Go toolchain commands alongside [**REUSE**](https://reuse.software) for license compliance.

### 1. Clone and Download Dependencies

```bash
git clone https://github.com/ekaaty/kuatiar-go.git
cd kuatiar-go
go mod tidy
```

### 2. Run Quality Checks and Showcase

```bash
# Run headless unit tests (standard Go runner)
go test -race -v ./...

# Run tests formatted with Kuatiar's semantic reporter (add --plain for CI)
go run ./cmd/testrunner

# Check formatting and static analysis
test -z "\$(gofmt -s -l .)"
go vet ./...

# Audit REUSE & SPDX license compliance
reuse lint

# Run the visual showcase (supports --plain and --json)
go run ./examples/showcase
```

## Quick Start

```go
package main

import "https://github.com"

func main() {
	theme, err := kuatiar.LoadTheme("BreezeDark")
	if err != nil {
		theme = kuatiar.DefaultTheme()
	}

	ui := kuatiar.NewConsoleReporter(kuatiar.WithTheme(theme))
	ui.Title("System Check", 0)
	ui.Status("info", "Loading configuration...", 1)
	ui.Status("hint", "Hint: Set KUATIAR_OUTPUT=json for structured JSONL logs.", 1)
	ui.Item("Theme engine initialized ("+theme.Name+")", 1, false, "")
	ui.Status("success", "All checks passed.", 1)

	ui.FluxDiagram([]string{"Discover", "Validate", "Build", "Publish"}, "Pipeline:")
}
```

## Configuration & Environment Variables

### Theme Resolution Priority
`kuatiar.DefaultTheme()` resolves active palettes in the following order:
1. **`KUATIAR_THEME`**: Scheme name (e.g., `BreezeDark`) or direct path to a `.colors` / `.colorscheme` file.
2. **Compiled Cache**: `~/.config/kuatiar/themerc` (`$XDG_CONFIG_HOME/kuatiar/themerc`).
3. **Discovered Default or Built-in Fallback**: Searches XDG and FHS directories (`~/.config/kuatiar/themes`, `~/.local/share/{kuatiar/themes,color-schemes,konsole}`, `$KUATIAR_SYSCONFDIR/kuatiar/themes`, `$KUATIAR_PREFIX/share/...`, `$XDG_DATA_DIRS/...`) before falling back to the in-memory Breeze palette (`BuiltinDefaultTheme()`).

### Output Mode Controls
- **`KUATIAR_OUTPUT`**: Forces rendering mode (`auto`, `rich`, `plain`, or `json`).
- **`NO_COLOR`**: When present in the environment, automatically downgrades `auto` or `rich` output to `plain` mode without ANSI escape sequences (unless `json` mode is explicitly requested).

## License

- **Source Code & Configuration:** Licensed under **Apache-2.0**. See `LICENSES/Apache-2.0.txt`.
- **Documentation:** Licensed under **CC-BY-4.0**. See `LICENSES/CC-BY-4.0.txt`.
