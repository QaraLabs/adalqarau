package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	authula "github.com/Authula/authula"
	authulamodels "github.com/Authula/authula/models"
	oauth2plugin "github.com/Authula/authula/plugins/oauth2"
	oauth2constants "github.com/Authula/authula/plugins/oauth2/constants"
	oauth2services "github.com/Authula/authula/plugins/oauth2/services"
	oauth2plugintypes "github.com/Authula/authula/plugins/oauth2/types"

	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/logging"
	authsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/auth"
)

const (
	oauthHandoffTTL         = time.Minute
	oauthExchangePath       = "/oauth2/exchange"
	googleOAuthStartPath    = "/oauth2/start/google"
	googleOAuthCallbackPath = authulaBasePath + "/oauth2/callback/google"
)

const oauthHandoffVerificationType authulamodels.VerificationType = "oauth2_exchange_code"

type oauthHandoff struct {
	logger      *slog.Logger
	auth        *authula.Auth
	oauth2      *oauth2plugin.OAuth2Plugin
	authSvc     *authsvc.Service
	frontendURL string
}

func registerOAuthHandoff(
	logger *slog.Logger,
	auth *authula.Auth,
	oauth2 *oauth2plugin.OAuth2Plugin,
	authSvc *authsvc.Service,
	frontendURL string,
) error {
	if auth == nil || oauth2 == nil || authSvc == nil || strings.TrimSpace(frontendURL) == "" {
		return fmt.Errorf("invalid OAuth handoff configuration")
	}
	handoff := &oauthHandoff{
		logger:      logging.Required(logger),
		auth:        auth,
		oauth2:      oauth2,
		authSvc:     authSvc,
		frontendURL: strings.TrimRight(strings.TrimSpace(frontendURL), "/"),
	}
	if _, err := handoff.validatedRedirectURL(""); err != nil {
		return fmt.Errorf("invalid OAuth handoff frontend URL: %w", err)
	}
	auth.RegisterHooks([]authulamodels.Hook{
		{
			Stage:   authulamodels.HookBefore,
			Matcher: handoff.isGoogleCallback,
			Handler: handoff.skipCallbackTokenMint,
		},
		{
			Stage:   authulamodels.HookAfter,
			Matcher: handoff.isSuccessfulGoogleCallback,
			Handler: handoff.createExchangeCode,
			Order:   10,
		},
	})
	auth.RegisterRoutes([]authulamodels.Route{
		{
			Method:  http.MethodGet,
			Path:    googleOAuthStartPath,
			Handler: http.HandlerFunc(handoff.startGoogleOAuth),
		},
		{
			Method:  http.MethodPost,
			Path:    oauthExchangePath,
			Handler: http.HandlerFunc(handoff.exchangeCode),
			Metadata: map[string]any{
				"plugins": []string{"jwt.respond_json"},
			},
		},
	})
	return nil
}

func (h *oauthHandoff) startGoogleOAuth(_ http.ResponseWriter, r *http.Request) {
	reqCtx, ok := authulamodels.GetRequestContext(r.Context())
	if !ok {
		return
	}
	redirectTo, err := h.validatedRedirectURL(r.URL.Query().Get("redirect_to"))
	if err != nil {
		setAuthulaError(reqCtx, http.StatusBadRequest, "invalid OAuth redirect")
		return
	}
	result, err := h.oauth2.Api.Authorize(r.Context(), &oauth2plugintypes.AuthorizeRequest{
		ProviderID: "google",
		RedirectTo: redirectTo,
	})
	if err != nil {
		setAuthulaError(reqCtx, http.StatusBadRequest, "invalid OAuth redirect")
		return
	}

	secure := requestIsSecure(r)
	setTemporaryOAuthCookie(reqCtx.ResponseWriter, oauth2constants.CookieState, result.StateCookie, secure)
	setTemporaryOAuthCookie(
		reqCtx.ResponseWriter,
		oauth2constants.CookieRedirectTo,
		result.RedirectCookie,
		secure,
	)
	if result.VerifierCookie != nil {
		setTemporaryOAuthCookie(
			reqCtx.ResponseWriter,
			oauth2constants.CookieVerifier,
			*result.VerifierCookie,
			secure,
		)
	}
	reqCtx.RedirectURL = result.AuthorizationURL
	reqCtx.ResponseStatus = http.StatusFound
	reqCtx.Handled = true
}

func (h *oauthHandoff) validatedRedirectURL(rawRedirectTo string) (string, error) {
	redirectTo := strings.TrimSpace(rawRedirectTo)
	if redirectTo == "" {
		redirectTo = h.frontendURL + "/auth/callback"
	}
	if err := oauth2services.ValidateRedirectTo(redirectTo, []string{h.frontendURL}); err != nil {
		return "", fmt.Errorf("validate OAuth redirect: %w", err)
	}
	return redirectTo, nil
}

func (h *oauthHandoff) skipCallbackTokenMint(reqCtx *authulamodels.RequestContext) error {
	reqCtx.Values[authulamodels.ContextAuthIdempotentSkipTokensMint.String()] = true
	return nil
}

func (h *oauthHandoff) createExchangeCode(reqCtx *authulamodels.RequestContext) error {
	actor := reqCtx.Actor
	sessionID, sessionOK := reqCtx.Values[authulamodels.ContextSessionID.String()].(string)
	if actor == nil || actor.Type != authulamodels.ActorUser || !sessionOK || sessionID == "" {
		setAuthulaError(reqCtx, http.StatusUnauthorized, "OAuth authentication failed")
		return nil
	}
	redirectTo, err := h.validatedRedirectURL(reqCtx.RedirectURL)
	if err != nil {
		setAuthulaError(reqCtx, http.StatusBadRequest, "invalid OAuth redirect")
		return nil
	}

	core := h.auth.CoreServices()
	user, err := core.UserService.GetByID(reqCtx.Request.Context(), actor.ID)
	if err != nil || user == nil {
		cleanupOAuthSession(
			reqCtx.Request.Context(), h.logger, sessionID, "user_lookup_failed", core.SessionService.Delete,
		)
		setAuthulaError(reqCtx, http.StatusUnauthorized, "OAuth authentication failed")
		return nil
	}
	if _, err = h.authSvc.UpsertGoogleUser(
		reqCtx.Request.Context(),
		user.ID,
		user.Email,
		user.Name,
	); err != nil {
		cleanupOAuthSession(
			reqCtx.Request.Context(), h.logger, sessionID, "user_provisioning_failed", core.SessionService.Delete,
		)
		setAuthulaError(reqCtx, http.StatusInternalServerError, "OAuth authentication failed")
		return nil
	}

	code, err := core.TokenService.Generate()
	if err != nil {
		setAuthulaError(reqCtx, http.StatusInternalServerError, "OAuth authentication failed")
		return nil
	}
	_, err = core.VerificationService.Create(
		reqCtx.Request.Context(),
		user.ID,
		core.TokenService.Hash(code),
		oauthHandoffVerificationType,
		sessionID,
		oauthHandoffTTL,
	)
	if err != nil {
		setAuthulaError(reqCtx, http.StatusInternalServerError, "OAuth authentication failed")
		return nil
	}

	redirectTo, err = appendQueryValue(redirectTo, "code", code)
	if err != nil {
		setAuthulaError(reqCtx, http.StatusInternalServerError, "OAuth authentication failed")
		return nil
	}
	reqCtx.RedirectURL = redirectTo
	reqCtx.ResponseStatus = http.StatusFound
	reqCtx.Handled = true
	return nil
}

func cleanupOAuthSession(
	ctx context.Context,
	logger *slog.Logger,
	sessionID string,
	reason string,
	deleteSession func(context.Context, string) error,
) {
	// Cleanup is best-effort: its failure must not replace the primary OAuth
	// response, but it is a security-relevant event and must remain observable.
	if err := deleteSession(ctx, sessionID); err != nil {
		logger.ErrorContext(
			ctx,
			"OAuth session cleanup failed",
			logging.WithError(err),
			logging.WithSafeString("reason", reason),
			logging.WithOperation("api.oauthHandoff.cleanupSession"),
		)
	}
}

func (h *oauthHandoff) exchangeCode(_ http.ResponseWriter, r *http.Request) {
	reqCtx, ok := authulamodels.GetRequestContext(r.Context())
	if !ok {
		return
	}
	var request struct {
		Code string `json:"code"`
	}
	decoder := json.NewDecoder(io.LimitReader(r.Body, 4096))
	if err := decoder.Decode(&request); err != nil || strings.TrimSpace(request.Code) == "" {
		setAuthulaError(reqCtx, http.StatusBadRequest, "invalid OAuth exchange code")
		return
	}

	core := h.auth.CoreServices()
	verification, err := core.VerificationService.GetByToken(
		r.Context(),
		core.TokenService.Hash(strings.TrimSpace(request.Code)),
	)
	if err != nil || verification == nil || core.VerificationService.IsExpired(verification) ||
		verification.Type != oauthHandoffVerificationType || verification.UserID == nil {
		setAuthulaError(reqCtx, http.StatusUnauthorized, "invalid or expired OAuth exchange code")
		return
	}
	session, err := core.SessionService.GetByID(r.Context(), verification.Identifier)
	if err != nil || session == nil || session.UserID != *verification.UserID ||
		!time.Now().Before(session.ExpiresAt) {
		setAuthulaError(reqCtx, http.StatusUnauthorized, "invalid or expired OAuth session")
		return
	}
	// Authula's Delete ignores rows affected, so it cannot establish a single
	// winner across concurrent requests or API replicas.
	result, err := h.auth.DB().NewDelete().Model(verification).WherePK().
		Where("expires_at > CURRENT_TIMESTAMP").Exec(r.Context())
	if err != nil {
		setAuthulaError(reqCtx, http.StatusInternalServerError, "OAuth exchange failed")
		return
	}
	consumed, err := result.RowsAffected()
	if err != nil {
		setAuthulaError(reqCtx, http.StatusInternalServerError, "OAuth exchange failed")
		return
	}

	if consumed != 1 {
		setAuthulaError(reqCtx, http.StatusUnauthorized, "invalid or expired OAuth exchange code")
		return
	}

	reqCtx.SetActorInContext(&authulamodels.Actor{
		ID:   session.UserID,
		Type: authulamodels.ActorUser,
	})
	reqCtx.Values[authulamodels.ContextSessionID.String()] = session.ID
	reqCtx.Values[authulamodels.ContextAuthSuccess.String()] = true
	reqCtx.SetJSONResponse(http.StatusOK, map[string]string{"status": "ok"})
}

func (h *oauthHandoff) isGoogleCallback(reqCtx *authulamodels.RequestContext) bool {
	return reqCtx.Request.Method == http.MethodGet &&
		reqCtx.Request.URL.Path == googleOAuthCallbackPath
}

func (h *oauthHandoff) isSuccessfulGoogleCallback(reqCtx *authulamodels.RequestContext) bool {
	if !h.isGoogleCallback(reqCtx) {
		return false
	}
	authSuccess, ok := reqCtx.Values[authulamodels.ContextAuthSuccess.String()].(bool)
	return ok && authSuccess
}

func setTemporaryOAuthCookie(w http.ResponseWriter, name, value string, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     "/",
		MaxAge:   int((5 * time.Minute).Seconds()),
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})
}

func requestIsSecure(r *http.Request) bool {
	return r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
}

func appendQueryValue(rawURL, key, value string) (string, error) {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return "", fmt.Errorf("parse redirect URL: %w", err)
	}
	query := parsed.Query()
	query.Set(key, value)
	parsed.RawQuery = query.Encode()
	return parsed.String(), nil
}

func setAuthulaError(reqCtx *authulamodels.RequestContext, status int, message string) {
	reqCtx.SetJSONResponse(status, map[string]string{"message": message})
	reqCtx.Handled = true
}
