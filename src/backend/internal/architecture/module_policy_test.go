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

func TestTransportNeutralModules(t *testing.T) {
	t.Parallel()

	policies := []struct {
		path      string
		forbidden []string
	}{
		{
			path: "internal/model/analysis",
			forbidden: []string{
				backendImportPath + "internal/pb/",
				"connectrpc.com/connect",
			},
		},
		{
			path: "internal/model/auth",
			forbidden: []string{
				backendImportPath + "internal/pb/",
				"connectrpc.com/connect",
			},
		},
		{
			path: "internal/model/company",
			forbidden: []string{
				backendImportPath + "internal/pb/",
				"connectrpc.com/connect",
			},
		},
		{
			path: "internal/model/company_indicators",
			forbidden: []string{
				backendImportPath + "internal/pb/",
				"connectrpc.com/connect",
			},
		},
		{
			path: "internal/model/region",
			forbidden: []string{
				backendImportPath + "internal/pb/",
				"connectrpc.com/connect",
			},
		},

		{
			path: "internal/service/telegram",
			forbidden: []string{
				backendImportPath + "internal/adapter/",
			},
		},
	}

	root := backendRoot(t)
	for _, policy := range policies {
		policy := policy
		t.Run(policy.path, func(t *testing.T) {
			t.Parallel()
			assertNoProductionImports(t, filepath.Join(root, policy.path), policy.forbidden)
		})
	}
}

func assertNoProductionImports(t *testing.T, root string, forbidden []string) {
	t.Helper()

	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil || entry.IsDir() || filepath.Ext(path) != ".go" ||
			strings.HasSuffix(path, "_test.go") {
			return walkErr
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
			for _, prefix := range forbidden {
				if strings.HasPrefix(importPath, prefix) {
					t.Errorf("%s imports forbidden package %s", path, importPath)
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
