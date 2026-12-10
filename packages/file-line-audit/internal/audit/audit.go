package audit

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const (
	ExitOK        = 0
	ExitError     = 1
	ExitThreshold = 2

	binarySampleLimit = 8000
	readBufferSize    = 32 * 1024
)

var (
	githubPropertyReplacer = strings.NewReplacer(
		"%", "%25",
		"\r", "%0D",
		"\n", "%0A",
		":", "%3A",
		",", "%2C",
	)
	githubDataReplacer = strings.NewReplacer(
		"%", "%25",
		"\r", "%0D",
		"\n", "%0A",
	)
)

type Options struct {
	Args []string
	Cwd  string
}

type FileStat struct {
	Path  string `json:"path"`
	Lines int    `json:"lines"`
}

type Result struct {
	Output   string
	ExitCode int
	Stats    []FileStat
}

type jsonReport struct {
	Threshold int        `json:"threshold"`
	Count     int        `json:"count"`
	Files     []FileStat `json:"files"`
}

func Run(options Options) (Result, error) {
	cwd := options.Cwd
	if cwd == "" {
		cwd = "."
	}

	config, err := ParseConfigWithCwd(options.Args, cwd)
	if errors.Is(err, errHelp) {
		return Result{
			Output:   HelpText(),
			ExitCode: ExitOK,
		}, nil
	}
	if err != nil {
		return Result{ExitCode: ExitError}, err
	}

	root := cwd
	if config.Root != "" {
		if filepath.IsAbs(config.Root) {
			root = config.Root
		} else {
			root = filepath.Join(cwd, config.Root)
		}
	}

	stats, err := Audit(root, config)
	if err != nil {
		return Result{ExitCode: ExitError}, err
	}

	output, err := FormatReport(config, stats)
	if err != nil {
		return Result{ExitCode: ExitError}, err
	}

	exitCode := ExitOK
	if config.Fail && len(stats) > 0 {
		exitCode = ExitThreshold
	}

	return Result{
		Output:   output,
		ExitCode: exitCode,
		Stats:    stats,
	}, nil
}

func Audit(root string, config Config) ([]FileStat, error) {
	if err := validateTargetsExist(root, config.Paths); err != nil {
		return nil, err
	}

	matcher, err := newPathMatcher(root, config)
	if err != nil {
		return nil, err
	}

	stats := make([]FileStat, 0)
	readBuf := make([]byte, readBufferSize)
	err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		if path == root {
			return nil
		}

		relPath, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}

		relPath = filepath.ToSlash(relPath)
		if matcher.shouldSkip(relPath, entry.IsDir()) {
			if entry.IsDir() {
				return fs.SkipDir
			}

			return nil
		}

		if entry.IsDir() {
			return nil
		}

		if !entry.Type().IsRegular() {
			return nil
		}

		shouldAudit, err := matcher.shouldAudit(relPath)
		if err != nil {
			return err
		}

		if !shouldAudit {
			return nil
		}

		lines, binary, err := inspectFile(path, readBuf)
		if err != nil {
			return fmt.Errorf("read file %q: %w", relPath, err)
		}

		if binary {
			return nil
		}

		if lines < config.Threshold {
			return nil
		}

		stats = append(stats, FileStat{
			Path:  relPath,
			Lines: lines,
		})

		return nil
	})
	if err != nil {
		return nil, err
	}

	sort.Slice(stats, func(i, j int) bool {
		if stats[i].Lines == stats[j].Lines {
			return stats[i].Path < stats[j].Path
		}

		return stats[i].Lines > stats[j].Lines
	})

	return stats, nil
}

func validateTargetsExist(root string, paths []string) error {
	for _, target := range paths {
		if target == "." {
			continue
		}
		fullPath := filepath.Join(root, filepath.FromSlash(target))
		if _, err := os.Stat(fullPath); err != nil {
			if errors.Is(err, os.ErrNotExist) {
				return fmt.Errorf("target path %q does not exist", target)
			}
			return fmt.Errorf("stat target path %q: %w", target, err)
		}
	}
	return nil
}

func FormatReport(config Config, stats []FileStat) (string, error) {
	switch config.Format {
	case "", FormatMarkdown:
		return BuildReport(config, stats), nil
	case FormatJSON:
		files := stats
		if files == nil {
			files = []FileStat{}
		}
		payload, err := json.MarshalIndent(jsonReport{
			Threshold: config.Threshold,
			Count:     len(files),
			Files:     files,
		}, "", "  ")
		if err != nil {
			return "", fmt.Errorf("marshal json report: %w", err)
		}
		return string(payload), nil
	case FormatGitHub:
		if len(stats) == 0 {
			return "", nil
		}
		lines := make([]string, 0, len(stats))
		for _, stat := range stats {
			fileProp := escapeGitHubProperty(stat.Path)
			message := escapeGitHubData(fmt.Sprintf(
				"%s has %d lines (threshold: %d)",
				stat.Path, stat.Lines, config.Threshold,
			))
			lines = append(lines, fmt.Sprintf(
				"::error file=%s,line=1::%s",
				fileProp, message,
			))
		}
		return strings.Join(lines, "\n"), nil
	default:
		return "", fmt.Errorf("unsupported format %q", config.Format)
	}
}

func BuildReport(config Config, stats []FileStat) string {
	lines := []string{
		"# File Line Audit",
		"",
		fmt.Sprintf("## Files Over Threshold (>= %d lines)", config.Threshold),
		"",
	}

	if len(stats) == 0 {
		lines = append(lines, "- none")
		return strings.Join(lines, "\n")
	}

	for _, stat := range stats {
		lines = append(lines, fmt.Sprintf("- %s %d", stat.Path, stat.Lines))
	}

	return strings.Join(lines, "\n")
}

func escapeGitHubProperty(value string) string {
	return githubPropertyReplacer.Replace(value)
}

func escapeGitHubData(value string) string {
	return githubDataReplacer.Replace(value)
}

func inspectFile(path string, buf []byte) (int, bool, error) {
	file, err := os.Open(path)
	if err != nil {
		return 0, false, err
	}
	defer file.Close()

	return inspectReader(file, buf)
}

func inspectReader(r io.Reader, buf []byte) (int, bool, error) {
	if len(buf) == 0 {
		buf = make([]byte, readBufferSize)
	}

	lines := 0
	totalBytes := int64(0)
	var lastByte byte

	sampleRead := 0
	suspicious := 0
	sampleChecked := false

	for {
		n, err := r.Read(buf)
		if n > 0 {
			chunk := buf[:n]

			if !sampleChecked {
				remaining := binarySampleLimit - sampleRead
				take := len(chunk)
				if take > remaining {
					take = remaining
				}
				for _, value := range chunk[:take] {
					if value == 0 {
						return 0, true, nil
					}
					isControl := (value >= 1 && value <= 8) || value == 11 || value == 12 || (value >= 14 && value <= 31)
					if isControl {
						suspicious++
					}
				}
				sampleRead += take
				if sampleRead >= binarySampleLimit {
					sampleChecked = true
					if float64(suspicious)/float64(sampleRead) > 0.3 {
						return 0, true, nil
					}
				}
			}

			lines += bytes.Count(chunk, []byte{'\n'})
			totalBytes += int64(n)
			lastByte = chunk[n-1]
		}

		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return 0, false, err
		}
	}

	if !sampleChecked && sampleRead > 0 && float64(suspicious)/float64(sampleRead) > 0.3 {
		return 0, true, nil
	}

	if totalBytes > 0 && lastByte != '\n' {
		lines++
	}

	return lines, false, nil
}
