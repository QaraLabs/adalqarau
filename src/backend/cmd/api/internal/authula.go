package internal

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
	oauth2plugin "github.com/Authula/authula/plugins/oauth2"
	oauth2plugintypes "github.com/Authula/authula/plugins/oauth2/types"
	sessionplugin "github.com/Authula/authula/plugins/session"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	authsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/auth"
)

const (
	authulaBasePath       = "/api/auth"
	authulaFrontendOrigin = "https://adalqarau.kz"
)

func setupAuthulaHandler(
	cfg config.Config,
	authSvc *authsvc.Service,
) (http.Handler, *authula.Auth, error) {
	const op = "internal.setupAuthulaHandler"

	baseURL := strings.TrimRight(envOrDefault("AUTHULA_BASE_URL", authulaFrontendOrigin), "/")
	frontendOrigin := strings.TrimRight(envOrDefault("FRONTEND_ORIGIN", baseURL), "/")
	clientID := strings.TrimSpace(os.Getenv("GOOGLE_CLIENT_ID"))
	clientSecret := strings.TrimSpace(os.Getenv("GOOGLE_CLIENT_SECRET"))

	if clientID == "" || clientSecret == "" {
		return nil, nil, fmt.Errorf("%s: google oauth client id/secret are not configured", op)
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
			CookieName:         "adalqarau.authula",
			ExpiresIn:          24 * time.Hour,
			UpdateAge:          5 * time.Minute,
			CookieMaxAge:       24 * time.Hour,
			Secure:             strings.HasPrefix(baseURL, "https://"),
			HttpOnly:           true,
			SameSite:           "lax",
			AutoCleanup:        true,
			CleanupInterval:    time.Minute,
			MaxSessionsPerUser: 5,
		}),
		authulaconfig.WithSecurity(authulamodels.SecurityConfig{
			TrustedOrigins: []string{frontendOrigin},
			CORS: authulamodels.CORSConfig{
				AllowCredentials: true,
				AllowedOrigins:   []string{frontendOrigin},
				AllowedMethods:   []string{http.MethodGet, http.MethodPost, http.MethodOptions},
				AllowedHeaders:   []string{"Content-Type", "Set-Cookie", "Cookie"},
			},
		}),
		authulaconfig.WithPlugins(authulamodels.PluginsConfig{
			"oauth2":  map[string]any{"enabled": true},
			"session": map[string]any{"enabled": true},
		}),
		authulaconfig.WithRouteMappings([]authulamodels.RouteMapping{
			{
				Path:    "/sign-out",
				Method:  http.MethodPost,
				Plugins: []string{sessionplugin.HookIDSessionAuth.String()},
			},
		}),
	)

	auth := authula.New(&authula.AuthConfig{
		Config: authConfig,
		Plugins: []authulamodels.Plugin{
			oauth2plugin.New(oauth2plugintypes.OAuth2PluginConfig{
				Enabled: true,
				Providers: map[string]oauth2plugintypes.ProviderConfig{
					"google": {
						Enabled:      true,
						ClientID:     clientID,
						ClientSecret: clientSecret,
						RedirectURL:  baseURL + authulaBasePath + "/callback/google",
					},
				},
			}),
			sessionplugin.New(sessionplugin.SessionPluginConfig{Enabled: true}),
		},
	})

	auth.RegisterHook(authulamodels.Hook{
		Stage:    authulamodels.HookAfter,
		PluginID: "",
		Order:    20,
		Handler:  appSessionHook(authSvc, auth),
	})

	return authulaAliasHandler(auth.Handler()), auth, nil
}

func appSessionHook(authSvc *authsvc.Service, auth *authula.Auth) authulamodels.HookHandler {
	return func(reqCtx *authulamodels.RequestContext) error {
		authSuccess, ok := reqCtx.Values[authulamodels.ContextAuthSuccess.String()].(bool)
		if !ok || !authSuccess || reqCtx.UserID == nil {
			return nil
		}

		me, err := auth.Api.GetMe(reqCtx.Request.Context(), *reqCtx.UserID)
		if err != nil {
			return fmt.Errorf("get authula user: %w", err)
		}
		if me == nil || me.User == nil {
			return fmt.Errorf("get authula user: empty result")
		}
		authulaUser := me.User

		_, syncErr := authSvc.UpsertGoogleUser(
			reqCtx.Request.Context(),
			authulaUser.ID,
			authulaUser.Email,
			authulaUser.Name,
		)
		if syncErr != nil {
			return fmt.Errorf("sync app user: %w", syncErr)
		}

		return nil
	}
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

func authulaAliasHandler(handler http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == authulaBasePath+"/callback/google" {
			clone := r.Clone(r.Context())
			clone.URL.Path = authulaBasePath + "/oauth2/callback/google"
			handler.ServeHTTP(w, clone)
			return
		}

		handler.ServeHTTP(w, r)
	})
}
