package audit

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/bmatcuk/doublestar/v4"
	"github.com/git-pkgs/gitignore"
)

type pathMatcher struct {
	paths      []string
	hasPaths   bool
	exts       map[string]struct{}
	hasExt     bool
	include    []string
	hasInclude bool
	ignore     *gitignore.Matcher
}

func newPathMatcher(root string, config Config) (*pathMatcher, error) {
	matcher := gitignore.NewFromDirectory(root)

	if len(config.Exclude) > 0 {
		matcher.AddPatterns([]byte(strings.Join(config.Exclude, "\n")), "")
	}

	if matcherErrs := matcher.Errors(); len(matcherErrs) > 0 {
		return nil, fmt.Errorf("load ignore patterns: %w", matcherErrs[0])
	}

	extSet := make(map[string]struct{}, len(config.Ext))
	for _, ext := range config.Ext {
		extSet[ext] = struct{}{}
	}

	return &pathMatcher{
		paths:      append([]string(nil), config.Paths...),
		hasPaths:   len(config.Paths) > 0,
		exts:       extSet,
		hasExt:     len(extSet) > 0,
		include:    append([]string(nil), config.Include...),
		hasInclude: len(config.Include) > 0,
		ignore:     matcher,
	}, nil
}

func (m *pathMatcher) shouldSkip(relPath string, isDir bool) bool {
	if relPath == "" {
		return false
	}

	slashPath := filepath.ToSlash(relPath)
	if isDir && (slashPath == ".git" || strings.HasSuffix(slashPath, "/.git")) {
		return true
	}

	if m.ignore.MatchPath(slashPath, isDir) {
		return true
	}

	// Prune directories outside target paths when no advanced include globs are set.
	if isDir && m.hasPaths && !m.hasInclude {
		if !m.dirCanMatchTargetPaths(slashPath) {
			return true
		}
	}

	return false
}

func (m *pathMatcher) dirCanMatchTargetPaths(dirPath string) bool {
	for _, target := range m.paths {
		if target == "." {
			return true
		}
		if dirPath == target || strings.HasPrefix(dirPath, target+"/") || strings.HasPrefix(target, dirPath+"/") {
			return true
		}
	}
	return false
}

func (m *pathMatcher) shouldAudit(relPath string) (bool, error) {
	slashPath := filepath.ToSlash(relPath)

	if !m.matchesExtension(slashPath) {
		return false, nil
	}

	if m.hasInclude {
		for _, pattern := range m.include {
			matched, err := doublestar.Match(pattern, slashPath)
			if err != nil {
				return false, fmt.Errorf("match include pattern %q: %w", pattern, err)
			}

			if matched {
				return true, nil
			}
		}
	}

	if m.hasPaths {
		return m.matchesTargetPaths(slashPath), nil
	}

	return !m.hasInclude && m.hasExt, nil
}

func (m *pathMatcher) matchesTargetPaths(slashPath string) bool {
	if !m.hasPaths {
		return true
	}

	for _, target := range m.paths {
		if target == "." {
			return true
		}
		if slashPath == target || strings.HasPrefix(slashPath, target+"/") {
			return true
		}
	}

	return false
}

func (m *pathMatcher) matchesExtension(slashPath string) bool {
	if !m.hasExt {
		return true
	}

	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(slashPath), "."))
	_, ok := m.exts[ext]
	return ok
}
