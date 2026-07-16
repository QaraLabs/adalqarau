package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	authula "github.com/Authula/authula"
	"github.com/jackc/pgx/v5"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	appauth "github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	authsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/auth"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

const authulaSessionCookieName = "adalqarau.authula"
const authulaSessionCacheTTL = 2 * time.Minute

type cachedAuthulaSession struct {
	user      appauth.User
	expiresAt time.Time
}

type AuthulaSessionValidator struct {
	auth       *authula.Auth
	authSvc    *authsvc.Service
	e2e        config.E2EPasswordAuthSettings
	cacheMu    sync.RWMutex
	userByHash map[string]cachedAuthulaSession
}

func NewAuthulaSessionValidator(
	auth *authula.Auth,
	authSvc *authsvc.Service,
	e2e config.E2EPasswordAuthSettings,
) *AuthulaSessionValidator {
	return &AuthulaSessionValidator{
		auth:       auth,
		authSvc:    authSvc,
		e2e:        e2e,
		userByHash: make(map[string]cachedAuthulaSession),
	}
}

func (v *AuthulaSessionValidator) ValidateCookieHeader(
	ctx context.Context,
	cookieHeader string,
) (appauth.User, error) {
	const op = "internal.AuthulaSessionValidator.ValidateCookieHeader"

	cookieValue, err := authulaSessionCookieValue(cookieHeader)
	if err != nil {
		return appauth.User{}, err
	}

	core := v.auth.CoreServices()
	hashedToken := core.TokenService.Hash(cookieValue)
	now := time.Now()
	session, err := core.SessionService.GetByToken(ctx, hashedToken)
	if err != nil || session == nil {
		return appauth.User{}, invalidAuthulaSession(op, "session not found")
	}
	if !now.Before(session.ExpiresAt) {
		_ = core.SessionService.Delete(ctx, session.ID)
		return appauth.User{}, invalidAuthulaSession(op, "session expired")
	}

	boundPrincipal, bindingErr := v.authSvc.GetE2EPrincipalByAuthulaUserID(ctx, session.UserID)
	if bindingErr == nil {
		if !v.e2e.Enabled || v.e2e.PrincipalID <= 0 || boundPrincipal.User.ID != v.e2e.PrincipalID {
			_ = core.SessionService.Delete(ctx, session.ID)
			return appauth.User{}, invalidAuthulaSession(op, "e2e authentication is disabled")
		}

		principal, principalErr := v.authSvc.GetE2ESessionPrincipal(ctx, session.ID)
		if principalErr != nil || authsvc.ValidateE2ESessionPrincipal(
			principal,
			v.e2e.PrincipalID,
			session.UserID,
			session.ID,
			now,
		) != nil {
			_ = core.SessionService.Delete(ctx, session.ID)
			return appauth.User{}, invalidAuthulaSession(op, "e2e session binding is invalid")
		}

		user := principal.User
		user.IsE2E = true
		user.E2ERunID = principal.RunID
		return user, nil
	}
	if !errors.Is(bindingErr, pgx.ErrNoRows) {
		return appauth.User{}, invalidAuthulaSession(op, "e2e binding lookup failed")
	}

	if user, ok := v.cachedUser(hashedToken, now); ok {
		return user, nil
	}

	authulaUser, err := core.UserService.GetByID(ctx, session.UserID)
	if err != nil || authulaUser == nil {
		return appauth.User{}, invalidAuthulaSession(op, "authula user not found")
	}
	if authsvc.IsMarkedE2EAuthulaMetadata(authulaUser.Metadata) {
		_ = core.SessionService.Delete(ctx, session.ID)
		return appauth.User{}, invalidAuthulaSession(op, "orphaned e2e authula principal")
	}

	user, err := v.authSvc.UpsertGoogleUser(
		ctx,
		authulaUser.ID,
		authulaUser.Email,
		authulaUser.Name,
	)
	if err != nil {
		return appauth.User{}, fmt.Errorf("%s: sync app user: %w", op, err)
	}

	cacheExpiresAt := now.Add(authulaSessionCacheTTL)
	if session.ExpiresAt.Before(cacheExpiresAt) {
		cacheExpiresAt = session.ExpiresAt
	}
	v.setCachedUser(hashedToken, user, cacheExpiresAt)

	return user, nil
}

func invalidAuthulaSession(operation, reason string) error {
	return human_error.Unauthorized(
		fmt.Errorf("%s: %s", operation, reason),
		human_error.MsgInvalidOrExpiredToken,
	)
}

func (v *AuthulaSessionValidator) cachedUser(
	hashedToken string,
	now time.Time,
) (appauth.User, bool) {
	v.cacheMu.RLock()
	cached, ok := v.userByHash[hashedToken]
	v.cacheMu.RUnlock()
	if !ok || !now.Before(cached.expiresAt) {
		if ok {
			v.cacheMu.Lock()
			delete(v.userByHash, hashedToken)
			v.cacheMu.Unlock()
		}
		return appauth.User{}, false
	}

	return cached.user, true
}

func (v *AuthulaSessionValidator) setCachedUser(
	hashedToken string,
	user appauth.User,
	expiresAt time.Time,
) {
	v.cacheMu.Lock()
	v.userByHash[hashedToken] = cachedAuthulaSession{
		user:      user,
		expiresAt: expiresAt,
	}
	v.cacheMu.Unlock()
}

func authulaSessionCookieValue(cookieHeader string) (string, error) {
	const op = "internal.authulaSessionCookieValue"

	if strings.TrimSpace(cookieHeader) == "" {
		return "", human_error.Unauthorized(
			fmt.Errorf("%s: missing cookie header", op),
			human_error.MsgMissingAuthToken,
		)
	}

	req := http.Request{Header: http.Header{"Cookie": []string{cookieHeader}}}
	cookie, err := req.Cookie(authulaSessionCookieName)
	if err != nil || strings.TrimSpace(cookie.Value) == "" {
		return "", human_error.Unauthorized(
			fmt.Errorf("%s: missing authula session cookie: %w", op, err),
			human_error.MsgMissingAuthToken,
		)
	}

	return cookie.Value, nil
}
