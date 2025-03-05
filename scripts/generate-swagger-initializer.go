package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	// Change the directory to scan for YAML files.
	// If protoc-gen-openapi outputs a single YAML file (e.g. openapi.yaml) directly under ./api/swagger, update swaggerDir accordingly.
	swaggerDir := "./api/swagger"

	var urls []string
	err := filepath.WalkDir(swaggerDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		ext := filepath.Ext(d.Name())
		// Look for YAML files (both .yaml and .yml)
		if !d.IsDir() && (ext == ".yaml" || ext == ".yml") {
			relativePath, _ := filepath.Rel(swaggerDir, path)
			urls = append(urls, fmt.Sprintf(`{ url: "/swagger/%s", name: "%s" }`, relativePath, d.Name()))
		}
		return nil
	})

	if err != nil {
		fmt.Printf("Error walking through swagger directory: %v\n", err)
		os.Exit(1)
	}

	content := `window.onload = function() {
  window.ui = SwaggerUIBundle({
    urls: [
` + "\n" +
		"      " + joinStrings(urls, ",\n      ") + `
    ],
    dom_id: '#swagger-ui',
    deepLinking: true,
    presets: [
      SwaggerUIBundle.presets.apis,
      SwaggerUIStandalonePreset
    ],
    layout: "StandaloneLayout"
  });
};
`

	outputPath := "./api/swagger/ui/swagger-initializer.js"
	err = os.WriteFile(outputPath, []byte(content), 0644)
	if err != nil {
		fmt.Printf("Error writing swagger-initializer.js: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("swagger-initializer.js generated successfully.")
}

func joinStrings(elems []string, sep string) string {
	result := ""
	for i, elem := range elems {
		if i > 0 {
			result += sep
		}
		result += elem
	}
	return result
}
