package internal

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	authula "github.com/Authula/authula"

	appauth "github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	authsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/auth"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

const authulaSessionCookieName = "adalqarau.authula"

type AuthulaSessionValidator struct {
	auth    *authula.Auth
	authSvc *authsvc.Service
}

func NewAuthulaSessionValidator(
	auth *authula.Auth,
	authSvc *authsvc.Service,
) *AuthulaSessionValidator {
	return &AuthulaSessionValidator{
		auth:    auth,
		authSvc: authSvc,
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
	if time.Now().After(session.ExpiresAt) {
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

	return user, nil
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
