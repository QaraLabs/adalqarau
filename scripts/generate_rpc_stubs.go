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
		_, _ = fmt.Fprint(os.Stderr, "Usage: go run generate_rpc_stubs.go <proto_dir>\n")
		os.Exit(1)
	}

	protoDir := os.Args[1]
	if err := generateRPCStubs(protoDir); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func generateRPCStubs(protoDir string) error {
	return filepath.Walk(protoDir, func(path string, _ os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !strings.HasSuffix(path, ".proto") {
			return nil
		}

		return processProtoFile(path)
	})
}

func processProtoFile(protoPath string) error {
	methods, err := parseProtoFile(protoPath)
	if err != nil {
		return fmt.Errorf("failed to parse proto file %s: %w", protoPath, err)
	}

	for _, method := range methods {
		if stubErr := generateImplementationStub(method); stubErr != nil {
			return fmt.Errorf(
				"failed to generate stub for %s.%s: %w",
				method.Service,
				method.Name,
				stubErr,
			)
		}
	}

	return nil
}

func parseProtoFile(protoPath string) ([]RPCMethod, error) {
	file, err := os.Open(protoPath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var methods []RPCMethod
	var currentService string
	var currentFullPackage string // Renamed from currentPackage to store the full versioned name

	scanner := bufio.NewScanner(file)
	serviceRegex := regexp.MustCompile(`^\s*service\s+(\w+)\s*{`)
	rpcRegex := regexp.MustCompile(
		`^\s*rpc\s+(\w+)\s*\(\s*([\w.]+)\s*\)\s*returns\s*\(\s*([\w.]+)\s*\)`,
	)
	packageRegex := regexp.MustCompile(`^\s*package\s+([\w.]+);`)

	for scanner.Scan() {
		line := scanner.Text()

		if matches := packageRegex.FindStringSubmatch(line); matches != nil {
			currentFullPackage = matches[1] // e.g., auth.v1, contract_diff.v1
		}

		if matches := serviceRegex.FindStringSubmatch(line); matches != nil {
			currentService = matches[1]
		}

		if matches := rpcRegex.FindStringSubmatch(line); matches != nil && currentService != "" {
			basePackage := getBasePackageName(currentFullPackage) // Get base package name
			methods = append(methods, RPCMethod{
				Name:         matches[1],
				RequestType:  matches[2],
				ResponseType: matches[3],
				Service:      currentService,
				Package:      basePackage, // Store the base package name (e.g., "auth")
			})
		}
	}

	return methods, scanner.Err()
}

// getBasePackageName extracts the base package name from a full package name (e.g., "auth.v1" -> "auth").
func getBasePackageName(fullPackageName string) string {
	re := regexp.MustCompile(`^([^.]+)(\.v[0-9]+)?$`) // Matches "name" or "name.v1"
	matches := re.FindStringSubmatch(fullPackageName)
	if len(matches) > 1 {
		// If fullPackageName is something like "google.protobuf", it should return that.
		// The regex is designed to extract the first part before a potential ".v1" like suffix.
		// For "auth.v1", matches[1] is "auth".
		// For "shared.v1", matches[1] is "shared".
		// For "google.protobuf", matches[1] is "google" if the regex was just ([^.]+)
		// Let's adjust regex to be more specific for ".v<number>" or return the part before the first dot if no version.
		// Or, more simply, if it ends with .v<number>, strip it.
		versionSuffixRegex := regexp.MustCompile(`(.+)\.v[0-9]+$`)
		suffixMatches := versionSuffixRegex.FindStringSubmatch(fullPackageName)
		if len(suffixMatches) > 1 {
			return suffixMatches[1] // "auth" from "auth.v1"
		}
	}
	// Fallback for packages without a .v<num> suffix, or if the regex doesn't match as expected.
	// This could be just the name itself if it's not versioned in the "package" directive in that style.
	// e.g. if a package is just "package google.protobuf", this will return "google.protobuf"
	return fullPackageName
}

func determinePackageDirectory(
	packageName string,
) string { // packageName here is the base package name
	// Handle specific package naming inconsistencies
	switch packageName {
	case "dumping_contract":
		return "dumping_contracts"
	case "problematic_contract":
		return "problematic_contracts"
	default:
		return packageName
	}
}

func ensureServiceFile(
	appDir, packageDir, protoPackage string,
) error { // protoPackage here is the base package name
	serviceFilePath := filepath.Join(appDir, "service.go")

	// Check if service.go already exists
	if _, err := os.Stat(serviceFilePath); err == nil {
		// File exists, check if it has the Implementation struct
		hasImpl, implErr := checkImplementationStruct(serviceFilePath)
		if implErr != nil {
			return implErr
		}
		if hasImpl {
			return nil // Already has Implementation struct
		}
	}

	// Generate service.go content
	serviceName := capitalizeServiceName(protoPackage)
	content := fmt.Sprintf(`package %s

import (
	pb "github.com/DACA-Project/daca-api/internal/pb/%s"
)

type Service interface {
	// TODO: Add service interface methods
}

type Implementation struct {
	pb.Unimplemented%sServer
	svc Service
}

func NewImplementation(svc Service) *Implementation {
	return &Implementation{
		svc: svc,
	}
}
`, packageDir, protoPackage, serviceName)

	if err := os.WriteFile(serviceFilePath, []byte(content), 0644); err != nil {
		return err
	}

	_, _ = fmt.Fprintf(os.Stdout, "Generated service file: %s\n", serviceFilePath)
	return nil
}

func checkImplementationStruct(filename string) (bool, error) {
	fset := token.NewFileSet()
	node, err := parser.ParseFile(fset, filename, nil, parser.ParseComments)
	if err != nil {
		return false, err
	}

	for _, decl := range node.Decls {
		if genDecl, ok := decl.(*ast.GenDecl); ok && genDecl.Tok == token.TYPE {
			for _, spec := range genDecl.Specs {
				if typeSpec, typeOk := spec.(*ast.TypeSpec); typeOk {
					if typeSpec.Name.Name == "Implementation" {
						return true, nil
					}
				}
			}
		}
	}

	return false, nil
}

func generateImplementationStub(method RPCMethod) error {
	// Determine the correct package directory
	// method.Package is already the base package name (e.g., "auth")
	packageDir := determinePackageDirectory(method.Package)
	appDir := filepath.Join("internal", "app", packageDir)

	// Create directory if it doesn't exist
	if err := os.MkdirAll(appDir, 0755); err != nil {
		return fmt.Errorf("failed to create directory %s: %w", appDir, err)
	}

	// Check if method is already implemented in existing files
	if methodExists, err := checkMethodExistsInPackage(appDir, method.Name); err != nil {
		return err
	} else if methodExists {
		_, _ = fmt.Fprintf(os.Stdout, "Method %s already implemented in package %s, skipping\n", method.Name, packageDir)
		return nil
	}

	// Convert RPC name to snake_case for filename
	filename := toSnakeCase(method.Name) + ".go"
	filePath := filepath.Join(appDir, filename)

	// Check if file already exists
	if _, err := os.Stat(filePath); err == nil {
		_, _ = fmt.Fprintf(os.Stdout, "File %s already exists, skipping\n", filePath)
		return nil
	}

	// Ensure service.go exists with Implementation struct
	// method.Package is the base package name (e.g., "auth")
	if err := ensureServiceFile(appDir, packageDir, method.Package); err != nil {
		return fmt.Errorf("failed to ensure service file: %w", err)
	}

	content := generateFileContent(method, packageDir)

	if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
		return err
	}

	_, _ = fmt.Fprintf(os.Stdout, "Generated stub: %s\n", filePath)
	return nil
}

func checkMethodExistsInPackage(packageDir string, methodName string) (bool, error) {
	files, err := filepath.Glob(filepath.Join(packageDir, "*.go"))
	if err != nil {
		return false, err
	}

	for _, file := range files {
		exists, existsErr := methodExistsInFile(file, methodName)
		if existsErr != nil {
			return false, existsErr
		}
		if exists {
			return true, nil
		}
	}

	return false, nil
}

func methodExistsInFile(filename string, methodName string) (bool, error) {
	fset := token.NewFileSet()
	node, err := parser.ParseFile(fset, filename, nil, parser.ParseComments)
	if err != nil {
		return false, err
	}

	for _, decl := range node.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok {
			if fn.Recv != nil && fn.Name.Name == methodName {
				// Check if it's a method with receiver (likely our implementation)
				return true, nil
			}
		}
	}

	return false, nil
}

func generateFileContent(method RPCMethod, packageDir string) string {
	// method.Package is the base package name (e.g., "auth")
	return fmt.Sprintf(`package %s

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/pb/%s"
	"github.com/rs/zerolog/log"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// %s implements the %s RPC method
func (i *Implementation) %s(
	ctx context.Context,
	req *pb.%s,
) (*pb.%s, error) {
	// TODO: Implement %s logic
	log.Info().
		Str("method", "%s").
		Str("service", "%s").
		Msg("RPC method called")

	return nil, status.Errorf(codes.Unimplemented, "%s method not implemented")
}
`, packageDir, method.Package, method.Name, method.Name, method.Name, method.RequestType, method.ResponseType, method.Name, method.Name, method.Service, method.Name)
}

func toSnakeCase(str string) string {
	var result []rune
	for i, r := range str {
		if i > 0 && 'A' <= r && r <= 'Z' {
			result = append(result, '_')
		}
		result = append(result, r)
	}
	return strings.ToLower(string(result))
}

func capitalizeServiceName(packageName string) string { // packageName here is the base package name
	// Convert package name to proper service name
	switch packageName {
	case "auth":
		return "AuthService"
	case "contract_diff":
		return "ContractDiffService"
	case "customer_supplier_pair":
		return "CustomerSupplierPairService"
	case "dumping_contract":
		return "DumpingContractService"
	case "problematic_contract":
		return "ProblematicContractService"
	case "unload_excel":
		return "UnloadExcelService"
	default:
		// Fallback: capitalize first letter and add Service
		if len(packageName) == 0 {
			return "Service"
		}
		return strings.ToUpper(string(packageName[0])) + packageName[1:] + "Service"
	}
}
