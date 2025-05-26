package internal

import (
	_ "embed"
	"fmt"
	"net/http"
	"path/filepath"

	"github.com/DACA-Project/daca-api/config"
	"github.com/rs/zerolog/log"
)

const SwaggerPort = 7003

//go:embed swagger/initializer.js
var swaggerInitializerJS []byte

//go:embed swagger/index.html
var swaggerIndexHTML []byte

func ServeSwaggerUI() {
	swaggerDir := "./api/swagger"

	http.HandleFunc(
		"/swagger/swagger-initializer.js",
		func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/javascript")
			if _, err := w.Write(swaggerInitializerJS); err != nil {
				log.Error().Err(err).Msg("Failed to write swaggerInitializerJS")
			}
		},
	)

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.FileServer(http.Dir(filepath.Join(swaggerDir, "ui"))).ServeHTTP(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html")
		if _, err := w.Write(swaggerIndexHTML); err != nil {
			log.Error().Err(err).Msg("Failed to write swaggerIndexHTML")
		}
	})

	http.Handle("/swagger/", http.StripPrefix("/swagger/", http.FileServer(http.Dir(swaggerDir))))

	log.Info().Msgf("Swagger server running on :%d", SwaggerPort)
	srv := &http.Server{
		Addr:              fmt.Sprintf(":%d", SwaggerPort),
		Handler:           http.DefaultServeMux,
		ReadHeaderTimeout: config.HTTPServerReadHeaderTimeout,
		ReadTimeout:       config.HTTPServerReadTimeout,
		WriteTimeout:      config.HTTPServerWriteTimeout,
		IdleTimeout:       config.HTTPServerIdleTimeout,
	}

	if err := srv.ListenAndServe(); err != nil {
		log.Error().Err(err).Msg("Failed to start Swagger server")
	}
}
