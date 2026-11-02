package architecture_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// An error message says what failed. The `const op` labels this rejects named a
// package path instead, went stale as code moved, and said nothing the stack of
// wrapping messages did not.
func TestErrorsDoNotCarryOpLabels(t *testing.T) {
	t.Parallel()

	violations, err := scanOpConstants(filepath.Join(backendRoot(t), "internal"))
	if err != nil {
		t.Fatal(err)
	}
	if len(violations) != 0 {
		t.Fatalf("const op declarations:\n%s", strings.Join(violations, "\n"))
	}
}

func TestOpConstantDetection(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		body string
		want bool
	}{
		{name: "in a function", body: `package p; func f() { const op = "p.f"; _ = op }`, want: true},
		{name: "in a group", body: "package p\nconst (\n\tretries = 1\n\top = \"p\"\n)", want: true},
		{name: "typed", body: `package p; const op string = "p"`, want: true},
		{name: "other constant", body: `package p; const operator = "p"`},
		{name: "parameter", body: `package p; func f(op int) int { return op }`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			root := t.TempDir()
			if err := os.WriteFile(filepath.Join(root, "file.go"), []byte(tt.body), 0o600); err != nil {
				t.Fatal(err)
			}
			violations, err := scanOpConstants(root)
			if err != nil {
				t.Fatal(err)
			}
			if got := len(violations) != 0; got != tt.want {
				t.Fatalf("violations = %v, want found = %v", violations, tt.want)
			}
		})
	}
}

func scanOpConstants(root string) ([]string, error) {
	var violations []string
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil || entry.IsDir() || filepath.Ext(path) != ".go" {
			return walkErr
		}
		fileSet := token.NewFileSet()
		file, err := parser.ParseFile(fileSet, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		ast.Inspect(file, func(node ast.Node) bool {
			declaration, ok := node.(*ast.GenDecl)
			if !ok || declaration.Tok != token.CONST {
				return true
			}
			for _, spec := range declaration.Specs {
				value, isValue := spec.(*ast.ValueSpec)
				if !isValue {
					continue
				}
				for _, name := range value.Names {
					if name.Name == "op" {
						violations = append(violations, fileSet.Position(name.Pos()).String())
					}
				}
			}
			return true
		})
		return nil
	})
	return violations, err
}
