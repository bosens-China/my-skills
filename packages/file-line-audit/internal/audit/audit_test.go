package audit

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestAuditRespectsGitIgnoreIncludeAndExclude(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	mustWriteFile(t, filepath.Join(root, ".gitignore"), "apps/site/ignored.py\nnode_modules/\n")
	mustWriteFile(t, filepath.Join(root, "src", "keep.ts"), "1\n2\n3\n4\n5\n")
	mustWriteFile(t, filepath.Join(root, "src", "binary.ts"), string([]byte{0, 1, 2, 3}))
	mustWriteFile(t, filepath.Join(root, "src", "note.md"), "1\n2\n3\n4\n5\n6\n")
	mustWriteFile(t, filepath.Join(root, "packages", "pkg", ".gitignore"), "vendor/\n")
	mustWriteFile(t, filepath.Join(root, "packages", "pkg", "index.js"), "1\n2\n3\n4\n5\n6\n")
	mustWriteFile(t, filepath.Join(root, "packages", "pkg", "vendor", "generated.js"), "1\n2\n3\n4\n5\n6\n7\n")
	mustWriteFile(t, filepath.Join(root, "apps", "site", "page.py"), "1\n2\n3\n4\n5\n6\n7\n")
	mustWriteFile(t, filepath.Join(root, "apps", "site", "ignored.py"), "1\n2\n3\n4\n5\n6\n7\n8\n")
	mustWriteFile(t, filepath.Join(root, "apps", "site", "generated", "report.py"), "1\n2\n3\n4\n5\n6\n7\n8\n9\n")
	mustWriteFile(t, filepath.Join(root, "node_modules", "lib", "index.js"), "1\n2\n3\n4\n5\n6\n")

	config := Config{
		Threshold: 5,
		Include: []string{
			"src/**/*.{ts,py}",
			"packages/**/*.{js,ts}",
			"apps/**/*.{py,ts}",
		},
		Exclude: []string{
			"apps/site/generated/",
			"*.snap",
		},
	}

	stats, err := Audit(root, config)
	if err != nil {
		t.Fatalf("Audit returned error: %v", err)
	}

	report := BuildReport(config, stats)
	if !strings.Contains(report, "- apps/site/page.py 7") {
		t.Fatalf("report missing apps/site/page.py: %s", report)
	}

	if !strings.Contains(report, "- packages/pkg/index.js 6") {
		t.Fatalf("report missing packages/pkg/index.js: %s", report)
	}

	if !strings.Contains(report, "- src/keep.ts 5") {
		t.Fatalf("report missing src/keep.ts: %s", report)
	}

	for _, unwanted := range []string{
		"src/binary.ts",
		"src/note.md",
		"packages/pkg/vendor/generated.js",
		"apps/site/ignored.py",
		"apps/site/generated/report.py",
		"node_modules/lib/index.js",
	} {
		if strings.Contains(report, unwanted) {
			t.Fatalf("report should not contain %q: %s", unwanted, report)
		}
	}
}

func TestRunUsesCLIArgs(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	mustWriteFile(t, filepath.Join(root, "src", "app.py"), "1\n2\n3\n4\n")
	mustWriteFile(t, filepath.Join(root, "src", "generated", "skip.py"), "1\n2\n3\n4\n5\n")

	result, err := Run(Options{
		Args: []string{
			"--threshold", "3",
			"--include", "src/**/*.py",
			"--exclude", "src/generated/",
		},
		Cwd: root,
	})
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	if result.ExitCode != ExitOK {
		t.Fatalf("expected ExitOK without --fail, got %d", result.ExitCode)
	}

	if !strings.Contains(result.Output, "- src/app.py 4") {
		t.Fatalf("report missing src/app.py: %s", result.Output)
	}

	if strings.Contains(result.Output, "src/generated/skip.py") {
		t.Fatalf("report should not contain excluded file: %s", result.Output)
	}
}

func TestRunPathsExtFailAndFormats(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	mustWriteFile(t, filepath.Join(root, ".git", "HEAD.ts"), "1\n2\n3\n4\n5\n")
	mustWriteFile(t, filepath.Join(root, "src", "long.ts"), "1\n2\n3\n4") // no trailing newline -> 4 lines
	mustWriteFile(t, filepath.Join(root, "src", "comp.tsx"), "1\n2\n3\n4\n5\n")
	mustWriteFile(t, filepath.Join(root, "src", "style.css"), "1\n2\n3\n4\n5\n")
	mustWriteFile(t, filepath.Join(root, "other", "skip.ts"), "1\n2\n3\n4\n5\n")

	// 1. Directory + ext + --fail + json format
	resJSON, err := Run(Options{
		Args: []string{"src", "--ext", "ts,tsx", "--threshold", "4", "--fail", "--format", "json"},
		Cwd:  root,
	})
	if err != nil {
		t.Fatalf("Run json returned error: %v", err)
	}
	if resJSON.ExitCode != ExitThreshold {
		t.Fatalf("expected ExitThreshold (2), got %d", resJSON.ExitCode)
	}

	var parsed jsonReport
	if err := json.Unmarshal([]byte(resJSON.Output), &parsed); err != nil {
		t.Fatalf("invalid json output: %v\n%s", err, resJSON.Output)
	}
	if parsed.Count != 2 || parsed.Threshold != 4 {
		t.Fatalf("unexpected json report: %+v", parsed)
	}
	if parsed.Files[0].Path != "src/comp.tsx" || parsed.Files[0].Lines != 5 {
		t.Fatalf("unexpected first file: %+v", parsed.Files[0])
	}
	if parsed.Files[1].Path != "src/long.ts" || parsed.Files[1].Lines != 4 {
		t.Fatalf("unexpected second file (expected 4 lines without trailing newline): %+v", parsed.Files[1])
	}

	// 2. GitHub annotation format
	resGH, err := Run(Options{
		Args: []string{"src/long.ts", "--threshold", "4", "--fail", "--format", "github"},
		Cwd:  root,
	})
	if err != nil {
		t.Fatalf("Run github returned error: %v", err)
	}
	if resGH.ExitCode != ExitThreshold {
		t.Fatalf("expected ExitThreshold (2), got %d", resGH.ExitCode)
	}
	wantGH := "::error file=src/long.ts,line=1::src/long.ts has 4 lines (threshold: 4)"
	if resGH.Output != wantGH {
		t.Fatalf("expected %q, got %q", wantGH, resGH.Output)
	}

	// 3. Clean run with --fail returns ExitOK and empty github output
	resClean, err := Run(Options{
		Args: []string{"src", "--ext", "ts,tsx", "--threshold", "10", "--fail", "--format", "github"},
		Cwd:  root,
	})
	if err != nil {
		t.Fatalf("Run clean returned error: %v", err)
	}
	if resClean.ExitCode != ExitOK || resClean.Output != "" {
		t.Fatalf("expected ExitOK and empty output, got code=%d out=%q", resClean.ExitCode, resClean.Output)
	}
}

func TestRunSupportsRootAndErrorsOnMissingPath(t *testing.T) {
	t.Parallel()

	parent := t.TempDir()
	repo := filepath.Join(parent, "repo")
	mustWriteFile(t, filepath.Join(repo, "src", "index.ts"), "1\n2\n3\n")

	res, err := Run(Options{
		Args: []string{"--root", "repo", "src", "--ext", "ts", "--threshold", "3"},
		Cwd:  parent,
	})
	if err != nil {
		t.Fatalf("Run with --root returned error: %v", err)
	}
	if !strings.Contains(res.Output, "- src/index.ts 3") {
		t.Fatalf("expected src/index.ts in output: %s", res.Output)
	}

	if _, err := Run(Options{
		Args: []string{"--root", "repo", "nonexistent", "--ext", "ts"},
		Cwd:  parent,
	}); err == nil {
		t.Fatal("expected error for nonexistent target path")
	}
}

func TestRunIncludeWithExtFiltersScope(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	mustWriteFile(t, filepath.Join(root, "packages", "a", "keep.ts"), "1\n2\n3\n4\n")
	mustWriteFile(t, filepath.Join(root, "packages", "a", "skip.js"), "1\n2\n3\n4\n5\n")
	mustWriteFile(t, filepath.Join(root, "other", "outside.ts"), "1\n2\n3\n4\n5\n")

	res, err := Run(Options{
		Args: []string{"--include", "packages/**", "--ext", "ts", "--threshold", "3"},
		Cwd:  root,
	})
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	if len(res.Stats) != 1 || res.Stats[0].Path != "packages/a/keep.ts" {
		t.Fatalf("expected only packages/a/keep.ts, got %+v", res.Stats)
	}
}

func TestRunConfigIncludeOverrideDoesNotWidenScan(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	mustWriteFile(t, filepath.Join(root, ".line-audit.json"), `{
		"threshold": 3,
		"paths": ["src"],
		"ext": ["ts"]
	}`)
	mustWriteFile(t, filepath.Join(root, "src", "app.ts"), "1\n2\n3\n4\n")
	mustWriteFile(t, filepath.Join(root, "other", "other.ts"), "1\n2\n3\n4\n")
	mustWriteFile(t, filepath.Join(root, "packages", "tool", "main.go"), "1\n2\n3\n4\n")

	res, err := Run(Options{
		Args: []string{"--config", ".line-audit.json", "--include", "packages/**/*.go"},
		Cwd:  root,
	})
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	if len(res.Stats) != 1 || res.Stats[0].Path != "packages/tool/main.go" {
		t.Fatalf("expected only packages/tool/main.go, got %+v", res.Stats)
	}
}

func TestFormatReportGitHubEscapesSpecialChars(t *testing.T) {
	t.Parallel()

	stat := FileStat{
		Path:  "src/a,b:c%d\n::warning::injected\r.ts",
		Lines: 450,
	}
	out, err := FormatReport(Config{Threshold: 400, Format: FormatGitHub}, []FileStat{stat})
	if err != nil {
		t.Fatalf("FormatReport returned error: %v", err)
	}

	want := "::error file=src/a%2Cb%3Ac%25d%0A%3A%3Awarning%3A%3Ainjected%0D.ts,line=1::src/a,b:c%25d%0A::warning::injected%0D.ts has 450 lines (threshold: 400)"
	if out != want {
		t.Fatalf("unexpected escaped github output:\nwant: %q\ngot:  %q", want, out)
	}
}

func TestAuditSkipsSymlinks(t *testing.T) {
	t.Parallel()

	if runtime.GOOS == "windows" {
		t.Skip("symlink creation requires elevated privileges on Windows")
	}

	outside := t.TempDir()
	mustWriteFile(t, filepath.Join(outside, "secret.ts"), "1\n2\n3\n4\n5\n")

	root := t.TempDir()
	mustWriteFile(t, filepath.Join(root, "src", "real.ts"), "1\n2\n3\n4\n")

	if err := os.Symlink(filepath.Join(root, "src", "missing.ts"), filepath.Join(root, "src", "broken.ts")); err != nil {
		t.Fatalf("create broken symlink: %v", err)
	}
	if err := os.Symlink(filepath.Join(outside, "secret.ts"), filepath.Join(root, "src", "file-link.ts")); err != nil {
		t.Fatalf("create file symlink: %v", err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "src", "dir-link")); err != nil {
		t.Fatalf("create dir symlink: %v", err)
	}

	stats, err := Audit(root, Config{
		Threshold: 3,
		Paths:     []string{"src"},
		Ext:       []string{"ts"},
	})
	if err != nil {
		t.Fatalf("Audit returned error on symlinks: %v", err)
	}

	if len(stats) != 1 || stats[0].Path != "src/real.ts" {
		t.Fatalf("expected only src/real.ts, got %+v", stats)
	}
}

func TestInspectReaderEdgeCases(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name       string
		content    []byte
		wantLines  int
		wantBinary bool
	}{
		{name: "empty", content: nil, wantLines: 0, wantBinary: false},
		{name: "single line no newline", content: []byte("single line"), wantLines: 1, wantBinary: false},
		{name: "two lines trailing newline", content: []byte("a\nb\n"), wantLines: 2, wantBinary: false},
		{name: "two lines no trailing newline", content: []byte("a\nb"), wantLines: 2, wantBinary: false},
		{name: "binary nul byte", content: []byte("hello\x00world\n1\n2\n"), wantLines: 0, wantBinary: true},
		{name: "binary high control ratio", content: []byte{1, 2, 3, 4, 'a', 'b'}, wantLines: 0, wantBinary: true},
		{name: "large multi-chunk text", content: []byte(strings.Repeat("line\n", 10000) + "tail"), wantLines: 10001, wantBinary: false},
	}

	for _, tc := range cases {
		for _, bufSize := range []int{7, readBufferSize} {
			lines, binary, err := inspectReader(bytes.NewReader(tc.content), make([]byte, bufSize))
			if err != nil {
				t.Fatalf("%s (buf=%d): unexpected error: %v", tc.name, bufSize, err)
			}
			if binary != tc.wantBinary {
				t.Fatalf("%s (buf=%d): expected binary=%v, got %v", tc.name, bufSize, tc.wantBinary, binary)
			}
			if lines != tc.wantLines {
				t.Fatalf("%s (buf=%d): expected lines=%d, got %d", tc.name, bufSize, tc.wantLines, lines)
			}
		}
	}
}

func mustWriteFile(t *testing.T, path string, content string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("MkdirAll returned error: %v", err)
	}

	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}
}
