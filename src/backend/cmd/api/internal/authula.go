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
	appauth "github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	authsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/auth"
)

const (
	authulaBasePath       = "/api/auth"
	authulaFrontendOrigin = "https://adalqarau.kz"
)

type appSessionPayload struct {
	AccessToken  string         `json:"accessToken"`
	RefreshToken string         `json:"refreshToken"`
	User         appSessionUser `json:"user"`
}

type appSessionUser struct {
	Username          string  `json:"username"`
	Name              string  `json:"name"`
	Roles             []int32 `json:"roles"`
	Regions           []int32 `json:"regions"`
	TelegramConnected bool    `json:"telegramConnected"`
	Provider          string  `json:"provider"`
	GoogleEmail       string  `json:"googleEmail"`
}

func setupAuthulaHandler(cfg config.Config, authSvc *authsvc.Service) (http.Handler, error) {
	const op = "internal.setupAuthulaHandler"

	baseURL := strings.TrimRight(envOrDefault("AUTHULA_BASE_URL", authulaFrontendOrigin), "/")
	frontendOrigin := strings.TrimRight(envOrDefault("FRONTEND_ORIGIN", baseURL), "/")
	clientID := strings.TrimSpace(os.Getenv("GOOGLE_CLIENT_ID"))
	clientSecret := strings.TrimSpace(os.Getenv("GOOGLE_CLIENT_SECRET"))

	if clientID == "" || clientSecret == "" {
		return nil, fmt.Errorf("%s: google oauth client id/secret are not configured", op)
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
				AllowedHeaders:   []string{"Authorization", "Content-Type", "Set-Cookie", "Cookie"},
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

	auth.RegisterRoute(authulamodels.Route{
		Method:  http.MethodGet,
		Path:    "/app-session",
		Handler: http.HandlerFunc(appSessionHandler(authSvc, auth)),
		Metadata: map[string]any{
			"plugins": []string{sessionplugin.HookIDSessionAuth.String()},
		},
	})

	return authulaAliasHandler(auth.Handler()), nil
}

func appSessionHandler(authSvc *authsvc.Service, auth *authula.Auth) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		reqCtx, ok := authulamodels.GetRequestContext(r.Context())
		if !ok {
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}

		userID, ok := auth.GetUserIDFromRequest(r)
		if !ok {
			reqCtx.SetJSONResponse(http.StatusUnauthorized, map[string]string{
				"message": "unauthorized",
			})
			return
		}

		me, err := auth.Api.GetMe(r.Context(), userID)
		if err != nil {
			reqCtx.SetJSONResponse(http.StatusInternalServerError, map[string]string{
				"message": "session user unavailable",
			})
			return
		}
		if me == nil || me.User == nil || me.User.Email == "" {
			reqCtx.SetJSONResponse(http.StatusUnauthorized, map[string]string{
				"message": "unauthorized",
			})
			return
		}
		authulaUser := me.User

		token, user, err := authSvc.UpsertGoogleUser(
			r.Context(),
			authulaUser.ID,
			authulaUser.Email,
			authulaUser.Name,
		)
		if err != nil {
			reqCtx.SetJSONResponse(http.StatusInternalServerError, map[string]string{
				"message": "app session unavailable",
			})
			return
		}

		reqCtx.SetJSONResponse(http.StatusOK, appSessionPayload{
			AccessToken:  token.AccessToken,
			RefreshToken: token.RefreshToken,
			User:         appSessionUserFromAuthUser(user),
		})
		reqCtx.ResponseHeaders.Set("Cache-Control", "no-store")
	}
}

func appSessionUserFromAuthUser(user appauth.User) appSessionUser {
	roleIDs := make([]int32, len(user.Roles))
	for i, role := range user.Roles {
		roleIDs[i] = int32(role)
	}

	return appSessionUser{
		Username:          user.Username,
		Name:              user.Name,
		Roles:             roleIDs,
		Regions:           user.Regions.ToInt32s(),
		TelegramConnected: user.TelegramConnected,
		Provider:          user.Provider,
		GoogleEmail:       user.GoogleEmail,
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
