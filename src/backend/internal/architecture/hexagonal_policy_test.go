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

const backendImportPath = "github.com/QaraLabs/adalqarau/src/backend/"

var forbiddenCoreImportPrefixes = []string{
	backendImportPath + "cmd/",
	backendImportPath + "internal/bootstrap/",
}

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
				if isForbiddenCoreImport(importPath) {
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

func TestForbiddenCoreImports(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		importPath string
		forbidden  bool
	}{
		"command":          {backendImportPath + "cmd/runtime", true},
		"bootstrap":        {backendImportPath + "internal/bootstrap/unloadexcel", true},
		"service":          {backendImportPath + "internal/service/unload_excel", false},
		"external package": {"github.com/jackc/pgx/v5", false},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if got := isForbiddenCoreImport(tt.importPath); got != tt.forbidden {
				t.Fatalf("isForbiddenCoreImport(%q) = %t, want %t", tt.importPath, got, tt.forbidden)
			}
		})
	}
}

func isForbiddenCoreImport(importPath string) bool {
	for _, prefix := range forbiddenCoreImportPrefixes {
		if strings.HasPrefix(importPath, prefix) {
			return true
		}
	}
	return false
}
