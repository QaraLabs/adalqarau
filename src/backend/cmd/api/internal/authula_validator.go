package internal

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	authula "github.com/Authula/authula"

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
	cacheMu    sync.RWMutex
	userByHash map[string]cachedAuthulaSession
}

func NewAuthulaSessionValidator(
	auth *authula.Auth,
	authSvc *authsvc.Service,
) *AuthulaSessionValidator {
	return &AuthulaSessionValidator{
		auth:       auth,
		authSvc:    authSvc,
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
	if user, ok := v.cachedUser(hashedToken, now); ok {
		return user, nil
	}

	session, err := core.SessionService.GetByToken(ctx, hashedToken)
	if err != nil {
		return appauth.User{}, human_error.Unauthorized(
			fmt.Errorf("%s: get authula session: %w", op, err),
			human_error.MsgInvalidOrExpiredToken,
		)
	}
	if session == nil {
		return appauth.User{}, human_error.Unauthorized(
			fmt.Errorf("%s: session not found", op),
			human_error.MsgInvalidOrExpiredToken,
		)
	}
	if now.After(session.ExpiresAt) {
		_ = core.SessionService.Delete(ctx, session.ID)
		return appauth.User{}, human_error.Unauthorized(
			fmt.Errorf("%s: session expired", op),
			human_error.MsgInvalidOrExpiredToken,
		)
	}

	authulaUser, err := core.UserService.GetByID(ctx, session.UserID)
	if err != nil {
		return appauth.User{}, human_error.Unauthorized(
			fmt.Errorf("%s: get authula user: %w", op, err),
			human_error.MsgInvalidOrExpiredToken,
		)
	}
	if authulaUser == nil {
		return appauth.User{}, human_error.Unauthorized(
			fmt.Errorf("%s: authula user not found", op),
			human_error.MsgInvalidOrExpiredToken,
		)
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

func (v *AuthulaSessionValidator) cachedUser(
	hashedToken string,
	now time.Time,
) (appauth.User, bool) {
	v.cacheMu.RLock()
	cached, ok := v.userByHash[hashedToken]
	v.cacheMu.RUnlock()
	if !ok || now.After(cached.expiresAt) {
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
