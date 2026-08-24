package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"text/template"
)

// Constants for magic numbers.
const (
	minPackageMatchGroups   = 2
	minGoPackageMatchGroups = 2
)

// ServiceMethod represents a gRPC service method.
type ServiceMethod struct {
	Name          string
	Service       string
	Package       string
	RequestType   string
	ResponseType  string
	IsImplemented bool
}

// ServiceInfo represents a gRPC service.
type ServiceInfo struct {
	Name      string
	Package   string
	Methods   []ServiceMethod
	GoPackage string
}

func main() {
	if err := generateRPCStubs(); err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: generate RPC stubs: %v\n", err)
		os.Exit(1)
	}
}

func generateRPCStubs() error {
	fmt.Fprintf(os.Stderr, "INFO: 🔧 Analyzing protobuf files for RPC services...\n")

	// Find all protobuf files
	protoFiles, err := findProtoFiles("../protobuf/api")
	if err != nil {
		return fmt.Errorf("find proto files: %w", err)
	}

	// Parse services from proto files
	services, err := parseServices(protoFiles)
	if err != nil {
		return fmt.Errorf("parse services: %w", err)
	}

	if len(services) == 0 {
		fmt.Fprintf(os.Stderr, "INFO: ℹ️  No gRPC services found\n")
		return nil
	}

	// Check which methods are already implemented
	checkImplementations(services)

	// Generate stubs for missing implementations
	generated := 0
	for _, service := range services {
		count, generateErr := generateServiceStubs(service)
		if generateErr != nil {
			return fmt.Errorf(
				"generate stubs for service %s: %w",
				service.Name,
				generateErr,
			)
		}
		generated += count
	}

	if generated > 0 {
		fmt.Fprintf(os.Stderr, "INFO: ✅ Generated RPC method stubs: %d\n", generated)
		return nil
	}

	fmt.Fprintf(os.Stderr, "INFO: ℹ️  All RPC methods are already implemented\n")
	return nil
}

func findProtoFiles(dir string) ([]string, error) {
	var files []string

	err := filepath.WalkDir(dir, func(path string, _ fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if strings.HasSuffix(path, ".proto") {
			files = append(files, path)
		}

		return nil
	})

	return files, err
}

func parseServices(protoFiles []string) ([]ServiceInfo, error) {
	var services []ServiceInfo

	for _, file := range protoFiles {
		fileServices, err := parseProtoFile(file)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", file, err)
		}
		for _, service := range fileServices {
			fmt.Fprintf(os.Stderr, "INFO: 🔍 Found service: %s (methods: %d)\n",
				service.Name, len(service.Methods))
		}
		services = append(services, fileServices...)
	}

	return services, nil
}

func parseProtoFile(filename string) ([]ServiceInfo, error) {
	content, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	text := string(content)
	var services []ServiceInfo

	// Extract package name
	packageRegex := regexp.MustCompile(`package\s+([^;]+);`)
	packageMatch := packageRegex.FindStringSubmatch(text)
	if len(packageMatch) < minPackageMatchGroups {
		return services, nil // No package, skip
	}
	packageName := packageMatch[1]

	// Extract go_package
	goPackageRegex := regexp.MustCompile(`option\s+go_package\s*=\s*"([^"]+)";`)
	goPackageMatch := goPackageRegex.FindStringSubmatch(text)
	goPackage := ""
	if len(goPackageMatch) >= minGoPackageMatchGroups {
		goPackage = goPackageMatch[1]
	}

	// Extract services - use a better approach to handle nested braces
	serviceRegex := regexp.MustCompile(`(?s)service\s+(\w+)\s*\{`)
	serviceMatches := serviceRegex.FindAllStringSubmatch(text, -1)
	serviceLocs := serviceRegex.FindAllStringIndex(text, -1)

	for i, serviceMatch := range serviceMatches {
		serviceName := serviceMatch[1]

		// Find the service body by matching braces
		if i >= len(serviceLocs) {
			continue
		}

		startPos := serviceLocs[i][1]                       // After the opening brace
		serviceBody := extractServiceBody(text, startPos-1) // Include the opening brace

		service := ServiceInfo{
			Name:      serviceName,
			Package:   packageName,
			GoPackage: goPackage,
		}

		// Extract RPC methods - improved regex to handle multi-line and complex syntax
		rpcRegex := regexp.MustCompile(
			`(?s)rpc\s+(\w+)\s*\(\s*(\w+)\s*\)\s*returns\s*\(\s*(\w+)\s*\)`,
		)
		rpcMatches := rpcRegex.FindAllStringSubmatch(serviceBody, -1)

		for _, rpcMatch := range rpcMatches {
			method := ServiceMethod{
				Name:         rpcMatch[1],
				Service:      serviceName,
				Package:      packageName,
				RequestType:  rpcMatch[2],
				ResponseType: rpcMatch[3],
			}
			service.Methods = append(service.Methods, method)
		}

		if len(service.Methods) > 0 {
			services = append(services, service)
		}
	}

	return services, nil
}

// extractServiceBody extracts the service body by matching braces.
func extractServiceBody(text string, startPos int) string {
	if startPos >= len(text) || text[startPos] != '{' {
		return ""
	}

	braceCount := 0
	i := startPos

	for i < len(text) {
		switch text[i] {
		case '{':
			braceCount++
		case '}':
			braceCount--
			if braceCount == 0 {
				return text[startPos+1 : i] // Return content between braces
			}
		}
		i++
	}

	return ""
}

func checkImplementations(services []ServiceInfo) {
	for i := range services {
		service := &services[i]
		appDir := fmt.Sprintf("internal/app/%s", getServiceDirName(service.Package, service.Name))

		if !isServiceDirectoryValid(appDir) {
			markAllMethodsUnimplemented(&service.Methods)
			continue
		}

		checkMethodImplementations(appDir, &service.Methods)
	}
}

func isServiceDirectoryValid(appDir string) bool {
	if _, err := os.Stat(appDir); os.IsNotExist(err) {
		return false
	}

	serviceFile := filepath.Join(appDir, "service.go")
	if _, err := os.Stat(serviceFile); os.IsNotExist(err) {
		return false
	}

	return true
}

func markAllMethodsUnimplemented(methods *[]ServiceMethod) {
	for j := range *methods {
		(*methods)[j].IsImplemented = false
	}
}

func checkMethodImplementations(appDir string, methods *[]ServiceMethod) {
	for j := range *methods {
		(*methods)[j].IsImplemented = isMethodImplemented(appDir, (*methods)[j].Name)
	}
}

func isMethodImplemented(appDir, methodName string) bool {
	// First check the conventional snake_case file
	methodFile := filepath.Join(appDir, toSnakeCase(methodName)+".go")
	if _, err := os.Stat(methodFile); err == nil {
		if hasMethodImplementation(methodFile, methodName) {
			return true
		}
	}

	// If not found, check all .go files in the directory
	files, err := filepath.Glob(filepath.Join(appDir, "*.go"))
	if err != nil {
		return false
	}

	for _, file := range files {
		if hasMethodImplementation(file, methodName) {
			return true
		}
	}

	return false
}

func hasMethodImplementation(filename, methodName string) bool {
	content, err := os.ReadFile(filename)
	if err != nil {
		return false
	}

	// Parse the Go file
	fset := token.NewFileSet()
	node, err := parser.ParseFile(fset, filename, content, parser.ParseComments)
	if err != nil {
		return false
	}

	// Look for the method implementation
	for _, decl := range node.Decls {
		if funcDecl, ok := decl.(*ast.FuncDecl); ok {
			if funcDecl.Recv != nil && funcDecl.Name.Name == methodName {
				return true
			}
		}
	}

	return false
}

func generateServiceStubs(service ServiceInfo) (int, error) {
	appDir := fmt.Sprintf("internal/app/%s", getServiceDirName(service.Package, service.Name))

	// Create directory if it doesn't exist
	if err := os.MkdirAll(appDir, 0o755); err != nil {
		return 0, err
	}

	generated := 0

	// Generate service.go if it doesn't exist
	serviceFile := filepath.Join(appDir, "service.go")
	if _, err := os.Stat(serviceFile); os.IsNotExist(err) {
		if serviceErr := generateServiceFile(serviceFile, service); serviceErr != nil {
			return 0, serviceErr
		}
		fmt.Fprintf(os.Stderr, "INFO: 📝 Created service file: %s\n", serviceFile)
	}

	// Generate method implementations
	for _, method := range service.Methods {
		if !method.IsImplemented {
			methodFile := filepath.Join(appDir, toSnakeCase(method.Name)+".go")
			if err := generateMethodFile(methodFile, service, method); err != nil {
				return 0, err
			}
			fmt.Fprintf(os.Stderr, "INFO: 📝 Created method file: %s\n", methodFile)
			generated++
		}
	}

	return generated, nil
}

const serviceTemplate = `package {{.DirName}}

import (
	pb "{{.GoPackage}}"
	"{{.ServiceImport}}"
)

type Implementation struct {
	pb.Unimplemented{{.ServiceName}}Server
	svc *{{.ServiceDirName}}.Service
}

func New{{.ServiceName}}Server(svc *{{.ServiceDirName}}.Service) *Implementation {
	return &Implementation{svc: svc}
}
`

func generateServiceFile(filename string, service ServiceInfo) error {
	tmpl := template.Must(template.New("service").Parse(serviceTemplate))

	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	serviceDirName := getServiceDirName(service.Package, service.Name)

	data := struct {
		DirName        string
		ServiceName    string
		ServiceDirName string
		GoPackage      string
		ServiceImport  string
	}{
		DirName:        serviceDirName,
		ServiceName:    service.Name,
		ServiceDirName: serviceDirName,
		GoPackage:      service.GoPackage,
		ServiceImport: fmt.Sprintf(
			"github.com/QaraLabs/adalqarau/src/backend/internal/service/%s",
			serviceDirName,
		),
	}

	return tmpl.Execute(file, data)
}

const methodTemplate = `package {{.DirName}}

import (
	"context"

	pb "{{.GoPackage}}"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

func (i *Implementation) {{.MethodName}}(
	ctx context.Context,
	req *pb.{{.RequestType}},
) (*pb.{{.ResponseType}}, error) {
	const op = "{{.DirName}}.Implementation.{{.MethodName}}"

	// TODO: Implement {{.MethodName}} logic
	// Replace this placeholder with actual implementation

	return nil, human_error.GetHumanErrorOrWrap(
		op,
		nil,
		"Метод {{.MethodName}} еще не реализован",
		human_error.Internal,
	)
}
`

func generateMethodFile(filename string, service ServiceInfo, method ServiceMethod) error {
	tmpl := template.Must(template.New("method").Parse(methodTemplate))

	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	data := struct {
		DirName      string
		MethodName   string
		RequestType  string
		ResponseType string
		GoPackage    string
	}{
		DirName:      getServiceDirName(service.Package, service.Name),
		MethodName:   method.Name,
		RequestType:  method.RequestType,
		ResponseType: method.ResponseType,
		GoPackage:    service.GoPackage,
	}

	return tmpl.Execute(file, data)
}

func getServiceDirName(packageName, serviceName string) string {
	if packageName == "indicators.v1" {
		if dir, ok := map[string]string{
			"AcceleratedPaymentsService":   "accelerated_payments",
			"AnomalousPricesService":       "anomalous_prices",
			"ContractFragmentationService": "contract_fragmentation",
			"ContractSumIncreaseService":   "contract_sum_increase",
			"JointBiddersService":          "joint_bidders",
			"MinimalDumpingService":        "minimal_dumping",
			"PartnershipIntensityService":  "partnership_intensity",
			"SuperDumpingService":          "super_dumping",
		}[serviceName]; ok {
			return dir
		}

		return "risk_indicators"
	}

	// Convert package name like "auth.v1" to "auth"
	parts := strings.Split(packageName, ".")
	return parts[0]
}

func toSnakeCase(s string) string {
	// Convert CamelCase to snake_case
	var result strings.Builder
	for i, r := range s {
		if i > 0 && r >= 'A' && r <= 'Z' {
			result.WriteByte('_')
		}
		result.WriteRune(r)
	}
	return strings.ToLower(result.String())
}
