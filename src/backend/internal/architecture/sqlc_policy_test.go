package architecture_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const (
	dbImportPath         = "github.com/QaraLabs/adalqarau/src/backend/internal/db"
	pgxImportPath        = "github.com/jackc/pgx/v5"
	pgxpoolImportPath    = "github.com/jackc/pgx/v5/pgxpool"
	pgconnImportPath     = "github.com/jackc/pgx/v5/pgconn"
	pgtypeImportPath     = "github.com/jackc/pgx/v5/pgtype"
	repositoryImportRoot = "github.com/QaraLabs/adalqarau/src/backend/internal/repository"
)

var allowedDBNewFiles = map[string]struct{}{

	"internal/bootstrap/api/run.go":     {},
	"internal/bootstrap/jobs/engine.go": {},
}

var sqlExecutionMethods = map[string]struct{}{
	"Exec": {}, "ExecContext": {}, "Prepare": {}, "PrepareContext": {},
	"Query": {}, "QueryContext": {}, "QueryRow": {}, "QueryRowContext": {},
	"Queue": {},
}

type stringInfo struct {
	prefix   string
	complete bool
}

func TestProductionGoUsesSQLCOnly(t *testing.T) {
	t.Parallel()

	root := backendRoot(t)
	violations, err := scanProductionGo(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(violations) != 0 {
		t.Fatalf("production SQL policy violations:\n%s", strings.Join(violations, "\n"))
	}
}

func TestSQLDomainValuesAreParameterized(t *testing.T) {
	t.Parallel()

	root := backendRoot(t)
	checks := map[string][]string{
		"queries/company_indicators.sql": {
			`\bscore\s*>=\s*(66|31)\b`,
		},
		"queries/home.sql": {
			`\b(CONTRACT_SUM_INCREASE|SUPER_DUMPING|MINIMAL_DUMPING|ACCELERATED_PAYMENTS|ANOMALOUS_PRICES|CONTRACT_FRAGMENTATION|PARTNERSHIP_INTENSITY|JOINT_BIDDERS)\b`,
		},
		"queries/risk_indicators.sql": {
			`Asia/Almaty`,
			`(?i)DATE\s*'2000-01-01'`,
			`(?i)INTERVAL\s*'1 day'`,
			`(?i)CURRENT_DATE\s*\+\s*INTERVAL`,
		},
	}

	for name, forbidden := range checks {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(name)))
		if err != nil {
			t.Fatal(err)
		}
		text := string(data)
		for _, pattern := range forbidden {
			if regexp.MustCompile(pattern).FindStringIndex(text) != nil {
				t.Errorf("%s contains domain policy matching %q", name, pattern)
			}
		}
	}
}

func TestSQLLiteralDetectionIgnoresURLQueriesAndErrorProse(t *testing.T) {
	t.Parallel()

	const source = `package example
import (
    "context"
    "fmt"
    "net/url"
)
type executor interface { Exec(context.Context, string, ...any) error }
func allowed(u *url.URL) {
    _ = u.Query()
    _ = fmt.Errorf("truncate market stats: %w", nil)
}
func forbidden(ctx context.Context, db executor) {
    _ = db.Exec(ctx, "SELECT 1")
}`

	file, err := parser.ParseFile(token.NewFileSet(), "example.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	violations := inspectFile("example.go", file)
	if len(violations) != 1 || !strings.Contains(violations[0], "raw SQL") {
		t.Fatalf("violations = %v, want one raw SQL violation", violations)
	}
}

func TestDBNewIsRestrictedToExecutableRoots(t *testing.T) {
	t.Parallel()

	const source = `package main
import "github.com/QaraLabs/adalqarau/src/backend/internal/db"
func main() { _ = db.New(nil) }`

	file, err := parser.ParseFile(token.NewFileSet(), "main.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	for name := range allowedDBNewFiles {
		if violations := inspectFile(name, file); len(violations) != 0 {
			t.Errorf("inspectFile(%q) violations = %v, want none", name, violations)
		}
	}

	violations := inspectFile("internal/service/arbitrary/main.go", file)
	if len(violations) != 2 || !slices.ContainsFunc(violations, func(value string) bool {
		return strings.Contains(value, "db.New outside an executable root")
	}) {
		t.Fatalf("violations = %v, want import and db.New executable-root violations", violations)
	}
}

func TestDependencyBoundaryDetection(t *testing.T) {
	t.Parallel()

	const forbidden = `package example
import (
    storage "github.com/QaraLabs/adalqarau/src/backend/internal/db"
    driver "github.com/jackc/pgx/v5"
    pool "github.com/jackc/pgx/v5/pgxpool"
)
type service struct {
    queries *storage.Queries
    querier storage.Querier
    pool *pool.Pool
    conn *driver.Conn
}
func NewService(queries *storage.Queries, querier storage.Querier, pool *pool.Pool, conn *driver.Conn) *service {
    return nil
}`

	file, err := parser.ParseFile(token.NewFileSet(), "example.go", forbidden, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	serviceViolations := inspectFile("internal/service/example/service.go", file)
	if len(serviceViolations) != 11 {
		t.Errorf("service violations = %v, want eleven import and dependency violations", serviceViolations)
	}
	middlewareViolations := inspectFile("internal/middleware/example.go", file)
	if len(middlewareViolations) != 8 {
		t.Errorf("middleware violations = %v, want eight dependency violations", middlewareViolations)
	}
	if violations := inspectFile("internal/repository/example/repository.go", file); len(violations) != 0 {
		t.Errorf("repository violations = %v, want none", violations)
	}
	featureViolations := inspectFile(featurePackages[0]+"/store.go", file)
	if len(featureViolations) != 8 {
		t.Errorf("feature violations = %v, want eight dependency violations", featureViolations)
	}

	const allowed = `package example
import "context"
type Queries interface { Get(context.Context) error }
type txSource interface { Begin(context.Context) error }
type service struct {
    queries Queries
    txSource txSource
}
func NewService(queries Queries, txSource txSource) *service { return nil }`
	allowedFile, err := parser.ParseFile(token.NewFileSet(), "allowed.go", allowed, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	if violations := inspectFile("internal/service/example/service.go", allowedFile); len(violations) != 0 {
		t.Fatalf("narrow interface violations = %v, want none", violations)
	}

	for _, name := range []string{
		"internal/infrastructure/example/infrastructure.go",
		"internal/service/example/service_test.go",
	} {
		if violations := inspectFile(name, file); len(violations) != 0 {
			t.Errorf("inspectFile(%q) violations = %v, want none", name, violations)
		}
	}

	const generated = `// Code generated by fixture. DO NOT EDIT.
package example
import storage "github.com/QaraLabs/adalqarau/src/backend/internal/db"
type Generated struct { Queries *storage.Queries }`
	generatedFile, err := parser.ParseFile(token.NewFileSet(), "generated.go", generated, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	if violations := inspectFile("internal/service/example/generated.go", generatedFile); len(violations) != 0 {
		t.Fatalf("generated file violations = %v, want none", violations)
	}
}

func TestRepositoryImportBoundaryDetection(t *testing.T) {
	t.Parallel()

	const source = `package example
import "github.com/QaraLabs/adalqarau/src/backend/internal/repository/example"`

	file, err := parser.ParseFile(token.NewFileSet(), "example.go", source, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{
		"internal/service/example/service.go",
		"internal/app/example/handler.go",
	} {
		violations := inspectFile(name, file)
		if len(violations) != 1 || !strings.Contains(violations[0], "imports persistence package") {
			t.Errorf("inspectFile(%q) violations = %v, want one repository import violation", name, violations)
		}
	}
	for _, name := range []string{
		"internal/repository/example/repository.go",
		"internal/service/example/service_test.go",
	} {
		if violations := inspectFile(name, file); len(violations) != 0 {
			t.Errorf("inspectFile(%q) violations = %v, want none", name, violations)
		}
	}
}

func TestDynamicSQLExpressionDetection(t *testing.T) {
	t.Parallel()

	const source = `package example
import (
    "context"
    "fmt"
    "strings"
)
type executor interface { Exec(context.Context, string, ...any) error }
func forbidden(ctx context.Context, database executor, table string, columns []string) {
    binary := "SELECT * FROM " + table
    _ = database.Exec(ctx, binary)
    formatted := fmt.Sprintf("UPDATE %s SET active = true", table)
    _ = database.Exec(ctx, formatted)
    joined := strings.Join([]string{"DELETE FROM", table}, " ")
    _ = database.Exec(ctx, joined)
}
func allowed(ctx context.Context, database executor, path string) {
    message := fmt.Sprintf("request %s failed: %v", path, nil)
    _ = database.Exec(ctx, message)
    target := strings.Join([]string{"https://example.test", path}, "/")
    _ = database.Exec(ctx, target)
}`

	file, err := parser.ParseFile(token.NewFileSet(), "example.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	violations := inspectFile("example.go", file)
	if len(violations) != 3 {
		t.Fatalf("violations = %v, want three dynamic raw SQL violations", violations)
	}
}

func backendRoot(t *testing.T) string {
	t.Helper()

	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func scanProductionGo(root string) ([]string, error) {
	var violations []string
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			// The analytics service talks to ClickHouse, which sqlc does not cover. Its rule is
			// its own: identifiers come from module declarations and values are
			// bound parameters (see internal/analytics/AGENTS.md).
			if rel == "internal/db" || rel == "internal/pb" || rel == "internal/analytics" {
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Ext(path) != ".go" || strings.HasSuffix(path, "_test.go") {
			return nil
		}

		fileSet := token.NewFileSet()
		file, err := parser.ParseFile(fileSet, path, nil, parser.ParseComments)
		if err != nil {
			return fmt.Errorf("parse %s: %w", path, err)
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		violations = append(violations, inspectFile(filepath.ToSlash(rel), file)...)
		return nil
	})
	return violations, err
}

func inspectFile(name string, file *ast.File) []string {
	name = filepath.ToSlash(filepath.Clean(name))
	var violations []string
	aliases := make(map[string]string)
	for _, spec := range file.Imports {
		path, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			continue
		}
		if path == "github.com/Masterminds/squirrel" {
			violations = append(violations, name+": imports Squirrel")
		}
		alias := defaultImportName(path)
		if spec.Name != nil {
			alias = spec.Name.Name
		}
		if alias != "_" && alias != "." {
			aliases[alias] = path
		}
		if checksPersistenceImports(name, file) && isPersistenceImport(path) {
			violations = append(violations, name+": imports persistence package "+path)
		}
	}

	if checksDependencyBoundaries(name, file) {
		violations = append(violations, inspectDependencyBoundaries(name, file, aliases)...)
	}

	values := stringValues(file)
	ast.Inspect(file, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}
		selector, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}

		if identifier, isIdent := selector.X.(*ast.Ident); isIdent && selector.Sel.Name == "New" {
			if aliases[identifier.Name] == dbImportPath {
				if _, allowed := allowedDBNewFiles[name]; !allowed {
					violations = append(violations, name+": calls db.New outside an executable root")
				}
			}
		}

		if _, executesSQL := sqlExecutionMethods[selector.Sel.Name]; !executesSQL {
			return true
		}
		for _, argument := range call.Args {
			if info, isString := expressionStringInfo(argument, values); isString && looksLikeSQL(info.prefix) {
				violations = append(violations, name+": executes raw SQL through "+selector.Sel.Name)
				break
			}
		}
		return true
	})
	return violations
}

func defaultImportName(path string) string {
	switch path {
	case dbImportPath:
		return "db"
	case pgxImportPath:
		return "pgx"
	case pgxpoolImportPath:
		return "pgxpool"
	default:
		return filepath.Base(path)
	}
}

func checksPersistenceImports(name string, file *ast.File) bool {
	if strings.HasSuffix(name, "_test.go") || ast.IsGenerated(file) {
		return false
	}
	return strings.HasPrefix(name, "internal/service/") || strings.HasPrefix(name, "internal/app/")
}

func isPersistenceImport(path string) bool {
	return path == dbImportPath || path == pgxImportPath || path == pgxpoolImportPath ||
		path == pgconnImportPath || path == pgtypeImportPath ||
		path == repositoryImportRoot || strings.HasPrefix(path, repositoryImportRoot+"/")
}

func checksDependencyBoundaries(name string, file *ast.File) bool {
	if strings.HasSuffix(name, "_test.go") || ast.IsGenerated(file) {
		return false
	}
	return strings.HasPrefix(name, "internal/service/") || strings.HasPrefix(name, "internal/app/") ||
		strings.HasPrefix(name, "internal/middleware/") || isInFeaturePackage(name)
}

// isInFeaturePackage reports a file a feature owns. A feature holds its own
// persistence, so it may import db and pgx, but reaches them through narrow
// Queries and txSource ports like the repositories it replaced.
func isInFeaturePackage(name string) bool {
	return slices.ContainsFunc(featurePackages, func(feature string) bool {
		return strings.HasPrefix(name, feature+"/")
	})
}

func inspectDependencyBoundaries(name string, file *ast.File, aliases map[string]string) []string {
	var violations []string
	checkField := func(field *ast.Field, location string) {
		if dependency, forbidden := forbiddenDependency(field.Type, aliases); forbidden {
			violations = append(violations, name+": uses "+dependency+" as a "+location)
		}
	}

	ast.Inspect(file, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.StructType:
			for _, field := range node.Fields.List {
				checkField(field, "struct field")
			}
		case *ast.FuncDecl:
			if node.Recv != nil || !isConstructorName(node.Name.Name) || node.Type.Params == nil {
				return true
			}
			for _, parameter := range node.Type.Params.List {
				checkField(parameter, "constructor parameter")
			}
		}
		return true
	})
	return violations
}

func isConstructorName(name string) bool {
	return name == "New" || strings.HasPrefix(name, "New")
}

func forbiddenDependency(expression ast.Expr, aliases map[string]string) (string, bool) {
	pointer := false
	for {
		switch typed := expression.(type) {
		case *ast.ParenExpr:
			expression = typed.X
		case *ast.StarExpr:
			pointer = true
			expression = typed.X
		default:
			selector, ok := expression.(*ast.SelectorExpr)
			if !ok {
				return "", false
			}
			identifier, ok := selector.X.(*ast.Ident)
			if !ok {
				return "", false
			}
			switch aliases[identifier.Name] {
			case dbImportPath:
				if pointer && selector.Sel.Name == "Queries" {
					return "*db.Queries", true
				}
				if !pointer && selector.Sel.Name == "Querier" {
					return "db.Querier", true
				}
			case pgxpoolImportPath:
				if pointer && selector.Sel.Name == "Pool" {
					return "*pgxpool.Pool", true
				}
			case pgxImportPath:
				if pointer && selector.Sel.Name == "Conn" {
					return "*pgx.Conn", true
				}
			}
			return "", false
		}
	}
}

func stringValues(file *ast.File) map[string]stringInfo {
	values := make(map[string]stringInfo)
	ast.Inspect(file, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.ValueSpec:
			for i, value := range node.Values {
				if i >= len(node.Names) {
					break
				}
				if info, isString := expressionStringInfo(value, values); isString {
					values[node.Names[i].Name] = info
				} else {
					delete(values, node.Names[i].Name)
				}
			}
		case *ast.AssignStmt:
			for i, value := range node.Rhs {
				if i >= len(node.Lhs) {
					break
				}
				identifier, ok := node.Lhs[i].(*ast.Ident)
				if !ok {
					continue
				}
				if info, isString := expressionStringInfo(value, values); isString {
					values[identifier.Name] = info
				} else {
					delete(values, identifier.Name)
				}
			}
		}
		return true
	})
	return values
}

func expressionStringInfo(expression ast.Expr, values map[string]stringInfo) (stringInfo, bool) {
	switch expression := expression.(type) {
	case *ast.BasicLit:
		if expression.Kind != token.STRING {
			return stringInfo{}, false
		}
		value, err := strconv.Unquote(expression.Value)
		return stringInfo{prefix: value, complete: true}, err == nil
	case *ast.BinaryExpr:
		if expression.Op != token.ADD {
			return stringInfo{}, false
		}
		left, leftOK := expressionStringInfo(expression.X, values)
		if !leftOK {
			return stringInfo{}, false
		}
		if !left.complete {
			return left, true
		}
		right, rightOK := expressionStringInfo(expression.Y, values)
		if !rightOK {
			return stringInfo{prefix: left.prefix}, true
		}
		return stringInfo{prefix: left.prefix + right.prefix, complete: right.complete}, true
	case *ast.ParenExpr:
		return expressionStringInfo(expression.X, values)
	case *ast.Ident:
		value, ok := values[expression.Name]
		return value, ok
	case *ast.CallExpr:
		return callStringInfo(expression, values)
	default:
		return stringInfo{}, false
	}
}

func callStringInfo(call *ast.CallExpr, values map[string]stringInfo) (stringInfo, bool) {
	if len(call.Args) == 0 {
		return stringInfo{}, false
	}
	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return stringInfo{}, false
	}
	switch selector.Sel.Name {
	case "Sprintf":
		format, isString := expressionStringInfo(call.Args[0], values)
		if !isString {
			return stringInfo{}, false
		}
		format.complete = false
		return format, true
	case "Join":
		composite, isComposite := call.Args[0].(*ast.CompositeLit)
		if !isComposite || len(composite.Elts) == 0 {
			return stringInfo{}, false
		}
		info, isString := expressionStringInfo(composite.Elts[0], values)
		if isString {
			info.complete = len(composite.Elts) == 1 && info.complete
		}
		return info, isString
	default:
		return stringInfo{}, false
	}
}

func looksLikeSQL(value string) bool {
	value = strings.TrimSpace(value)
	for {
		switch {
		case strings.HasPrefix(value, "--"):
			if newline := strings.IndexByte(value, '\n'); newline >= 0 {
				value = strings.TrimSpace(value[newline+1:])
				continue
			}
			return false
		case strings.HasPrefix(value, "/*"):
			if end := strings.Index(value[2:], "*/"); end >= 0 {
				value = strings.TrimSpace(value[end+4:])
				continue
			}
			return false
		}
		break
	}

	fields := strings.Fields(value)
	if len(fields) == 0 {
		return false
	}
	first := strings.TrimLeft(fields[0], "(")
	switch strings.ToUpper(first) {
	case "ALTER", "CALL", "COPY", "CREATE", "DELETE", "DO", "DROP", "INSERT",
		"REFRESH", "SELECT", "SET", "TRUNCATE", "UPDATE", "VALUES", "WITH":
		return true
	default:
		return false
	}
}
