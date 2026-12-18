/**
 * @file main.go
 * @brief Semantic Go test runner formatted using kuatiar-go itself.
 *
 * SPDX-FileCopyrightText: 2026 Christian Tosta
 * SPDX-License-Identifier: Apache-2.0
 */

package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/ekaaty/kuatiar-go"
)

type testEvent struct {
	Action  string  `json:"Action"`
	Package string  `json:"Package"`
	Test    string  `json:"Test"`
	Elapsed float64 `json:"Elapsed"`
	Output  string  `json:"Output"`
}

func main() {
	plain := flag.Bool("plain", false, "Disable Lip Gloss rendering for headless CI logs")
	themeName := flag.String("theme", "", "Semantic colorscheme name or file path")
	race := flag.Bool("race", true, "Enable Go data race detector")
	flag.Parse()

	var theme *kuatiar.Theme
	if *themeName != "" {
		if loaded, err := kuatiar.LoadTheme(*themeName); err == nil {
			theme = loaded
		}
	}
	if theme == nil {
		theme = kuatiar.DefaultTheme()
	}

	opts := []kuatiar.ReporterOption{kuatiar.WithTheme(theme)}
	if *plain {
		opts = append(opts, kuatiar.WithRich(false))
	}
	ui := kuatiar.NewConsoleReporter(opts...)

	ui.Title("Kuatiar Go Test Suite", 0)

	args := []string{"test", "-json"}
	if *race {
		args = append(args, "-race")
	}
	args = append(args, "./...")

	cmd := exec.Command("go", args...)
	var stderrBuf bytes.Buffer
	cmd.Stderr = &stderrBuf

	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		ui.Status("critical", fmt.Sprintf("Failed to attach stdout pipe: %v", err), 1)
		os.Exit(1)
	}

	if err := cmd.Start(); err != nil {
		ui.Status("critical", fmt.Sprintf("Failed to start go test: %v", err), 1)
		os.Exit(1)
	}

	var passed, failed, skipped int
	var totalElapsed float64
	announcedPkgs := make(map[string]bool)
	testOutputs := make(map[string][]string)

	ensurePkgHeader := func(pkg string) {
		if pkg != "" && !announcedPkgs[pkg] {
			announcedPkgs[pkg] = true
			ui.Title(pkg, 1)
		}
	}

	scanner := bufio.NewScanner(stdoutPipe)
	for scanner.Scan() {
		var ev testEvent
		if err := json.Unmarshal(scanner.Bytes(), &ev); err != nil {
			continue
		}

		key := ev.Package + "::" + ev.Test
		switch ev.Action {
		case "output":
			if ev.Test != "" && !strings.HasPrefix(ev.Output, "=== RUN") && !strings.HasPrefix(ev.Output, "--- ") {
				testOutputs[key] = append(testOutputs[key], strings.TrimRight(ev.Output, "\r\n"))
			}
		case "pass":
			if ev.Test != "" {
				ensurePkgHeader(ev.Package)
				passed++
				ui.Status("success", fmt.Sprintf("%s (%.2fs)", ev.Test, ev.Elapsed), 2)
			} else {
				totalElapsed += ev.Elapsed
			}
		case "fail":
			if ev.Test != "" {
				ensurePkgHeader(ev.Package)
				failed++
				ui.Status("error", fmt.Sprintf("%s (%.2fs)", ev.Test, ev.Elapsed), 2)
				for _, line := range testOutputs[key] {
					ui.Item(line, 3, false, "")
				}
			} else {
				totalElapsed += ev.Elapsed
			}
		case "skip":
			if ev.Test != "" {
				ensurePkgHeader(ev.Package)
				skipped++
				ui.Status("warning", fmt.Sprintf("%s [SKIPPED]", ev.Test), 2)
			}
		}
	}

	runErr := cmd.Wait()
	if stderrBuf.Len() > 0 {
		ui.Title("Compiler / Standard Error Output", 1)
		for _, line := range strings.Split(strings.TrimSpace(stderrBuf.String()), "\n") {
			ui.Status("error", line, 2)
		}
	}

	ui.Table(kuatiar.TableData{
		Title:   "Test Execution Summary",
		Headers: []string{"Metric", "Result"},
		Rows: [][]string{
			{"Passed", fmt.Sprintf("%d", passed)},
			{"Failed", fmt.Sprintf("%d", failed)},
			{"Skipped", fmt.Sprintf("%d", skipped)},
			{"Duration", fmt.Sprintf("%.2fs", totalElapsed)},
		},
	})

	if runErr != nil || failed > 0 {
		os.Exit(1)
	}
}
