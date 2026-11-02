package architecture_test

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const backendImportPath = "github.com/QaraLabs/adalqarau/src/backend/"

type layerImportPolicy struct {
	root      string
	forbidden []string
	allowed   []string
}

// temporaryLayerDebt records the exact file/import pairs that predate the
// layer-wide policy. Entries must be removed as their owning modules migrate.
// The test rejects both new violations and stale exceptions.
var temporaryLayerDebt = map[string][]string{}

func TestLayerDependencyDirection(t *testing.T) {
	t.Parallel()

	internal := backendImportPath + "internal/"
	policies := []layerImportPolicy{
		{
			// The API reaches the analytics service over Connect through internal/adapter/analytics,
			// never by importing the service's packages.
			root:      "internal/adapter",
			forbidden: []string{internal + "analytics/"},
		},
		{
			// The analytics service is a separate process. It shares the module, not the
			// API's layers: it reaches nothing of the API, and the API
			// reaches it only over Connect (see the policies below).
			root: "internal/analytics",
			forbidden: []string{
				backendImportPath + "cmd/",
				internal + "adapter/",
				internal + "app/",
				internal + "bootstrap/",
				internal + "db",
				internal + "model/",
				internal + "repository/",
				internal + "service/",
				"github.com/jackc/pgx/",
			},
		},
		{
			// Adapters, services, and middleware all read the authenticated
			// principal here, so it stays a leaf above the domain model.
			root: "internal/authctx",
			forbidden: []string{
				internal + "analytics/",
				backendImportPath + "cmd/",
				internal + "adapter/",
				internal + "app/",
				internal + "bootstrap/",
				internal + "db",
				internal + "middleware",
				internal + "pb/",
				internal + "repository/",
				internal + "service/",
				"connectrpc.com/connect",
				"google.golang.org/protobuf/",
			},
		},
		{
			root: "internal/model",
			forbidden: []string{
				internal + "analytics/",
				backendImportPath + "cmd/",
				internal + "adapter/",
				internal + "bootstrap/",
				internal + "db",
				internal + "pb/",
				internal + "repository/",
				"connectrpc.com/connect",
				"google.golang.org/protobuf/",
			},
		},
		{
			root: "internal/service",
			allowed: []string{
				// Cache is shared infrastructure with no business use cases; service
				// consumers may use its typed invalidation/storage primitives.
				internal + "service/cache",
			},
			forbidden: []string{
				internal + "analytics/",
				backendImportPath + "cmd/",
				internal + "adapter/",
				internal + "bootstrap/",
				internal + "db",
				internal + "pb/",
				internal + "repository/",
				internal + "service/",
				"connectrpc.com/connect",
				"github.com/gomutex/godocx",
				"google.golang.org/protobuf/",
				"net/http",
			},
		},
		{
			root: "internal/app",
			forbidden: []string{
				internal + "analytics/",
				backendImportPath + "cmd/",
				internal + "adapter/",
				internal + "bootstrap/",
				internal + "db",
				internal + "repository/",
			},
		},
		{
			root: "internal/repository",
			forbidden: []string{
				internal + "analytics/",
				internal + "pb/",
				"google.golang.org/protobuf/",
			},
		},
	}

	root := backendRoot(t)
	usedDebt := make(map[string]map[string]bool, len(temporaryLayerDebt))
	var violations []string
	for _, policy := range policies {
		violations = append(violations, scanLayerImports(t, root, policy, usedDebt)...)
	}

	var stale []string
	for file, imports := range temporaryLayerDebt {
		for _, importPath := range imports {
			if !usedDebt[file][importPath] {
				stale = append(stale, file+": no longer imports "+importPath)
			}
		}
	}
	slices.Sort(violations)
	slices.Sort(stale)
	if len(violations) > 0 || len(stale) > 0 {
		var sections []string
		if len(violations) > 0 {
			sections = append(sections, "unexpected layer violations:\n"+strings.Join(violations, "\n"))
		}
		if len(stale) > 0 {
			sections = append(sections, "stale temporary layer debt:\n"+strings.Join(stale, "\n"))
		}
		t.Fatal(strings.Join(sections, "\n\n"))
	}
}

func scanLayerImports(
	t *testing.T,
	root string,
	policy layerImportPolicy,
	usedDebt map[string]map[string]bool,
) []string {
	t.Helper()

	var violations []string
	layerRoot := filepath.Join(root, policy.root)
	err := filepath.WalkDir(layerRoot, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil || entry.IsDir() || filepath.Ext(path) != ".go" ||
			strings.HasSuffix(path, "_test.go") || isGeneratedMock(path) {
			return walkErr
		}

		file, parseErr := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if parseErr != nil {
			return parseErr
		}
		rel, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return relErr
		}
		rel = filepath.ToSlash(rel)
		for _, spec := range file.Imports {
			importPath, unquoteErr := strconv.Unquote(spec.Path.Value)
			if unquoteErr != nil {
				return unquoteErr
			}
			if slices.Contains(policy.allowed, importPath) || !hasImportPrefix(importPath, policy.forbidden) {
				continue
			}
			if slices.Contains(temporaryLayerDebt[rel], importPath) {
				if usedDebt[rel] == nil {
					usedDebt[rel] = make(map[string]bool)
				}
				usedDebt[rel][importPath] = true
				continue
			}
			violations = append(violations, rel+": imports "+importPath)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return violations
}

func hasImportPrefix(importPath string, prefixes []string) bool {
	for _, prefix := range prefixes {
		if importPath == prefix || strings.HasPrefix(importPath, prefix) {
			return true
		}
	}
	return false
}

func isGeneratedMock(path string) bool {
	return strings.Contains(filepath.ToSlash(path), "/mocks/")
}
