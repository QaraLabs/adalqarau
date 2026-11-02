package architecture_test

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// vaguePackageNames say nothing about what a package owns, so they collect code
// that belongs next to its user or in a named package.
var vaguePackageNames = []string{"common", "helpers", "misc", "shared", "tools", "util", "utils"}

// packageNameExceptions lists every tree the name rule skips. Generated
// protobuf packages follow the proto layout, which has shared/v1.
var packageNameExceptions = []string{"internal/pb"}

func TestPackageNamesSayWhatTheyOwn(t *testing.T) {
	t.Parallel()

	violations, err := scanVaguePackageNames(backendRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(violations) != 0 {
		t.Fatalf("vague package names:\n%s", strings.Join(violations, "\n"))
	}
}

func TestVaguePackageNameDetection(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		file string
		body string
		want []string
	}{
		{
			name: "directory that only holds subpackages",
			file: "internal/misc/retry/retry.go",
			body: "package retry",
			want: []string{"internal/misc: directory is named misc"},
		},
		{
			name: "package clause that differs from its directory",
			file: "internal/service/billing/billing.go",
			body: "package utils",
			want: []string{"internal/service/billing/billing.go: package is named utils"},
		},
		{
			name: "external test package",
			file: "internal/model/billing/billing_test.go",
			body: "package helpers_test",
			want: []string{"internal/model/billing/billing_test.go: package is named helpers"},
		},
		{name: "generated proto package", file: "internal/pb/shared/v1/shared.pb.go", body: "package sharedv1"},
		{name: "named package", file: "internal/app/request/request.go", body: "package request"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			root := t.TempDir()
			path := filepath.Join(root, filepath.FromSlash(tt.file))
			if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(tt.body+"\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			got, err := scanVaguePackageNames(root)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got, tt.want) {
				t.Fatalf("violations = %v, want %v", got, tt.want)
			}
		})
	}
}

// scanVaguePackageNames checks directories as well as package clauses: a parent
// that only groups subpackages holds no Go files of its own, so the clauses alone
// would never name it.
func scanVaguePackageNames(root string) ([]string, error) {
	var violations []string
	err := filepath.WalkDir(filepath.Join(root, "internal"), func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if entry.IsDir() {
			if slices.Contains(packageNameExceptions, rel) {
				return filepath.SkipDir
			}
			if slices.Contains(vaguePackageNames, entry.Name()) {
				violations = append(violations, rel+": directory is named "+entry.Name())
			}
			return nil
		}
		if filepath.Ext(path) != ".go" {
			return nil
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.PackageClauseOnly)
		if err != nil {
			return err
		}
		name := strings.TrimSuffix(file.Name.Name, "_test")
		if slices.Contains(vaguePackageNames, name) {
			violations = append(violations, rel+": package is named "+name)
		}
		return nil
	})
	return violations, err
}
