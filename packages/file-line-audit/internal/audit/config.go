package audit

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/bmatcuk/doublestar/v4"
)

const (
	DefaultThreshold = 400

	FormatMarkdown = "markdown"
	FormatJSON     = "json"
	FormatGitHub   = "github"
)

type Config struct {
	Threshold int      `json:"threshold"`
	Paths     []string `json:"paths,omitempty"`
	Ext       []string `json:"ext,omitempty"`
	Include   []string `json:"include,omitempty"`
	Exclude   []string `json:"exclude,omitempty"`
	Format    string   `json:"format,omitempty"`
	Fail      bool     `json:"fail,omitempty"`
	Root      string   `json:"root,omitempty"`
}

type configPatch struct {
	Threshold *int     `json:"threshold"`
	Paths     []string `json:"paths"`
	Ext       []string `json:"ext"`
	Include   []string `json:"include"`
	Exclude   []string `json:"exclude"`
	Format    *string  `json:"format"`
	Fail      *bool    `json:"fail"`
	Root      *string  `json:"root"`

	hasPaths   bool
	hasExt     bool
	hasInclude bool
}

func ParseConfig(args []string) (Config, error) {
	return ParseConfigWithCwd(args, ".")
}

func ParseConfigWithCwd(args []string, cwd string) (Config, error) {
	if cwd == "" {
		cwd = "."
	}

	var configPath string
	var inlineJSON string
	var cliPatch configPatch

	afterDoubleDash := false
	for index := 0; index < len(args); index++ {
		arg := args[index]

		if afterDoubleDash {
			cliPatch.Paths = append(cliPatch.Paths, arg)
			cliPatch.hasPaths = true
			continue
		}

		if arg == "--" {
			afterDoubleDash = true
			continue
		}

		if !strings.HasPrefix(arg, "-") || arg == "-" {
			cliPatch.Paths = append(cliPatch.Paths, arg)
			cliPatch.hasPaths = true
			continue
		}

		flagName, inlineVal, hasInlineVal := strings.Cut(arg, "=")
		nextValue := func(errMsg string) (string, error) {
			if hasInlineVal {
				return inlineVal, nil
			}
			if index+1 >= len(args) {
				return "", errors.New(errMsg)
			}
			index++
			return args[index], nil
		}

		switch flagName {
		case "--help", "-h":
			return Config{}, errHelp
		case "--config", "-c":
			val, err := nextValue("--config requires a file path")
			if err != nil {
				return Config{}, err
			}
			configPath = val
		case "--json", "-j":
			val, err := nextValue("--json requires a JSON object")
			if err != nil {
				return Config{}, err
			}
			inlineJSON = val
		case "--threshold", "-t":
			val, err := nextValue("--threshold requires a positive integer")
			if err != nil {
				return Config{}, err
			}
			threshold, err := strconv.Atoi(val)
			if err != nil || threshold <= 0 {
				return Config{}, errors.New("--threshold requires a positive integer")
			}
			cliPatch.Threshold = &threshold
		case "--ext", "-x":
			val, err := nextValue("--ext requires one or more file extensions")
			if err != nil {
				return Config{}, err
			}
			cliPatch.Ext = append(cliPatch.Ext, splitExtensions(val)...)
			cliPatch.hasExt = true
		case "--include", "-i":
			val, err := nextValue("--include requires a glob pattern")
			if err != nil {
				return Config{}, err
			}
			cliPatch.Include = append(cliPatch.Include, val)
			cliPatch.hasInclude = true
		case "--exclude", "-e":
			val, err := nextValue("--exclude requires a glob pattern")
			if err != nil {
				return Config{}, err
			}
			cliPatch.Exclude = append(cliPatch.Exclude, val)
		case "--format":
			val, err := nextValue("--format requires one of: markdown, json, github")
			if err != nil {
				return Config{}, err
			}
			cliPatch.Format = &val
		case "--fail":
			failVal := true
			if hasInlineVal {
				parsed, err := strconv.ParseBool(inlineVal)
				if err != nil {
					return Config{}, fmt.Errorf("invalid --fail value %q", inlineVal)
				}
				failVal = parsed
			}
			cliPatch.Fail = &failVal
		case "--root", "-r":
			val, err := nextValue("--root requires a directory path")
			if err != nil {
				return Config{}, err
			}
			cliPatch.Root = &val
		default:
			return Config{}, fmt.Errorf("unknown argument %q", arg)
		}
	}

	config := Config{
		Threshold: DefaultThreshold,
		Format:    FormatMarkdown,
	}

	if configPath != "" {
		resolvedConfigPath := configPath
		if !filepath.IsAbs(resolvedConfigPath) {
			resolvedConfigPath = filepath.Join(cwd, resolvedConfigPath)
		}
		data, err := os.ReadFile(resolvedConfigPath)
		if err != nil {
			return Config{}, fmt.Errorf("read --config %q: %w", configPath, err)
		}
		filePatch, err := unmarshalPatch(data)
		if err != nil {
			return Config{}, fmt.Errorf("parse --config %q: %w", configPath, err)
		}
		applyPatch(&config, filePatch, false)
	}

	if inlineJSON != "" {
		jsonPatch, err := unmarshalPatch([]byte(inlineJSON))
		if err != nil {
			return Config{}, fmt.Errorf("parse --json: %w", err)
		}
		applyPatch(&config, jsonPatch, true)
	}

	applyPatch(&config, cliPatch, true)

	if err := normalizeAndValidateConfig(&config); err != nil {
		return Config{}, err
	}

	return config, nil
}

func unmarshalPatch(data []byte) (configPatch, error) {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return configPatch{}, err
	}

	var patch configPatch
	if err := json.Unmarshal(data, &patch); err != nil {
		return configPatch{}, err
	}

	_, patch.hasPaths = raw["paths"]
	_, patch.hasExt = raw["ext"]
	_, patch.hasInclude = raw["include"]

	if patch.hasExt {
		expanded := make([]string, 0, len(patch.Ext))
		for _, item := range patch.Ext {
			expanded = append(expanded, splitExtensions(item)...)
		}
		patch.Ext = expanded
	}

	return patch, nil
}

func applyPatch(config *Config, patch configPatch, isOverride bool) {
	if patch.Threshold != nil {
		config.Threshold = *patch.Threshold
	}
	if patch.Format != nil {
		config.Format = *patch.Format
	}
	if patch.Fail != nil {
		config.Fail = *patch.Fail
	}
	if patch.Root != nil {
		config.Root = *patch.Root
	}

	if patch.hasPaths && patch.hasInclude {
		config.Paths = append([]string(nil), patch.Paths...)
		config.Include = append([]string(nil), patch.Include...)
	} else if patch.hasPaths {
		config.Paths = append([]string(nil), patch.Paths...)
		if isOverride {
			config.Include = nil
		}
	} else if patch.hasInclude {
		config.Include = append([]string(nil), patch.Include...)
		if isOverride {
			config.Paths = nil
			if !patch.hasExt {
				config.Ext = nil
			}
		}
	}

	if patch.hasExt {
		config.Ext = append([]string(nil), patch.Ext...)
	}

	if len(patch.Exclude) > 0 {
		config.Exclude = append(config.Exclude, patch.Exclude...)
	}
}

func normalizeAndValidateConfig(config *Config) error {
	if config.Threshold <= 0 {
		return errors.New("--threshold requires a positive integer")
	}

	config.Format = strings.ToLower(strings.TrimSpace(config.Format))
	if config.Format == "" {
		config.Format = FormatMarkdown
	}
	switch config.Format {
	case FormatMarkdown, FormatJSON, FormatGitHub:
	default:
		return fmt.Errorf("invalid --format %q (expected markdown, json, or github)", config.Format)
	}

	config.Root = strings.TrimSpace(config.Root)

	paths, err := normalizeTargetPaths(config.Paths)
	if err != nil {
		return err
	}
	config.Paths = paths

	exts, err := normalizeExtensions(config.Ext)
	if err != nil {
		return err
	}
	config.Ext = exts

	config.Include = normalizeIncludePatterns(config.Include)
	config.Exclude = normalizeExcludePatterns(config.Exclude)

	if len(config.Paths) == 0 && len(config.Ext) == 0 && len(config.Include) == 0 {
		return errors.New("specify at least one path, --ext, or --include pattern")
	}

	for _, pattern := range config.Include {
		if !doublestar.ValidatePattern(pattern) {
			return fmt.Errorf("invalid include pattern %q", pattern)
		}
	}

	return nil
}

var errHelp = errors.New("help requested")

func HelpText() string {
	return strings.TrimSpace(`
File Line Audit

Usage:
  line-audit [paths...] [options]
  line-audit --include <glob> [--include <glob> ...] [options]

Options:
  -x, --ext <exts>        Filter by file extension, comma-separated or repeatable (e.g. ts,tsx)
  -i, --include <glob>    Advanced include glob pattern (repeatable)
  -e, --exclude <glob>    Extra exclude rule in .gitignore syntax (repeatable, appended)
  -t, --threshold <n>     Minimum line count to report (default: 400)
      --fail              Exit with code 2 when any file meets or exceeds the threshold
      --format <type>     Output format: markdown (default), json, github
  -r, --root <dir>        Repository root directory (default: current directory)
  -c, --config <file>     Load config from a JSON file (CLI flags override)
  -j, --json <object>     Inline JSON config: {"threshold":400,"paths":[],"ext":[],"include":[],"exclude":[]}
  -h, --help              Show this help message

Exit Codes:
  0  Success (no oversized files, or --fail not set)
  1  Invalid arguments, config error, or runtime failure
  2  Oversized files found with --fail enabled

Examples:
  line-audit src apps --ext ts,tsx
  line-audit src --ext ts,tsx --threshold 400 --fail --format github
  line-audit --config .line-audit.json --fail
  line-audit --include "packages/*/src/**/*.{ts,tsx}" --exclude "dist/"
`)
}

func splitExtensions(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func normalizeExtensions(exts []string) ([]string, error) {
	seen := make(map[string]struct{}, len(exts))
	normalized := make([]string, 0, len(exts))
	for _, raw := range exts {
		cleaned := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(raw), "."))
		if cleaned == "" {
			continue
		}
		if strings.ContainsAny(cleaned, `/\*?[]{} `) {
			return nil, fmt.Errorf("invalid extension %q", raw)
		}
		if _, ok := seen[cleaned]; ok {
			continue
		}
		seen[cleaned] = struct{}{}
		normalized = append(normalized, cleaned)
	}
	return normalized, nil
}

func normalizeTargetPaths(paths []string) ([]string, error) {
	seen := make(map[string]struct{}, len(paths))
	normalized := make([]string, 0, len(paths))
	for _, raw := range paths {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}
		slashed := filepath.ToSlash(trimmed)
		if filepath.IsAbs(trimmed) || filepath.VolumeName(trimmed) != "" || hasWindowsDrivePrefix(trimmed) || strings.HasPrefix(slashed, "/") {
			return nil, fmt.Errorf("target path %q must be relative to repository root (use --root for repository path)", raw)
		}
		cleaned := filepath.ToSlash(filepath.Clean(slashed))
		if cleaned == ".." || strings.HasPrefix(cleaned, "../") {
			return nil, fmt.Errorf("target path %q escapes repository root", raw)
		}
		if _, ok := seen[cleaned]; ok {
			continue
		}
		seen[cleaned] = struct{}{}
		normalized = append(normalized, cleaned)
	}
	return normalized, nil
}

func hasWindowsDrivePrefix(path string) bool {
	if len(path) < 2 || path[1] != ':' {
		return false
	}
	drive := path[0]
	return (drive >= 'a' && drive <= 'z') || (drive >= 'A' && drive <= 'Z')
}

func normalizeIncludePatterns(patterns []string) []string {
	normalized := make([]string, 0, len(patterns))
	for _, pattern := range patterns {
		trimmed := strings.TrimSpace(pattern)
		if trimmed == "" {
			continue
		}

		normalized = append(normalized, filepath.ToSlash(trimmed))
	}

	return normalized
}

func normalizeExcludePatterns(patterns []string) []string {
	normalized := make([]string, 0, len(patterns))
	for _, pattern := range patterns {
		trimmed := strings.TrimSpace(pattern)
		if trimmed == "" {
			continue
		}

		normalized = append(normalized, trimmed)
	}

	return normalized
}
