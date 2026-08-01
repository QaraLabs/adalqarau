package api

import (
	"context"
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
	emailpasswordplugin "github.com/Authula/authula/plugins/email-password"
	emailpasswordplugintypes "github.com/Authula/authula/plugins/email-password/types"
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
	cfg config.Config,
	authSvc *authsvc.Service,
	e2eSettings config.E2EPasswordAuthSettings,
) (http.Handler, *authula.Auth, *emailpasswordplugin.EmailPasswordPlugin, error) {
	const op = "internal.setupAuthulaHandler"

	baseURL := envOrDefault("AUTHULA_BASE_URL", authulaDefaultBaseURL)
	frontendURL := envOrDefault("AUTHULA_FRONTEND_URL", authulaDefaultFrontendURL)
	if cfg.IsLocal() {
		frontendURL = envOrDefault("AUTHULA_FRONTEND_URL", "http://localhost:3000")
	}
	googleClientID := strings.TrimSpace(os.Getenv("GOOGLE_CLIENT_ID"))
	googleClientSecret := strings.TrimSpace(os.Getenv("GOOGLE_CLIENT_SECRET"))
	if googleClientID == "" || googleClientSecret == "" {
		return nil, nil, nil, fmt.Errorf("%s: google OAuth client is not configured", op)
	}
	pluginsConfig := authulamodels.PluginsConfig{
		"bearer": map[string]any{"enabled": true},
		"jwt":    map[string]any{"enabled": true},
		"oauth2": map[string]any{"enabled": true},
	}
	if e2eSettings.Enabled {
		pluginsConfig[authulamodels.PluginEmailPassword.String()] = map[string]any{
			"enabled":         true,
			"disable_sign_up": true,
		}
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
	var emailPasswordPlugin *emailpasswordplugin.EmailPasswordPlugin
	if e2eSettings.Enabled {
		emailPasswordPlugin = emailpasswordplugin.New(emailpasswordplugintypes.EmailPasswordPluginConfig{
			Enabled:       true,
			DisableSignUp: true,
			ServiceHooks: &emailpasswordplugintypes.EmailPasswordServiceHooksConfig{
				SignIn: &emailpasswordplugintypes.SignInServiceHooksConfig{
					BeforeSignIn: e2eEmailPasswordSignInGuard(authSvc, e2eSettings.PrincipalID),
				},
			},
		})
		plugins = append(plugins, emailPasswordPlugin)
	}

	auth := authula.New(&authula.AuthConfig{
		Config:  authConfig,
		Plugins: plugins,
	})
	if err := registerOAuthHandoff(auth, oauth2Plugin, authSvc, frontendURL); err != nil {
		return nil, nil, nil, fmt.Errorf("%s: register OAuth handoff: %w", op, err)
	}
	handler := auth.Handler()
	if e2eSettings.Enabled {
		handler = blockPublicEmailPasswordRoutes(handler)
	}
	return handler, auth, emailPasswordPlugin, nil
}

type e2eEmailPasswordContextKey struct{}

func e2eEmailPasswordSignInGuard(
	authSvc *authsvc.Service,
	expectedPrincipalID int32,
) func(context.Context, *authulamodels.User) error {
	return func(ctx context.Context, user *authulamodels.User) error {
		allowed, _ := ctx.Value(e2eEmailPasswordContextKey{}).(bool)
		if !allowed || user == nil || !authsvc.IsMarkedE2EAuthulaMetadata(user.Metadata) {
			return authsvc.ErrInvalidE2ECredentials
		}
		principal, err := authSvc.ResolveE2EPrincipalByAuthulaUserID(
			ctx,
			expectedPrincipalID,
			user.ID,
		)
		if err != nil || principal.AuthulaUserID != user.ID {
			return authsvc.ErrInvalidE2ECredentials
		}
		return nil
	}
}

func blockPublicEmailPasswordRoutes(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, authulaBasePath+"/email-password/") {
			http.NotFound(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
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
