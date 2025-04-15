package main

import (
	"fmt"
	"net/http"
	"path/filepath"

	"github.com/rs/zerolog/log"
)

func serveSwaggerUI() {
	swaggerDir := "./api/swagger"

	// Custom handler for serving a custom swagger-initializer.js with enhanced configuration
	http.HandleFunc("/swagger/swagger-initializer.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/javascript")

		// Enhanced swagger initializer with better UI options
		initializerJS := `window.onload = function() {
  window.ui = SwaggerUIBundle({
    urls: [
      { url: "/swagger/openapi.yaml", name: "DACA API" }
    ],
    dom_id: '#swagger-ui',
    deepLinking: true,
    displayRequestDuration: true,
    defaultModelsExpandDepth: 3,
    defaultModelExpandDepth: 3,
    filter: true,
    showExtensions: true,
    showCommonExtensions: true,
    tryItOutEnabled: true,
    operationsSorter: "alpha",
    tagsSorter: "alpha",
    persistAuthorization: true,
    presets: [
      SwaggerUIBundle.presets.apis,
      SwaggerUIStandalonePreset
    ],
    plugins: [
      SwaggerUIBundle.plugins.DownloadUrl
    ],
    layout: "StandaloneLayout",
    docExpansion: "list",
    syntaxHighlight: {
      activate: true,
      theme: "agate"
    }
  });
};`

		fmt.Fprint(w, initializerJS)
	})

	// Custom handler for serving a custom index.html with better styling
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Serve default index.html for the root path
		if r.URL.Path != "/" {
			http.FileServer(http.Dir(filepath.Join(swaggerDir, "ui"))).ServeHTTP(w, r)
			return
		}

		w.Header().Set("Content-Type", "text/html")
		indexHTML := `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <title>DACA API Documentation</title>
  <link rel="stylesheet" type="text/css" href="/swagger/ui/swagger-ui.css" />
  <link rel="icon" type="image/png" href="/swagger/ui/favicon-32x32.png" sizes="32x32" />
  <link rel="icon" type="image/png" href="/swagger/ui/favicon-16x16.png" sizes="16x16" />
  <style>
    html { box-sizing: border-box; overflow: -moz-scrollbars-vertical; overflow-y: scroll; }
    *, *:before, *:after { box-sizing: inherit; }
    body { margin: 0; padding: 0; }
    .swagger-ui .topbar { background-color: #1f69c0; }
    .swagger-ui .info h2.title { font-weight: bold; }
    .swagger-ui .scheme-container { background-color: #f2f2f2; box-shadow: 0 1px 2px 0 rgba(0,0,0,.15); }
    .swagger-ui .btn.authorize { background-color: #1f69c0; }
    .swagger-ui .opblock.opblock-get { background: rgba(97,175,254,.1); }
    .swagger-ui .opblock.opblock-post { background: rgba(73,204,144,.1); }
    .swagger-ui .opblock.opblock-put { background: rgba(252,161,48,.1); }
    .swagger-ui .opblock.opblock-delete { background: rgba(249,62,62,.1); }
  </style>
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="/swagger/ui/swagger-ui-bundle.js"></script>
  <script src="/swagger/ui/swagger-ui-standalone-preset.js"></script>
  <script src="/swagger/swagger-initializer.js"></script>
</body>
</html>`

		fmt.Fprint(w, indexHTML)
	})

	// Regular static file serving for other assets
	http.Handle("/swagger/", http.StripPrefix("/swagger/", http.FileServer(http.Dir(swaggerDir))))

	log.Info().Msgf("Swagger server running on :%d", swaggerPort)
	if err := http.ListenAndServe(fmt.Sprintf(":%d", swaggerPort), nil); err != nil {
		log.Fatal().Err(err).Msg("Failed to start Swagger server")
	}
}
