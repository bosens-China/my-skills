package audit

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestParseConfigRequiresTarget(t *testing.T) {
	t.Parallel()

	if _, err := ParseConfig(nil); err == nil {
		t.Fatal("expected target required error")
	}
}

func TestParseConfigReadsFlags(t *testing.T) {
	t.Parallel()

	config, err := ParseConfig([]string{
		"--threshold", "128",
		"--include", "src/**/*.go",
		"--include", "apps/**/*.{ts,tsx}",
		"--exclude", "dist/",
		"--exclude", "*.snap",
	})
	if err != nil {
		t.Fatalf("ParseConfig returned error: %v", err)
	}

	if config.Threshold != 128 {
		t.Fatalf("expected threshold 128, got %d", config.Threshold)
	}

	if config.Format != FormatMarkdown {
		t.Fatalf("expected default format markdown, got %q", config.Format)
	}

	wantInclude := []string{"src/**/*.go", "apps/**/*.{ts,tsx}"}
	if !reflect.DeepEqual(config.Include, wantInclude) {
		t.Fatalf("unexpected include patterns: %#v", config.Include)
	}

	wantExclude := []string{"dist/", "*.snap"}
	if !reflect.DeepEqual(config.Exclude, wantExclude) {
		t.Fatalf("unexpected exclude patterns: %#v", config.Exclude)
	}
}

func TestParseConfigReadsPathsExtAndEqualsSyntax(t *testing.T) {
	t.Parallel()

	config, err := ParseConfig([]string{
		"src/",
		"./apps",
		"--ext=ts,.TSX",
		"-x", "vue",
		"--threshold=300",
		"--fail",
		"--format=github",
		"--root=repo",
	})
	if err != nil {
		t.Fatalf("ParseConfig returned error: %v", err)
	}

	wantPaths := []string{"src", "apps"}
	if !reflect.DeepEqual(config.Paths, wantPaths) {
		t.Fatalf("unexpected paths: %#v", config.Paths)
	}

	wantExt := []string{"ts", "tsx", "vue"}
	if !reflect.DeepEqual(config.Ext, wantExt) {
		t.Fatalf("unexpected ext: %#v", config.Ext)
	}

	if config.Threshold != 300 || !config.Fail || config.Format != FormatGitHub || config.Root != "repo" {
		t.Fatalf("unexpected config fields: %+v", config)
	}
}

func TestParseConfigReadsJSON(t *testing.T) {
	t.Parallel()

	config, err := ParseConfig([]string{
		"--json", `{"threshold":256,"include":["internal/**/*.go"],"exclude":["vendor/"]}`,
	})
	if err != nil {
		t.Fatalf("ParseConfig returned error: %v", err)
	}

	if config.Threshold != 256 {
		t.Fatalf("expected threshold 256, got %d", config.Threshold)
	}

	wantInclude := []string{"internal/**/*.go"}
	if !reflect.DeepEqual(config.Include, wantInclude) {
		t.Fatalf("unexpected include patterns: %#v", config.Include)
	}

	wantExclude := []string{"vendor/"}
	if !reflect.DeepEqual(config.Exclude, wantExclude) {
		t.Fatalf("unexpected exclude patterns: %#v", config.Exclude)
	}
}

func TestParseConfigRejectsInvalidJSONThreshold(t *testing.T) {
	t.Parallel()

	for _, raw := range []string{
		`{"threshold":0,"include":["src/**/*.ts"]}`,
		`{"threshold":-10,"include":["src/**/*.ts"]}`,
	} {
		if _, err := ParseConfig([]string{"--json", raw}); err == nil {
			t.Fatalf("expected error for invalid threshold in %s", raw)
		}
	}
}

func TestParseConfigLoadsFileAndAppliesCLIOverrides(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	cfgFile := filepath.Join(dir, ".line-audit.json")
	content := `{
		"threshold": 400,
		"paths": ["src", "apps"],
		"ext": ["ts", "tsx"],
		"exclude": ["dist/"]
	}`
	if err := os.WriteFile(cfgFile, []byte(content), 0o644); err != nil {
		t.Fatalf("write config file: %v", err)
	}

	config, err := ParseConfigWithCwd([]string{
		"--config", ".line-audit.json",
		"src/auth",
		"--exclude", "*.test.ts",
		"--fail",
	}, dir)
	if err != nil {
		t.Fatalf("ParseConfigWithCwd returned error: %v", err)
	}

	if !reflect.DeepEqual(config.Paths, []string{"src/auth"}) {
		t.Fatalf("expected CLI path override, got %#v", config.Paths)
	}
	if !reflect.DeepEqual(config.Ext, []string{"ts", "tsx"}) {
		t.Fatalf("expected config ext preserved, got %#v", config.Ext)
	}
	if !reflect.DeepEqual(config.Exclude, []string{"dist/", "*.test.ts"}) {
		t.Fatalf("expected exclude appended, got %#v", config.Exclude)
	}
	if !config.Fail || config.Threshold != 400 {
		t.Fatalf("unexpected config: %+v", config)
	}
}

func TestParseConfigIncludeOverridesConfigPathsAndExt(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	cfgFile := filepath.Join(dir, ".line-audit.json")
	content := `{
		"threshold": 400,
		"paths": ["src", "apps"],
		"ext": ["ts", "tsx"],
		"exclude": ["dist/"]
	}`
	if err := os.WriteFile(cfgFile, []byte(content), 0o644); err != nil {
		t.Fatalf("write config file: %v", err)
	}

	// Overriding with --include alone clears config paths and stale config ext.
	cfgIncludeOnly, err := ParseConfigWithCwd([]string{
		"--config", ".line-audit.json",
		"--include", "packages/**/*.go",
	}, dir)
	if err != nil {
		t.Fatalf("ParseConfigWithCwd returned error: %v", err)
	}
	if len(cfgIncludeOnly.Paths) != 0 {
		t.Fatalf("expected config paths cleared, got %#v", cfgIncludeOnly.Paths)
	}
	if len(cfgIncludeOnly.Ext) != 0 {
		t.Fatalf("expected config ext cleared, got %#v", cfgIncludeOnly.Ext)
	}
	if !reflect.DeepEqual(cfgIncludeOnly.Include, []string{"packages/**/*.go"}) {
		t.Fatalf("unexpected include: %#v", cfgIncludeOnly.Include)
	}

	// Overriding with --include and --ext keeps the explicit CLI --ext.
	cfgIncludeExt, err := ParseConfigWithCwd([]string{
		"--config", ".line-audit.json",
		"--include", "packages/**",
		"--ext", "go",
	}, dir)
	if err != nil {
		t.Fatalf("ParseConfigWithCwd returned error: %v", err)
	}
	if len(cfgIncludeExt.Paths) != 0 {
		t.Fatalf("expected config paths cleared, got %#v", cfgIncludeExt.Paths)
	}
	if !reflect.DeepEqual(cfgIncludeExt.Ext, []string{"go"}) {
		t.Fatalf("expected explicit CLI ext [go], got %#v", cfgIncludeExt.Ext)
	}
}

func TestParseConfigPreservesExcludeBackslashEscapes(t *testing.T) {
	t.Parallel()

	config, err := ParseConfig([]string{
		"src",
		"--exclude", `\!important.ts`,
		"--exclude", `\#notes.md`,
	})
	if err != nil {
		t.Fatalf("ParseConfig returned error: %v", err)
	}

	wantExclude := []string{`\!important.ts`, `\#notes.md`}
	if !reflect.DeepEqual(config.Exclude, wantExclude) {
		t.Fatalf("expected exclude escapes preserved %#v, got %#v", wantExclude, config.Exclude)
	}
}

func TestParseConfigRejectsInvalidInputs(t *testing.T) {
	t.Parallel()

	cases := [][]string{
		{"--include", "src/**["},
		{"src", "--format", "xml"},
		{"src", "--ext", "ts/tsx"},
		{"../outside", "--ext", "ts"},
		{"C:src", "--ext", "ts"},
		{`C:\src`, "--ext", "ts"},
		{"/etc/passwd", "--ext", "ts"},
	}

	for _, args := range cases {
		if _, err := ParseConfig(args); err == nil {
			t.Fatalf("expected error for args %#v", args)
		}
	}
}

func TestParseConfigShowsHelp(t *testing.T) {
	t.Parallel()

	_, err := ParseConfig([]string{"--help"})
	if !errors.Is(err, errHelp) {
		t.Fatalf("expected help error, got %v", err)
	}
}
