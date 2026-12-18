/**
 * @file colorscheme.go
 * @brief Dynamic FHS and XDG colorscheme discovery for .colors and .colorscheme files.
 *
 * SPDX-FileCopyrightText: 2026 Christian Tosta
 * SPDX-License-Identifier: Apache-2.0
 */

package kuatiar

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// ValidateSchemeName rejects empty names and path traversal sequences (CWE-22).
func ValidateSchemeName(name string) error {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return fmt.Errorf("theme name cannot be empty")
	}
	if strings.ContainsAny(trimmed, `/\`) || strings.Contains(trimmed, "..") {
		return fmt.Errorf("invalid theme name %q: path traversal not allowed", name)
	}
	return nil
}

// ThemeCachePath returns the path to the CLI-compiled theme cache (~/.config/kuatiar/themerc).
func ThemeCachePath() string {
	cfgHome := resolveXDGConfigHome()
	if cfgHome == "" {
		return ""
	}
	return filepath.Join(cfgHome, "kuatiar", "themerc")
}

// SchemeSearchDirs returns ordered XDG and FHS directories searched for theme files.
func SchemeSearchDirs() []string {
	var dirs []string
	seen := make(map[string]bool)
	addDir := func(p string) {
		if p == "" {
			return
		}
		clean := filepath.Clean(p)
		if !seen[clean] {
			seen[clean] = true
			dirs = append(dirs, clean)
		}
	}

	if cfgHome := resolveXDGConfigHome(); cfgHome != "" {
		addDir(filepath.Join(cfgHome, "kuatiar", "themes"))
	}

	if dataHome := resolveXDGDataHome(); dataHome != "" {
		addDir(filepath.Join(dataHome, "kuatiar", "themes"))
		addDir(filepath.Join(dataHome, "color-schemes"))
		addDir(filepath.Join(dataHome, "konsole"))
	}

	sysconfDir := strings.TrimSpace(os.Getenv("KUATIAR_SYSCONFDIR"))
	if sysconfDir == "" && runtime.GOOS != "windows" {
		sysconfDir = filepath.Join(string(os.PathSeparator), "etc")
	}
	if sysconfDir != "" {
		addDir(filepath.Join(sysconfDir, "kuatiar", "themes"))
	}

	for _, base := range resolveDataRoots() {
		addDir(filepath.Join(base, "kuatiar", "themes"))
		addDir(filepath.Join(base, "color-schemes"))
		addDir(filepath.Join(base, "konsole"))
	}

	return dirs
}

// ResolveSchemeFile locates a named .colors or .colorscheme file across XDG/FHS directories.
func ResolveSchemeFile(name string) (string, error) {
	if err := ValidateSchemeName(name); err != nil {
		return "", err
	}

	var candidates []string
	lower := strings.ToLower(name)
	if strings.HasSuffix(lower, ".colors") || strings.HasSuffix(lower, ".colorscheme") {
		candidates = []string{name}
	} else {
		titled := capitalizeSchemeStem(name)
		candidates = []string{
			name + ".colors",
			name + ".colorscheme",
		}
		if titled != name {
			candidates = append(candidates, titled+".colors", titled+".colorscheme")
		}
	}

	for _, dir := range SchemeSearchDirs() {
		for _, file := range candidates {
			fullPath := filepath.Join(dir, file)
			if info, err := os.Stat(fullPath); err == nil && !info.IsDir() {
				return fullPath, nil
			}
		}
	}

	return "", fmt.Errorf("colorscheme %q not found in XDG/FHS search paths", name)
}

func resolveXDGConfigHome() string {
	if env := strings.TrimSpace(os.Getenv("XDG_CONFIG_HOME")); env != "" {
		return env
	}
	if dir, err := os.UserConfigDir(); err == nil && dir != "" {
		return dir
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return filepath.Join(home, ".config")
	}
	return ""
}

func resolveXDGDataHome() string {
	if env := strings.TrimSpace(os.Getenv("XDG_DATA_HOME")); env != "" {
		return env
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return filepath.Join(home, ".local", "share")
	}
	return ""
}

func resolveDataRoots() []string {
	var roots []string

	if prefix := strings.TrimSpace(os.Getenv("KUATIAR_PREFIX")); prefix != "" {
		roots = append(roots, filepath.Join(prefix, "share"))
	} else if exe, err := os.Executable(); err == nil {
		binDir := filepath.Dir(exe)
		if filepath.Base(binDir) == "bin" {
			roots = append(roots, filepath.Join(filepath.Dir(binDir), "share"))
		}
	}

	if xdgData := strings.TrimSpace(os.Getenv("XDG_DATA_DIRS")); xdgData != "" {
		for _, entry := range filepath.SplitList(xdgData) {
			if trimmed := strings.TrimSpace(entry); trimmed != "" {
				roots = append(roots, trimmed)
			}
		}
	} else if runtime.GOOS != "windows" {
		roots = append(roots,
			filepath.Join(string(os.PathSeparator), "usr", "local", "share"),
			filepath.Join(string(os.PathSeparator), "usr", "share"),
		)
	}

	return roots
}

func capitalizeSchemeStem(name string) string {
	parts := strings.FieldsFunc(name, func(r rune) bool {
		return r == '-' || r == '_' || r == ' '
	})
	for i, part := range parts {
		if len(part) > 0 {
			parts[i] = strings.ToUpper(part[:1]) + strings.ToLower(part[1:])
		}
	}
	return strings.Join(parts, "")
}
