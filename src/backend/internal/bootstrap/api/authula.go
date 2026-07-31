package api

import (
	"fmt"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	authula "github.com/Authula/authula"
	authulaconfig "github.com/Authula/authula/config"
	authulamodels "github.com/Authula/authula/models"
	bearerplugin "github.com/Authula/authula/plugins/bearer"
	jwtplugin "github.com/Authula/authula/plugins/jwt"
	jwtplugintypes "github.com/Authula/authula/plugins/jwt/types"

	"github.com/QaraLabs/adalqarau/src/backend/config"
)

const (
	authulaBasePath       = "/api/auth"
	authulaDefaultBaseURL = "https://api.adalqarau.kz"
	accessTokenTTL        = 15 * time.Minute
	refreshTokenTTL       = 7 * 24 * time.Hour
)

func setupAuthulaHandler(
	cfg config.Config,
) (http.Handler, *authula.Auth, error) {
	const op = "internal.setupAuthulaHandler"

	baseURL := envOrDefault("AUTHULA_BASE_URL", authulaDefaultBaseURL)
	if strings.TrimSpace(os.Getenv("GOOGLE_CLIENT_ID")) == "" {
		return nil, nil, fmt.Errorf("%s: google client id is not configured", op)
	}
	authConfig := authulaconfig.NewConfig(
		authulaconfig.WithAppName("AdalQarau"),
		authulaconfig.WithBaseURL(baseURL),
		authulaconfig.WithBasePath(authulaBasePath),
		authulaconfig.WithSecret(envOrDefault("AUTHULA_SECRET", cfg.AuthSecretKey)),
		authulaconfig.WithDatabase(authulamodels.DatabaseConfig{
			Provider: "postgres",
			URL:      authulaDatabaseURL(cfg),
		}),
		authulaconfig.WithSession(authulamodels.SessionConfig{
			ExpiresIn:          refreshTokenTTL,
			AutoCleanup:        true,
			CleanupInterval:    time.Minute,
			MaxSessionsPerUser: 5,
		}),
		authulaconfig.WithPlugins(authulamodels.PluginsConfig{
			"bearer": map[string]any{"enabled": true},
			"jwt":    map[string]any{"enabled": true},
		}),
		authulaconfig.WithRouteMappings([]authulamodels.RouteMapping{
			{
				Path:    "/sign-out",
				Method:  http.MethodPost,
				Plugins: []string{bearerplugin.HookIDBearerAuth.String()},
			},
		}),
	)

	auth := authula.New(&authula.AuthConfig{
		Config: authConfig,
		Plugins: []authulamodels.Plugin{
			jwtplugin.New(jwtplugintypes.JWTPluginConfig{
				Enabled:          true,
				ExpiresIn:        accessTokenTTL,
				RefreshExpiresIn: refreshTokenTTL,
			}),
			bearerplugin.New(bearerplugin.BearerPluginConfig{Enabled: true}),
		},
	})
	return auth.Handler(), auth, nil
}

func envOrDefault(name string, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(name)); value != "" {
		return value
	}
	return fallback
}

func authulaDatabaseURL(cfg config.Config) string {
	if databaseURL := strings.TrimSpace(os.Getenv("AUTHULA_DATABASE_URL")); databaseURL != "" {
		return databaseURL
	}
	hostPort := net.JoinHostPort(cfg.Database.Host, cfg.Database.Port)
	return fmt.Sprintf(
		"postgres://%s:%s@%s/%s?sslmode=disable",
		cfg.Database.User,
		cfg.Database.Password,
		hostPort,
		cfg.Database.DbName,
	)
}
