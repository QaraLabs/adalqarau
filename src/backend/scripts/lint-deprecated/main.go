package main

import (
	"errors"
	"flag"
	"fmt"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const (
	codeStatusOk = iota
	codeStatusError
	codeStatusUnknown
)

const dateLayout = "2006-01-02"

// reDeprecated is compiled once; case-insensitive word boundary for "deprecated".
var reDeprecated = regexp.MustCompile(`(?i)\bdeprecated\b`)

func main() {
	os.Exit(Run())
}

// Run is the orchestration entrypoint kept small to satisfy gocognit.
func Run() int {
	sinceStr := parseSinceFlag()

	cutoff, err := parseCutoffDate(sinceStr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "lint-deprecated: invalid --since date: %v\n", err)
		return codeStatusUnknown
	}

	// If current time is before the cutoff, we are not enforcing yet.
	if time.Now().Before(cutoff) {
		return codeStatusOk
	}

	// Directories to skip; matched as exact relative path or as a prefix (subtrees).
	skipDirs := []string{
		".git",
		"bin",
		"vendor",
		"vendor.protogen",
		"internal/pb",
		"scripts",
		"api/swagger",
	}

	violations, err := walkAndScan(".", skipDirs, reDeprecated)
	if err != nil {
		fmt.Fprintf(os.Stderr, "lint-deprecated: walk error: %v\n", err)
		return codeStatusUnknown
	}

	if len(violations) == 0 {
		return codeStatusOk
	}

	reportViolations(os.Stderr, cutoff, violations)
	return codeStatusError
}

// parseSinceFlag reads the --since flag. Keeping this separated lowers Run's complexity.
func parseSinceFlag() string {
	var sinceStr string
	flag.StringVar(
		&sinceStr,
		"since",
		"2025-09-01",
		"date (YYYY-MM-DD) after which 'deprecated' comments should error",
	)
	flag.Parse()
	return sinceStr
}

// parseCutoffDate parses the cutoff date in local time.
func parseCutoffDate(s string) (time.Time, error) {
	if strings.TrimSpace(s) == "" {
		return time.Time{}, errors.New("empty date string")
	}
	return time.ParseInLocation(dateLayout, s, time.Local)
}

// walkAndScan traverses root, skipping configured directories, scanning *.go files for matches.
func walkAndScan(root string, skipDirs []string, re *regexp.Regexp) ([]string, error) {
	var violations []string

	err := filepath.WalkDir(root, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		if d.IsDir() {
			rel := trimDotSlash(path)
			if rel == "" {
				return nil
			}
			if shouldSkipDir(rel, skipDirs) {
				return filepath.SkipDir
			}
			return nil
		}

		// Only scan Go source files.
		if !strings.HasSuffix(path, ".go") {
			return nil
		}

		msgs, err := findDeprecatedComments(path, re)
		if err != nil {
			return fmt.Errorf("parse %s: %w", path, err)
		}
		violations = append(violations, msgs...)
		return nil
	})

	return violations, err
}

// findDeprecatedComments parses a single file with comments and returns violation messages.
func findDeprecatedComments(path string, re *regexp.Regexp) ([]string, error) {
	fset := token.NewFileSet()
	// parser.ParseComments enables capture of comment groups.
	file, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
	if err != nil {
		return nil, err
	}

	var msgs []string
	for _, cg := range file.Comments {
		for _, c := range cg.List {
			if re.MatchString(c.Text) {
				pos := fset.Position(c.Pos())
				msgs = append(
					msgs,
					fmt.Sprintf("%s:%d: 'deprecated' comment found", path, pos.Line),
				)
			}
		}
	}
	return msgs, nil
}

// reportViolations prints a clear, stable header and all messages, including the cutoff date.
func reportViolations(dst *os.File, cutoff time.Time, violations []string) {
	fmt.Fprintln(dst)
	fmt.Fprintln(dst, "Deprecated comments are not allowed after", cutoff.Format(dateLayout))
	for _, v := range violations {
		// Keep each violation on its own line. The per-line message already has file:line.
		fmt.Fprintln(dst, v, "(forbidden after", cutoff.Format(dateLayout)+")")
	}
	fmt.Fprintln(dst)
	fmt.Fprintln(dst, "Please remove or resolve the deprecated items.")
}

// shouldSkipDir returns true if rel matches any skip entry exactly or as a subtree prefix.
func shouldSkipDir(rel string, skip []string) bool {
	for _, s := range skip {
		if rel == s || strings.HasPrefix(rel, s+"/") {
			return true
		}
		// Also allow skipping by base name for common vendor/.git patterns anywhere.
		if filepath.Base(rel) == s {
			return true
		}
	}
	return false
}

// trimDotSlash normalizes "./x" -> "x"; "." -> "" for the repo root.
func trimDotSlash(path string) string {
	path = strings.TrimPrefix(path, "./")
	if path == "." {
		return ""
	}
	return path
}
