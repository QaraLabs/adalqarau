package main

import (
	"bufio"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/rs/zerolog/log"
)

type RPCMethod struct {
	Name         string
	RequestType  string
	ResponseType string
	Service      string
	Package      string
}

const minArgsRequired = 2

func main() {
	if len(os.Args) < minArgsRequired {
		log.Error().Msg("Usage: go run generate_rpc_stubs.go <proto_dir>")
		os.Exit(1)
	}

	protoDir := os.Args[1]
	skippedCount, err := generateRPCStubs(protoDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	log.Info().Int("skipped_count", skippedCount).Msg("Skipped existing method implementations")
}

func generateRPCStubs(protoDir string) (int, error) {
	var skippedCount int
	walkErr := filepath.Walk(protoDir, func(path string, _ os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !strings.HasSuffix(path, ".proto") {
			return nil
		}
		skipped, processErr := processProtoFile(path)
		if processErr != nil {
			return processErr
		}
		skippedCount += skipped
		return nil
	})
	return skippedCount, walkErr
}

func processProtoFile(protoPath string) (int, error) {
	methods, err := parseProtoFile(protoPath)
	if err != nil {
		return 0, fmt.Errorf("failed to parse proto file %s: %w", protoPath, err)
	}

	var skippedCount int
	for _, method := range methods {
		skipped, stubErr := generateImplementationStub(method)
		if stubErr != nil {
			return skippedCount,
				fmt.Errorf("failed to generate stub for %s.%s: %w",
					method.Service, method.Name, stubErr)
		}
		if skipped {
			skippedCount++
		}
	}

	return skippedCount, nil
}

func parseProtoFile(protoPath string) ([]RPCMethod, error) {
	file, err := os.Open(protoPath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var (
		methods            []RPCMethod
		currentService     string
		currentFullPackage string
	)

	scanner := bufio.NewScanner(file)
	serviceRegex := regexp.MustCompile(`^\s*service\s+(\w+)\s*{`)
	rpcRegex := regexp.MustCompile(
		`^\s*rpc\s+(\w+)\s*\(\s*([\w.]+)\s*\)\s*returns\s*\(\s*([\w.]+)\s*\)`,
	)
	packageRegex := regexp.MustCompile(`^\s*package\s+([\w.]+);`)

	for scanner.Scan() {
		line := scanner.Text()

		if m := packageRegex.FindStringSubmatch(line); m != nil {
			currentFullPackage = m[1]
		}
		if m := serviceRegex.FindStringSubmatch(line); m != nil {
			currentService = m[1]
		}
		if m := rpcRegex.FindStringSubmatch(line); m != nil && currentService != "" {
			basePackage := getBasePackageName(currentFullPackage)
			methods = append(methods, RPCMethod{
				Name:         m[1],
				RequestType:  m[2],
				ResponseType: m[3],
				Service:      currentService,
				Package:      basePackage,
			})
		}
	}

	return methods, scanner.Err()
}

func getBasePackageName(full string) string {
	// Strip trailing ".vX"
	re := regexp.MustCompile(`^(.+?)(\.v[0-9]+)?$`)
	if m := re.FindStringSubmatch(full); m != nil && m[1] != "" {
		return m[1]
	}
	return full
}

func determinePackageDirectory(pkg string) string {
	switch pkg {
	case "dumping_contract":
		return "dumping_contracts"
	case "problematic_contract":
		return "problematic_contracts"
	default:
		return pkg
	}
}

func capitalizeServiceName(pkg string) string {
	if pkg == "" {
		return "Service"
	}
	return strings.ToUpper(pkg[:1]) + pkg[1:] + "Service"
}

func ensureServiceFile(appDir, packageDir, protoPackage string) error {
	path := filepath.Join(appDir, "service.go")
	if _, err := os.Stat(path); err == nil {
		hasImpl, _ := checkImplementationStruct(path)
		if hasImpl {
			return nil
		}
	}

	serviceName := capitalizeServiceName(protoPackage)
	content := fmt.Sprintf(`package %s

import (
	pb "github.com/DACA-Project/daca-api/internal/pb/%s"
)

type Service interface {
	// TODO: Define interface
}

type Implementation struct {
	pb.Unimplemented%sServer
	svc Service
}

func NewImplementation(svc Service) *Implementation {
	return &Implementation{svc: svc}
}
`, packageDir, protoPackage, serviceName)

	return os.WriteFile(path, []byte(content), 0o644)
}

func checkImplementationStruct(filename string) (bool, error) {
	fset := token.NewFileSet()
	node, err := parser.ParseFile(fset, filename, nil, parser.ParseComments)
	if err != nil {
		return false, err
	}
	for _, decl := range node.Decls {
		if gd, isGenDecl := decl.(*ast.GenDecl); isGenDecl && gd.Tok == token.TYPE {
			for _, spec := range gd.Specs {
				if ts, isTypeSpec := spec.(*ast.TypeSpec); isTypeSpec &&
					ts.Name.Name == "Implementation" {
					return true, nil
				}
			}
		}
	}
	return false, nil
}

func generateImplementationStub(m RPCMethod) (bool, error) {
	pkgDir := determinePackageDirectory(m.Package)
	appDir := filepath.Join("internal", "app", pkgDir)

	if mkdirErr := os.MkdirAll(appDir, 0o755); mkdirErr != nil {
		return false, fmt.Errorf("mkdir: %w", mkdirErr)
	}

	if exists := checkMethodExistsInPackage(appDir, m.Name); exists {
		return true, nil
	}

	filename := filepath.Join(appDir, toSnakeCase(m.Name)+".go")
	if _, statErr := os.Stat(filename); statErr == nil {
		return true, nil
	}

	if ensureErr := ensureServiceFile(appDir, pkgDir, m.Package); ensureErr != nil {
		return false, fmt.Errorf("ensure service: %w", ensureErr)
	}

	content := generateFileContent(m, pkgDir)
	return false, os.WriteFile(filename, []byte(content), 0o644)
}

func checkMethodExistsInPackage(dir, method string) bool {
	files, _ := filepath.Glob(filepath.Join(dir, "*.go"))
	for _, f := range files {
		if exists, _ := methodExistsInFile(f, method); exists {
			return true
		}
	}
	return false
}

func methodExistsInFile(path, method string) (bool, error) {
	fset := token.NewFileSet()
	node, err := parser.ParseFile(fset, path, nil, parser.AllErrors)
	if err != nil {
		return false, err
	}
	for _, d := range node.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv != nil && fn.Name.Name == method {
			return true, nil
		}
	}
	return false, nil
}

func generateFileContent(m RPCMethod, pkg string) string {
	return fmt.Sprintf(`package %s

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/pb/%s"
	"github.com/rs/zerolog/log"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (i *Implementation) %s(ctx context.Context, req *pb.%s) (*pb.%s, error) {
	log.Info().
		Str("method", "%s").
		Str("service", "%s").
		Msg("RPC method called")

	return nil, status.Errorf(codes.Unimplemented, "%s not implemented")
}
`, pkg, m.Package, m.Name, m.RequestType, m.ResponseType, m.Name, m.Service, m.Name)
}

func toSnakeCase(str string) string {
	var out []rune
	for i, r := range str {
		if i > 0 && 'A' <= r && r <= 'Z' {
			out = append(out, '_')
		}
		out = append(out, r)
	}
	return strings.ToLower(string(out))
}
