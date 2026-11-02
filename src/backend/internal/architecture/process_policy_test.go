package architecture_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestBootstrapDoesNotOwnProcessExitOrSignals(t *testing.T) {
	t.Parallel()

	root := filepath.Join(backendRoot(t), "internal", "bootstrap")
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil || entry.IsDir() || filepath.Ext(path) != ".go" ||
			filepath.Base(path) == "doc.go" || strings.HasSuffix(path, "_test.go") {
			return walkErr
		}
		file, parseErr := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if parseErr != nil {
			return parseErr
		}
		for _, spec := range file.Imports {
			importPath, unquoteErr := strconv.Unquote(spec.Path.Value)
			if unquoteErr != nil {
				return unquoteErr
			}
			if importPath == "os/signal" {
				t.Errorf("%s imports os/signal; signal ownership belongs in cmd", path)
			}
		}
		ast.Inspect(file, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok {
				return true
			}
			selector, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			identifier, ok := selector.X.(*ast.Ident)
			if !ok {
				return true
			}
			if identifier.Name == "os" && selector.Sel.Name == "Exit" {
				t.Errorf("%s calls os.Exit; process exit belongs in cmd", path)
			}
			if identifier.Name == "logger" &&
				(selector.Sel.Name == "Fatal" || selector.Sel.Name == "Fatalf") {
				t.Errorf("%s calls logger.%s; bootstrap must return errors", path, selector.Sel.Name)
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// TestLoggersAreInjected keeps logging on the logger each process builds. The
// default logger has its own format and level, so a line sent through it, or
// through a helper that falls back to it, leaves the process's log stream.
func TestLoggersAreInjected(t *testing.T) {
	t.Parallel()

	defaultLoggerCalls := []string{
		"Debug", "DebugContext", "Default", "Error", "ErrorContext", "Info", "InfoContext",
		"Log", "LogAttrs", "SetDefault", "Warn", "WarnContext",
	}
	allowed := []string{
		// River's internal log stream, which predates the process logger.
		"internal/bootstrap/jobs/engine.go",
		// The analytics service keeps its own logger; a build test may omit it.
		"internal/analytics/build/build.go",
	}

	backend := backendRoot(t)
	err := filepath.WalkDir(filepath.Join(backend, "internal"), func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil || entry.IsDir() || filepath.Ext(path) != ".go" ||
			strings.HasSuffix(path, "_test.go") || isGeneratedMock(path) {
			return walkErr
		}
		rel, relErr := filepath.Rel(backend, path)
		if relErr != nil {
			return relErr
		}
		if slices.Contains(allowed, filepath.ToSlash(rel)) {
			return nil
		}
		file, parseErr := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if parseErr != nil {
			return parseErr
		}
		ast.Inspect(file, func(node ast.Node) bool {
			selector, ok := node.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			identifier, ok := selector.X.(*ast.Ident)
			if ok && identifier.Name == "slog" && slices.Contains(defaultLoggerCalls, selector.Sel.Name) {
				t.Errorf("%s uses slog.%s; take a *slog.Logger in the constructor", rel, selector.Sel.Name)
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
