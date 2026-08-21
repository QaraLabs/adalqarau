package architecture_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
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
