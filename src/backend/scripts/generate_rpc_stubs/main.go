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

// featureHandlers names the feature package that holds each proto package's
// Connect handler. A feature keeps its handler next to its use cases, so its
// stub files carry a handler_ prefix and only methods on Handler count as
// implementing an RPC: Service has methods of the same names.
var featureHandlers = map[string]string{
	"admin.v1":        "admin",
	"auth.v1":         "auth",
	"telegram.v1":     "telegram",
	"unload_excel.v1": "exports",
}

// handlerLocation says where a service's Connect handler lives.
type handlerLocation struct {
	Dir        string
	Package    string
	EntryFile  string
	Receiver   string
	FilePrefix string
	// ReceiverOnly limits the implementation check to methods on Receiver.
	ReceiverOnly bool
}

func locateHandler(service ServiceInfo) handlerLocation {
	if feature, ok := featureHandlers[service.Package]; ok {
		return handlerLocation{
			Dir:          filepath.Join("internal", feature),
			Package:      feature,
			EntryFile:    "handler.go",
			Receiver:     "Handler",
			FilePrefix:   "handler_",
			ReceiverOnly: true,
		}
	}
	dirName := getServiceDirName(service.Package, service.Name)
	return handlerLocation{
		Dir:       filepath.Join("internal", "app", dirName),
		Package:   dirName,
		EntryFile: "service.go",
		Receiver:  "Implementation",
	}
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
		location := locateHandler(*service)

		if !isServiceDirectoryValid(location) {
			markAllMethodsUnimplemented(&service.Methods)
			continue
		}

		checkMethodImplementations(location, &service.Methods)
	}
}

func isServiceDirectoryValid(location handlerLocation) bool {
	if _, err := os.Stat(location.Dir); os.IsNotExist(err) {
		return false
	}

	serviceFile := filepath.Join(location.Dir, location.EntryFile)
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

func checkMethodImplementations(location handlerLocation, methods *[]ServiceMethod) {
	for j := range *methods {
		(*methods)[j].IsImplemented = isMethodImplemented(location, (*methods)[j].Name)
	}
}

func isMethodImplemented(location handlerLocation, methodName string) bool {
	// First check the conventional snake_case file
	methodFile := filepath.Join(location.Dir, location.FilePrefix+toSnakeCase(methodName)+".go")
	if _, err := os.Stat(methodFile); err == nil {
		if hasMethodImplementation(methodFile, location, methodName) {
			return true
		}
	}

	// If not found, check all .go files in the directory
	files, err := filepath.Glob(filepath.Join(location.Dir, "*.go"))
	if err != nil {
		return false
	}

	for _, file := range files {
		if hasMethodImplementation(file, location, methodName) {
			return true
		}
	}

	return false
}

func hasMethodImplementation(filename string, location handlerLocation, methodName string) bool {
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
			if funcDecl.Recv != nil && funcDecl.Name.Name == methodName &&
				(!location.ReceiverOnly || receiverName(funcDecl) == location.Receiver) {
				return true
			}
		}
	}

	return false
}

// receiverName returns the type a method is declared on.
func receiverName(funcDecl *ast.FuncDecl) string {
	expression := funcDecl.Recv.List[0].Type
	if star, ok := expression.(*ast.StarExpr); ok {
		expression = star.X
	}
	if identifier, ok := expression.(*ast.Ident); ok {
		return identifier.Name
	}
	return ""
}

func generateServiceStubs(service ServiceInfo) (int, error) {
	location := locateHandler(service)

	// Create directory if it doesn't exist
	if err := os.MkdirAll(location.Dir, 0o755); err != nil {
		return 0, err
	}

	generated := 0

	// Generate the handler entry file if it doesn't exist
	serviceFile := filepath.Join(location.Dir, location.EntryFile)
	if _, err := os.Stat(serviceFile); os.IsNotExist(err) {
		if serviceErr := generateServiceFile(serviceFile, location, service); serviceErr != nil {
			return 0, serviceErr
		}
		fmt.Fprintf(os.Stderr, "INFO: 📝 Created service file: %s\n", serviceFile)
	}

	// Generate method implementations
	for _, method := range service.Methods {
		if !method.IsImplemented {
			methodFile := filepath.Join(location.Dir, location.FilePrefix+toSnakeCase(method.Name)+".go")
			if err := generateMethodFile(methodFile, location, service, method); err != nil {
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

// featureHandlerTemplate needs no service import: the use cases share the package.
const featureHandlerTemplate = `package {{.DirName}}

import (
	pb "{{.GoPackage}}"
)

type Handler struct {
	pb.Unimplemented{{.ServiceName}}Server
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}
`

func generateServiceFile(filename string, location handlerLocation, service ServiceInfo) error {
	text := serviceTemplate
	if location.ReceiverOnly {
		text = featureHandlerTemplate
	}
	tmpl := template.Must(template.New("service").Parse(text))

	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	data := struct {
		DirName        string
		ServiceName    string
		ServiceDirName string
		GoPackage      string
		ServiceImport  string
	}{
		DirName:        location.Package,
		ServiceName:    service.Name,
		ServiceDirName: location.Package,
		GoPackage:      service.GoPackage,
		ServiceImport: fmt.Sprintf(
			"github.com/QaraLabs/adalqarau/src/backend/internal/service/%s",
			location.Package,
		),
	}

	return tmpl.Execute(file, data)
}

const methodTemplate = `package {{.DirName}}

import (
	"context"

	pb "{{.GoPackage}}"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
)

func (i *{{.Receiver}}) {{.MethodName}}(
	ctx context.Context,
	req *pb.{{.RequestType}},
) (*pb.{{.ResponseType}}, error) {
	const op = "{{.DirName}}.{{.Receiver}}.{{.MethodName}}"

	// TODO: Implement {{.MethodName}} logic
	// Replace this placeholder with actual implementation

	return nil, apperror.Wrap(
		op,
		nil,
		apperror.ReasonUnexpectedError,
		apperror.Internal,
	)
}
`

func generateMethodFile(filename string, location handlerLocation, service ServiceInfo, method ServiceMethod) error {
	tmpl := template.Must(template.New("method").Parse(methodTemplate))

	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	data := struct {
		DirName      string
		Receiver     string
		MethodName   string
		RequestType  string
		ResponseType string
		GoPackage    string
	}{
		DirName:      location.Package,
		Receiver:     location.Receiver,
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
