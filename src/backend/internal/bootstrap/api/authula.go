package api

import (
	"fmt"
	"log/slog"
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
	oauth2plugin "github.com/Authula/authula/plugins/oauth2"
	oauth2plugintypes "github.com/Authula/authula/plugins/oauth2/types"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	authsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/auth"
)

const (
	authulaBasePath           = "/api/auth"
	authulaDefaultBaseURL     = "https://api.adalqarau.kz"
	authulaDefaultFrontendURL = "https://adalqarau.kz"
	accessTokenTTL            = 15 * time.Minute
	refreshTokenTTL           = 7 * 24 * time.Hour
)

func setupAuthulaHandler(
	logger *slog.Logger,
	cfg config.Config,
	authSvc *authsvc.Service,
) (http.Handler, *authula.Auth, error) {
	const op = "internal.setupAuthulaHandler"

	baseURL := envOrDefault("AUTHULA_BASE_URL", authulaDefaultBaseURL)
	frontendURL := envOrDefault("AUTHULA_FRONTEND_URL", authulaDefaultFrontendURL)
	if cfg.IsLocal() {
		frontendURL = envOrDefault("AUTHULA_FRONTEND_URL", "http://localhost:3000")
	}
	googleClientID := strings.TrimSpace(os.Getenv("GOOGLE_CLIENT_ID"))
	googleClientSecret := strings.TrimSpace(os.Getenv("GOOGLE_CLIENT_SECRET"))
	if googleClientID == "" || googleClientSecret == "" {
		return nil, nil, fmt.Errorf("%s: google OAuth client is not configured", op)
	}
	pluginsConfig := authulamodels.PluginsConfig{
		"bearer": map[string]any{"enabled": true},
		"jwt":    map[string]any{"enabled": true},
		"oauth2": map[string]any{"enabled": true},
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
		authulaconfig.WithSecurity(authulamodels.SecurityConfig{
			TrustedOrigins: []string{frontendURL},
		}),
		authulaconfig.WithPlugins(pluginsConfig),
		authulaconfig.WithRouteMappings([]authulamodels.RouteMapping{
			{
				Paths:   []string{http.MethodPost + ":/sign-out"},
				Plugins: []string{bearerplugin.HookIDBearerAuth.String()},
			},
			{
				Paths:   []string{http.MethodPost + ":/oauth2/exchange"},
				Plugins: []string{jwtplugin.HookIDJWTRespondJSON.String()},
			},
		}),
	)
	oauth2Plugin := oauth2plugin.New(oauth2plugintypes.OAuth2PluginConfig{
		Enabled: true,
		Providers: map[string]oauth2plugintypes.ProviderConfig{
			"google": {
				Enabled:      true,
				ClientID:     googleClientID,
				ClientSecret: googleClientSecret,
				RedirectURL:  baseURL + authulaBasePath + "/oauth2/callback/google",
			},
		},
	})
	plugins := []authulamodels.Plugin{
		oauth2Plugin,
		jwtplugin.New(jwtplugintypes.JWTPluginConfig{
			Enabled:          true,
			ExpiresIn:        accessTokenTTL,
			RefreshExpiresIn: refreshTokenTTL,
		}),
		bearerplugin.New(bearerplugin.BearerPluginConfig{Enabled: true}),
	}

	auth := authula.New(&authula.AuthConfig{
		Config:  authConfig,
		Plugins: plugins,
	})
	if err := registerOAuthHandoff(logger, auth, oauth2Plugin, authSvc, frontendURL); err != nil {
		return nil, nil, fmt.Errorf("%s: register OAuth handoff: %w", op, err)
	}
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
