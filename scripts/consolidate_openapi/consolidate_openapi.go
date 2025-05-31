// Package main consolidates Swagger 2.0 files into a single OpenAPI 3.0 specification.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"errors"

	"github.com/rs/zerolog/log"
	"gopkg.in/yaml.v3"
)

// SwaggerSpec represents a Swagger 2.0 specification structure.
type SwaggerSpec struct {
	Swagger     string                                 `json:"swagger"`
	Info        SwaggerInfo                            `json:"info"`
	Paths       map[string]map[string]SwaggerOperation `json:"paths"`
	Definitions map[string]interface{}                 `json:"definitions"`
	Tags        []SwaggerTag                           `json:"tags,omitempty"`
}

type SwaggerInfo struct {
	Title   string `json:"title"`
	Version string `json:"version"`
}

type SwaggerOperation struct {
	Tags        []string                   `json:"tags,omitempty"`
	Summary     string                     `json:"summary,omitempty"`
	Description string                     `json:"description,omitempty"`
	OperationID string                     `json:"operationId,omitempty"`
	Parameters  []SwaggerParameter         `json:"parameters,omitempty"`
	Responses   map[string]SwaggerResponse `json:"responses,omitempty"`
}

type SwaggerParameter struct {
	Name        string      `json:"name"`
	In          string      `json:"in"`
	Required    bool        `json:"required,omitempty"`
	Type        string      `json:"type,omitempty"`
	Schema      interface{} `json:"schema,omitempty"`
	Description string      `json:"description,omitempty"`
}

type SwaggerResponse struct {
	Description string      `json:"description"`
	Schema      interface{} `json:"schema,omitempty"`
}

type SwaggerTag struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

// OpenAPISpec represents an OpenAPI 3.0 specification structure.
type OpenAPISpec struct {
	OpenAPI    string                                 `yaml:"openapi"`
	Info       OpenAPIInfo                            `yaml:"info"`
	Paths      map[string]map[string]OpenAPIOperation `yaml:"paths"`
	Components OpenAPIComponents                      `yaml:"components"`
	Tags       []OpenAPITag                           `yaml:"tags,omitempty"`
}

type OpenAPIInfo struct {
	Title   string `yaml:"title"`
	Version string `yaml:"version"`
}

type OpenAPIOperation struct {
	Tags        []string                   `yaml:"tags,omitempty"`
	Summary     string                     `yaml:"summary,omitempty"`
	Description string                     `yaml:"description,omitempty"`
	OperationID string                     `yaml:"operationId,omitempty"`
	Parameters  []OpenAPIParameter         `yaml:"parameters,omitempty"`
	RequestBody *OpenAPIRequestBody        `yaml:"requestBody,omitempty"`
	Responses   map[string]OpenAPIResponse `yaml:"responses"`
}

type OpenAPIParameter struct {
	Name        string      `yaml:"name"`
	In          string      `yaml:"in"`
	Required    bool        `yaml:"required,omitempty"`
	Schema      interface{} `yaml:"schema,omitempty"`
	Description string      `yaml:"description,omitempty"`
}

type OpenAPIRequestBody struct {
	Content  map[string]OpenAPIMediaType `yaml:"content"`
	Required bool                        `yaml:"required,omitempty"`
}

type OpenAPIMediaType struct {
	Schema interface{} `yaml:"schema"`
}

type OpenAPIResponse struct {
	Description string                      `yaml:"description"`
	Content     map[string]OpenAPIMediaType `yaml:"content,omitempty"`
}

type OpenAPIComponents struct {
	Schemas map[string]interface{} `yaml:"schemas"`
}

type OpenAPITag struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description,omitempty"`
}

func convertOperation(swagger SwaggerOperation) OpenAPIOperation {
	operation := OpenAPIOperation{
		Tags:        swagger.Tags,
		Summary:     swagger.Summary,
		Description: swagger.Description,
		OperationID: swagger.OperationID,
		Responses:   make(map[string]OpenAPIResponse),
	}

	// Convert parameters
	var bodyParam *SwaggerParameter
	for _, param := range swagger.Parameters {
		if param.In == "body" {
			bodyParam = &param
		} else {
			operation.Parameters = append(operation.Parameters, OpenAPIParameter{
				Name:        param.Name,
				In:          param.In,
				Required:    param.Required,
				Schema:      param.Schema,
				Description: param.Description,
			})
		}
	}

	// Convert body parameter to requestBody
	if bodyParam != nil {
		operation.RequestBody = &OpenAPIRequestBody{
			Content: map[string]OpenAPIMediaType{
				"application/json": {
					Schema: bodyParam.Schema,
				},
			},
			Required: bodyParam.Required,
		}
	}

	// Convert responses
	for code, response := range swagger.Responses {
		openAPIResponse := OpenAPIResponse{
			Description: response.Description,
		}

		if response.Schema != nil {
			openAPIResponse.Content = map[string]OpenAPIMediaType{
				"application/json": {
					Schema: response.Schema,
				},
			}
		}

		operation.Responses[code] = openAPIResponse
	}

	// Add default error response if not present
	if _, exists := operation.Responses["default"]; !exists {
		operation.Responses["default"] = OpenAPIResponse{
			Description: "Default error response",
			Content: map[string]OpenAPIMediaType{
				"application/json": {
					Schema: map[string]interface{}{
						"$ref": "#/components/schemas/Status",
					},
				},
			},
		}
	}

	return operation
}

func main() {
	if err := consolidateOpenAPI(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func consolidateOpenAPI() error {
	// Find all swagger files
	swaggerFiles, err := filepath.Glob("internal/pb/*/v1/*.swagger.json")
	if err != nil {
		return fmt.Errorf("error finding swagger files: %w", err)
	}

	if len(swaggerFiles) == 0 {
		return errors.New("no swagger files found in internal/pb/*/v1/*.swagger.json")
	}

	log.Info().Int("count", len(swaggerFiles)).Msg("Found swagger files")

	// Initialize consolidated OpenAPI spec
	consolidatedSpec := &OpenAPISpec{
		OpenAPI: "3.0.3",
		Info: OpenAPIInfo{
			Title:   "DACA API",
			Version: "1.0.0",
		},
		Paths: make(map[string]map[string]OpenAPIOperation),
		Components: OpenAPIComponents{
			Schemas: make(map[string]interface{}),
		},
		Tags: []OpenAPITag{},
	}

	// Process all swagger files
	if err = processSwaggerFiles(swaggerFiles, consolidatedSpec); err != nil {
		return err
	}

	// Write consolidated OpenAPI spec
	return writeConsolidatedSpec(consolidatedSpec)
}

func processSwaggerFiles(swaggerFiles []string, consolidatedSpec *OpenAPISpec) error {
	var allTags []OpenAPITag
	tagMap := make(map[string]bool)

	// Process each swagger file
	for _, swaggerFile := range swaggerFiles {
		log.Info().Str("file", swaggerFile).Msg("Processing swagger file")

		if processErr := processSwaggerFile(swaggerFile, consolidatedSpec, &allTags, tagMap); processErr != nil {
			return processErr
		}
	}

	// Sort tags by name for consistency
	sort.Slice(allTags, func(i, j int) bool {
		return allTags[i].Name < allTags[j].Name
	})
	consolidatedSpec.Tags = allTags

	return nil
}

func processSwaggerFile(swaggerFile string, consolidatedSpec *OpenAPISpec,
	allTags *[]OpenAPITag, tagMap map[string]bool) error {
	data, readErr := os.ReadFile(swaggerFile)
	if readErr != nil {
		return fmt.Errorf("error reading %s: %w", swaggerFile, readErr)
	}

	var swagger SwaggerSpec
	if unmarshalErr := json.Unmarshal(data, &swagger); unmarshalErr != nil {
		return fmt.Errorf("error parsing %s: %w", swaggerFile, unmarshalErr)
	}

	// Convert and merge paths
	for path, methods := range swagger.Paths {
		if consolidatedSpec.Paths[path] == nil {
			consolidatedSpec.Paths[path] = make(map[string]OpenAPIOperation)
		}

		for method, operation := range methods {
			consolidatedSpec.Paths[path][method] = convertOperation(operation)
		}
	}

	// Merge schemas (definitions)
	for name, schema := range swagger.Definitions {
		consolidatedSpec.Components.Schemas[name] = schema
	}

	// Collect tags
	for _, tag := range swagger.Tags {
		if !tagMap[tag.Name] {
			*allTags = append(*allTags, OpenAPITag(tag))
			tagMap[tag.Name] = true
		}
	}

	return nil
}

func writeConsolidatedSpec(consolidatedSpec *OpenAPISpec) error {
	outputFile := "api/swagger/openapi.yaml"
	yamlData, marshalErr := yaml.Marshal(consolidatedSpec)
	if marshalErr != nil {
		return fmt.Errorf("error marshaling to YAML: %w", marshalErr)
	}

	// Add header comment
	header := "# Generated with protoc-gen-openapi\n# https://github.com/google/gnostic/tree/master/cmd/protoc-gen-openapi\n\n"
	finalYaml := header + string(yamlData)

	if writeErr := os.WriteFile(outputFile, []byte(finalYaml), 0644); writeErr != nil {
		return fmt.Errorf("error writing %s: %w", outputFile, writeErr)
	}

	log.Info().
		Str("file", outputFile).
		Int("paths", len(consolidatedSpec.Paths)).
		Int("schemas", len(consolidatedSpec.Components.Schemas)).
		Msg("Successfully generated OpenAPI specification")

	return nil
}
