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

// featurePackages each hold one feature in a single package: its Connect
// handlers, use cases, and persistence. Bootstrap wires them together, so none
// imports another. What remains of the layers is under internal/app,
// internal/service, and internal/repository.
var featurePackages = []string{
	"internal/admin",
	"internal/auth",
	"internal/exports",
	"internal/syncing",
	"internal/telegram",
}

type layerImportPolicy struct {
	root string
	// forbidden holds import path prefixes.
	forbidden []string
	// forbiddenPackages holds whole packages and what is below them: unlike a
	// prefix, internal/auth does not cover internal/authctx.
	forbiddenPackages []string
	allowed           []string
}

// temporaryLayerDebt records the exact file/import pairs that predate the
// layer-wide policy. Entries must be removed as their owning modules migrate.
// The test rejects both new violations and stale exceptions.
var temporaryLayerDebt = map[string][]string{}

func TestLayerDependencyDirection(t *testing.T) {
	t.Parallel()

	internal := backendImportPath + "internal/"
	features := featureImportPaths("")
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
			forbiddenPackages: features,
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
			forbiddenPackages: features,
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
			forbiddenPackages: features,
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
			forbiddenPackages: features,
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
			forbiddenPackages: features,
		},
		{
			root: "internal/repository",
			forbidden: []string{
				internal + "analytics/",
				internal + "pb/",
				"google.golang.org/protobuf/",
			},
			forbiddenPackages: features,
		},
	}
	for _, feature := range featurePackages {
		policies = append(policies, featurePolicy(feature))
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

// featurePolicy lets a feature import db, pb, model, adapters, infrastructure,
// authctx, and what the handlers share. The three layers it replaced are gone
// from inside it, so it may mix Connect, net/http, and pgx; everything a layer
// was kept from reaching outside itself stays forbidden.
func featurePolicy(feature string) layerImportPolicy {
	internal := backendImportPath + "internal/"
	return layerImportPolicy{
		root: feature,
		allowed: []string{
			internal + "app/protomapping",
			internal + "app/request",
			// A database conversion helper with no use cases of its own.
			internal + "repository/pgconv",
		},
		forbidden: []string{
			internal + "analytics/",
			backendImportPath + "cmd/",
			internal + "app/",
			internal + "bootstrap/",
			internal + "middleware",
			// Only internal/adapter/analytics uses the generated analytics types.
			internal + "pb/analytics/",
			internal + "repository/",
			internal + "service/",
			"github.com/ClickHouse/",
			"github.com/gomutex/godocx",
		},
		forbiddenPackages: featureImportPaths(feature),
	}
}

// featureImportPaths returns every feature's import path except the one named.
func featureImportPaths(except string) []string {
	var paths []string
	for _, feature := range featurePackages {
		if feature != except {
			paths = append(paths, backendImportPath+feature)
		}
	}
	return paths
}

func TestFeaturePackagesAreMatchedWhole(t *testing.T) {
	t.Parallel()

	packages := []string{backendImportPath + "internal/auth"}
	for importPath, want := range map[string]bool{
		backendImportPath + "internal/auth":       true,
		backendImportPath + "internal/auth/mocks": true,
		backendImportPath + "internal/authctx":    false,
	} {
		if got := isWithinPackage(importPath, packages); got != want {
			t.Errorf("isWithinPackage(%q) = %t, want %t", importPath, got, want)
		}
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
			if slices.Contains(policy.allowed, importPath) ||
				!(hasImportPrefix(importPath, policy.forbidden) || isWithinPackage(importPath, policy.forbiddenPackages)) {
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

func isWithinPackage(importPath string, packages []string) bool {
	return slices.ContainsFunc(packages, func(pkg string) bool {
		return importPath == pkg || strings.HasPrefix(importPath, pkg+"/")
	})
}

func isGeneratedMock(path string) bool {
	return strings.Contains(filepath.ToSlash(path), "/mocks/")
}
