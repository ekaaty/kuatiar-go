/**
 * @file main.go
 * @brief Server telemetry, disk I/O, systemd units, and container status dashboard.
 *
 * SPDX-FileCopyrightText: 2026 Christian Tosta
 * SPDX-License-Identifier: Apache-2.0
 */

package main

import (
	"flag"
	"os"
	"strings"

	"github.com/ekaaty/kuatiar-go"
)

type hostSnapshot struct {
	Hostname       string     `json:"hostname"`
	OS             string     `json:"os"`
	Architecture   string     `json:"architecture"`
	Kernel         string     `json:"kernel"`
	Uptime         string     `json:"uptime"`
	Load           [3]float64 `json:"load"`
	MemoryUsedGiB  float64    `json:"memory_used_gib"`
	MemoryTotalGiB float64    `json:"memory_total_gib"`
}

func capacityBar(ui *kuatiar.ConsoleReporter, percent, width int) string {
	pct := percent
	if pct > 100 {
		pct = 100
	} else if pct < 0 {
		pct = 0
	}
	filled := (pct * width) / 100
	empty := width - filled
	if empty < 0 {
		empty = 0
	}

	token := "info"
	if pct >= 90 {
		token = "error"
	} else if pct >= 70 {
		token = "warning"
	}

	if !ui.IsRich() {
		return strings.Repeat("━", filled) + strings.Repeat("─", empty)
	}

	line := kuatiar.NewLine(kuatiar.LineSource{
		RepeatedGlyph: kuatiar.LineCharSolidStrong,
		RepeatCount:   filled,
		CellStyle:     kuatiar.NewCellStyle(token, false),
	}, kuatiar.LineStyle{})
	track := kuatiar.NewLine(kuatiar.LineSource{
		RepeatedGlyph: kuatiar.LineCharSolidThin,
		RepeatCount:   empty,
		CellStyle:     kuatiar.NewCellStyle("border", false),
	}, kuatiar.LineStyle{})
	line.Cells = append(line.Cells, track.Cells...)
	return line.Render(ui.Theme, true)
}

func kvLine(ui *kuatiar.ConsoleReporter, key string, valueSpans []kuatiar.Span) string {
	k := kuatiar.NewSpan(key+": ", kuatiar.SpanToken, "warning")
	k.Style.Cell.Bold = true

	all := make([]kuatiar.Span, 0, 1+len(valueSpans))
	all = append(all, k)
	all = append(all, valueSpans...)

	return kuatiar.NewLine(kuatiar.LineSource{
		Spans: all,
		Theme: ui.Theme,
	}, kuatiar.NewLineStyle(2, kuatiar.AlignLeft, 0, kuatiar.CellStyle{})).Render(ui.Theme, ui.IsRich())
}

func highlightContainerName(ui *kuatiar.ConsoleReporter, fullName string) string {
	parts := strings.Split(fullName, "-")
	if len(parts) == 3 {
		spans := []kuatiar.Span{
			kuatiar.NewSpan(parts[0]+"-", kuatiar.SpanPlain),
			kuatiar.NewSpan(parts[1], kuatiar.SpanToken, "warning"),
			kuatiar.NewSpan("-"+parts[2], kuatiar.SpanPlain),
		}
		return kuatiar.NewLine(kuatiar.LineSource{
			Spans: spans,
			Theme: ui.Theme,
		}, kuatiar.LineStyle{}).Render(ui.Theme, ui.IsRich())
	}
	return fullName
}

func highlightContainerStatus(ui *kuatiar.ConsoleReporter, status string) string {
	if prefix, rest, ok := strings.Cut(status, "healthy"); ok {
		spans := []kuatiar.Span{
			kuatiar.NewSpan(prefix, kuatiar.SpanPlain),
			kuatiar.NewSpan("healthy", kuatiar.SpanToken, "success"),
			kuatiar.NewSpan(rest, kuatiar.SpanPlain),
		}
		return kuatiar.NewLine(kuatiar.LineSource{
			Spans: spans,
			Theme: ui.Theme,
		}, kuatiar.LineStyle{}).Render(ui.Theme, ui.IsRich())
	}
	return status
}

func renderCronAlert(ui *kuatiar.ConsoleReporter) {
	fallbackWidth := ui.TerminalWidth(2)
	style := kuatiar.SurfaceStyle{
		PadLeft:      2,
		PadRight:     2,
		PadTop:       1,
		PadBottom:    1,
		BGToken:      "error",
		TintAlpha:    0.16,
		HasTint:      true,
		LeftBarChar:  kuatiar.BlockLeftBar,
		LeftBarToken: "error",
		Line: kuatiar.LineStyle{
			Indent: 2,
		},
	}

	headerText := "[CAUTION]"
	if ui.IsRich() {
		headerText = kuatiar.AlertCautionIcon + " CAUTION:"
	}
	header := kuatiar.NewSpan(headerText, kuatiar.SpanToken, "error")
	header.Style.Cell.Bold = true

	body := "Unit `cron.service` is in failed state. Run diagnostic commands below:"
	prefix := header.Text + " "
	innerW := style.InnerWidth(fallbackWidth)

	lines := []kuatiar.Line{{}}
	for idx, raw := range kuatiar.WrapVisible(prefix+body, innerW) {
		if idx == 0 {
			rest := strings.TrimPrefix(raw, prefix)
			spans := []kuatiar.Span{
				header,
				kuatiar.NewSpan(" "+rest, kuatiar.SpanPlain),
			}
			lines = append(lines, kuatiar.NewLine(kuatiar.LineSource{
				Spans: spans,
				Theme: ui.Theme,
			}, kuatiar.LineStyle{}))
		} else {
			lines = append(lines, kuatiar.NewLine(kuatiar.LineSource{
				Text: raw,
			}, kuatiar.LineStyle{}))
		}
	}
	lines = append(lines, kuatiar.Line{})

	surface := kuatiar.NewSurface(kuatiar.SurfaceSource{Lines: lines}, style)
	for _, rendered := range surface.Render(ui.Theme, ui.IsRich(), fallbackWidth) {
		ui.WriteStdout(rendered)
	}
}

func renderApplicationPipeline(ui *kuatiar.ConsoleReporter) {
	stages := [][2]string{
		{"Lint", "success"},
		{"Unit Tests", "success"},
		{"Security Audit", "success"},
		{"Building", "warning"},
		{"Deploy", "gray"},
	}

	isRich := ui.IsRich()
	pills := make([]string, 0, len(stages))
	for _, st := range stages {
		pills = append(pills, kuatiar.NewPill(st[0], "", st[1]).FormatInline(ui.Theme, isRich))
	}

	arrow := " " + ui.Color(kuatiar.FluxArrow, "success") + " "
	ui.Render(kuatiar.NewListItem("Application Pipeline:", 1, kuatiar.ListMarker{
		Kind:       kuatiar.MarkerStatus,
		StatusKind: "info",
	}))

	leadingNewline := ""
	if isRich {
		leadingNewline = "\n"
	}
	ui.WriteStdout(leadingNewline + "    " + strings.Join(pills, arrow) + "\n")
}

func runDashboard(mode kuatiar.OutputMode) {
	theme := kuatiar.DefaultTheme()
	opts := []kuatiar.ReporterOption{kuatiar.WithTheme(theme)}
	if mode != kuatiar.OutputAuto {
		opts = append(opts, kuatiar.WithOutputMode(mode))
	}
	ui := kuatiar.NewConsoleReporter(opts...)

	// 1. System Info
	ui.Title("System Info", 1)

	sysEntries := []struct {
		key   string
		spans []kuatiar.Span
	}{
		{"Static Hostname", []kuatiar.Span{kuatiar.NewSpan("srv-node01.example.internal", kuatiar.SpanBold)}},
		{"Operat. System", []kuatiar.Span{kuatiar.NewSpan("Debian GNU/Linux 13 (trixie)", kuatiar.SpanPlain)}},
		{"Architecture", []kuatiar.Span{kuatiar.NewSpan("x86_64", kuatiar.SpanPlain)}},
		{"Kernel", []kuatiar.Span{kuatiar.NewSpan("Linux 6.12.122+deb13-amd64", kuatiar.SpanPlain)}},
		{"Processor", []kuatiar.Span{
			kuatiar.NewSpan("AMD EPYC 7763 ", kuatiar.SpanPlain),
			kuatiar.NewSpan("(8 vCPU)", kuatiar.SpanToken, "success"),
		}},
		{"Logged User", []kuatiar.Span{
			kuatiar.NewSpan("sysadmin ", kuatiar.SpanPlain),
			kuatiar.NewSpan("pts/0", kuatiar.SpanToken, "info"),
			kuatiar.NewSpan(" 2026-12-22 08:15 ", kuatiar.SpanPlain),
			kuatiar.NewSpan("(2001:db8:85a3::8a2e:370:7334)", kuatiar.SpanToken, "muted"),
		}},
		{"Uptime", []kuatiar.Span{kuatiar.NewSpan("4 weeks, 2 days, 14 hours, 22 minutes", kuatiar.SpanPlain)}},
		{"Load", []kuatiar.Span{
			kuatiar.NewSpan("0.42", kuatiar.SpanToken, "success"),
			kuatiar.NewSpan(" (1m), ", kuatiar.SpanToken, "muted"),
			kuatiar.NewSpan("0.31", kuatiar.SpanToken, "success"),
			kuatiar.NewSpan(" (5m), ", kuatiar.SpanToken, "muted"),
			kuatiar.NewSpan("0.27", kuatiar.SpanToken, "success"),
			kuatiar.NewSpan(" (15m)", kuatiar.SpanToken, "muted"),
		}},
		{"Processes", []kuatiar.Span{
			kuatiar.NewSpan("142", kuatiar.SpanToken, "success"),
			kuatiar.NewSpan(" (root), ", kuatiar.SpanToken, "muted"),
			kuatiar.NewSpan("96", kuatiar.SpanToken, "success"),
			kuatiar.NewSpan(" (user), ", kuatiar.SpanToken, "muted"),
			kuatiar.NewSpan("238", kuatiar.SpanToken, "success"),
			kuatiar.NewSpan(" (total)", kuatiar.SpanToken, "muted"),
		}},
		{"Memory", []kuatiar.Span{
			kuatiar.NewSpan("7.4Gi", kuatiar.SpanToken, "success"),
			kuatiar.NewSpan(" used, ", kuatiar.SpanToken, "muted"),
			kuatiar.NewSpan("24Gi", kuatiar.SpanToken, "success"),
			kuatiar.NewSpan(" avail, ", kuatiar.SpanToken, "muted"),
			kuatiar.NewSpan("32Gi", kuatiar.SpanToken, "success"),
			kuatiar.NewSpan(" total", kuatiar.SpanToken, "muted"),
		}},
		{"Tuned Profile", []kuatiar.Span{kuatiar.NewSpan("throughput-performance", kuatiar.SpanToken, "info")}},
	}

	for idx, entry := range sysEntries {
		if idx == 5 {
			ui.WriteStdout("")
		}
		ui.WriteStdout(kvLine(ui, entry.key, entry.spans))
	}

	// 2. Disks Statistics
	ui.Title("Disks Statistics", 1)

	diskTableCfg := kuatiar.DefaultTableStyle()
	diskTableCfg.TitleLevel = 2

	ui.Table(kuatiar.TableData{
		Title:   "Disk Usage",
		Headers: []string{"Mount", "Capacity", "Used", "Size (Used / Total)"},
		Rows: [][]string{
			{"/", capacityBar(ui, 72, 26), ui.Bold("72%", "warning"), "36G / 50G"},
			{"/boot/efi", capacityBar(ui, 8, 26), ui.Color(" 8%", "info"), "41M / 512M"},
			{"/var/lib/docker", capacityBar(ui, 35, 26), ui.Color("35%", "info"), "175G / 500G"},
		},
	}, diskTableCfg)

	ui.Table(kuatiar.TableData{
		Title:   "Disk I/O Consume",
		Headers: []string{"Device", "tps", "kB_read/s", "kB_w+d/s", "kB_read", "kB_w+d"},
		Rows: [][]string{
			{"nvme0n1", "48.12", "1940.50", "312.40", "6128490100", "984120450"},
			{"nvme0n1p1", "0.04", "1.12", "0.05", "18420", "9420"},
			{"nvme1n1", "12.65", "420.18", "615.90", "1490231800", "2184901200"},
		},
	}, diskTableCfg)

	// 3. Services Statuses
	ui.Title("Services Statuses", 1)

	ui.Table(kuatiar.TableData{
		Title:   "Systemd Units",
		Headers: []string{"Unit", "State", "PID", "Memory", "CPU Time"},
		Rows: [][]string{
			{"docker.service", ui.Bold("active (running)", "success"), "1184", "642.0 MiB", "01:42:18"},
			{"sshd.service", ui.Bold("active (running)", "success"), "942", "12.4 MiB", "00:03:51"},
			{"wg-quick@wg0.service", ui.Bold("active (exited)", "success"), "—", "1.8 MiB", "00:00:02"},
			{"cron.service", ui.Bold("failed (exit-code)", "error"), "—", "0 B", "00:00:00"},
		},
	}, diskTableCfg)

	renderCronAlert(ui)
	ui.WriteStdout("")
	ui.CodeBox(
		"systemctl status cron.service --no-pager\njournalctl -u cron.service --since \"1 hour ago\" --no-pager",
		kuatiar.CodeBoxOptions{
			Language: "shell",
			Level:    2,
		},
	)

	// 4. Running Containers
	ui.Title("Running Containers", 1)

	rawContainers := [][4]string{
		{"selfheal-monitor-1", "f9d48b23e1d9", "infra7/selfheal:0.2", "Up 5 days (healthy)"},
		{"traefik-proxy-1", "7e2aba385823", "traefik:v2.11", "Up 5 days (healthy)"},
		{"cups-cupsd-1", "17851447edd4", "infra7/cups:latest", "Up 4 weeks (healthy)"},
		{"nextcloud-web-1", "3005e2235f06", "nginx:1.31-alpine-slim", "Up 4 weeks (healthy)"},
		{"nextcloud-cron-1", "7df596e549f2", "infra7/nextcloud:35", "Up 4 weeks (healthy)"},
		{"nextcloud-memcached-1", "9a32fe1d231c", "memcached:1.6-alpine", "Up 4 weeks (healthy)"},
		{"nextcloud-server-1", "42bbfcaa3ea8", "infra7/nextcloud:35", "Up 4 weeks (healthy)"},
		{"postgresql-server-1", "6533023de003", "infra7/postgres:16", "Up 4 weeks (healthy)"},
		{"collabora-code-1", "aef2b7ed5fee", "collabora/code", "Up 4 weeks (healthy)"},
		{"sftpgo-server-1", "b9397a7d16c4", "drakkan/sftpgo:2.7.x-alpine-slim", "Up 4 weeks (healthy)"},
	}

	containerRows := make([][]string, 0, len(rawContainers))
	for _, c := range rawContainers {
		containerRows = append(containerRows, []string{
			highlightContainerName(ui, c[0]),
			ui.Color(c[1], "debug"),
			ui.Color(c[2], "cyan"),
			highlightContainerStatus(ui, c[3]),
		})
	}

	ui.Table(kuatiar.TableData{
		Title:   "Docker Containers",
		Headers: []string{"Names", "Container ID", "Image", "Status"},
		Rows:    containerRows,
	}, diskTableCfg)

	// 5. Application Pipeline & Machine Snapshot
	ui.Title("Application Pipeline", 1)
	renderApplicationPipeline(ui)

	if err := ui.JSONDump(hostSnapshot{
		Hostname:       "srv-node01.example.internal",
		OS:             "Debian GNU/Linux 13 (trixie)",
		Architecture:   "x86_64",
		Kernel:         "Linux 6.12.122+deb13-amd64",
		Uptime:         "4w 2d 14h 22m",
		Load:           [3]float64{0.42, 0.31, 0.27},
		MemoryUsedGiB:  7.4,
		MemoryTotalGiB: 32.0,
	}); err != nil {
		os.Exit(1)
	}
	ui.WriteStdout("")
}

func main() {
	plain := flag.Bool("plain", false, "Disable ANSI rendering and preview plain-text fallback output.")
	jsonOut := flag.Bool("json", false, "Emit structured kuatiar.v1 JSONL output.")
	flag.Parse()

	mode := kuatiar.OutputAuto
	if *jsonOut {
		mode = kuatiar.OutputJSON
	} else if *plain {
		mode = kuatiar.OutputPlain
	}

	runDashboard(mode)
}
