package architecture_test

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestCorePackagesDoNotDependOnCommandsOrBootstrap(t *testing.T) {
	t.Parallel()
	root := backendRoot(t)
	var violations []string
	for _, layer := range []string{"internal/model", "internal/service", "internal/app"} {
		err := filepath.WalkDir(filepath.Join(root, layer), func(path string, entry os.DirEntry, err error) error {
			if err != nil || entry.IsDir() || filepath.Ext(path) != ".go" || strings.HasSuffix(path, "_test.go") {
				return err
			}
			file, parseErr := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
			if parseErr != nil {
				return parseErr
			}
			for _, spec := range file.Imports {
				importPath, unquoteErr := strconv.Unquote(spec.Path.Value)
				if unquoteErr != nil {
					return unquoteErr
				}
				if strings.Contains(importPath, "/src/backend/cmd/") || strings.Contains(importPath, "/src/backend/internal/bootstrap/") {
					rel, _ := filepath.Rel(root, path)
					violations = append(violations, filepath.ToSlash(rel)+": imports "+importPath)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if len(violations) > 0 {
		t.Fatalf("hexagonal dependency violations:\n%s", strings.Join(violations, "\n"))
	}
}
