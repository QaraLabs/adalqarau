package api

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	authula "github.com/Authula/authula"
	authulamodels "github.com/Authula/authula/models"
	authulaservices "github.com/Authula/authula/services"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	appauth "github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	authsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/auth"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

const authulaJWTCacheTTL = 2 * time.Minute

type cachedAuthulaJWT struct {
	user      appauth.User
	expiresAt time.Time
}

type AuthulaJWTValidator struct {
	auth       *authula.Auth
	authSvc    *authsvc.Service
	jwtService authulaservices.JWTService
	e2e        config.E2EPasswordAuthSettings
	cacheMu    sync.RWMutex
	userByHash map[string]cachedAuthulaJWT
}

func NewAuthulaJWTValidator(
	auth *authula.Auth,
	authSvc *authsvc.Service,
	e2e config.E2EPasswordAuthSettings,
) (*AuthulaJWTValidator, error) {
	if auth == nil || authSvc == nil {
		return nil, fmt.Errorf("authula JWT validator dependencies are unavailable")
	}
	jwtService, ok := auth.ServiceRegistry.Get(authulamodels.ServiceJWT.String()).(authulaservices.JWTService)
	if !ok {
		return nil, fmt.Errorf("authula JWT service is unavailable")
	}
	return &AuthulaJWTValidator{
		auth:       auth,
		authSvc:    authSvc,
		jwtService: jwtService,
		e2e:        e2e,
		userByHash: make(map[string]cachedAuthulaJWT),
	}, nil
}

func (v *AuthulaJWTValidator) ValidateToken(
	ctx context.Context,
	token string,
) (appauth.User, error) {
	const op = "internal.AuthulaJWTValidator.ValidateToken"

	authulaUserID, err := v.jwtService.ValidateToken(token)
	if err != nil || authulaUserID == "" {
		return appauth.User{}, invalidAuthulaJWT(op, "token validation failed")
	}
	sessionID, err := jwtSessionID(token)
	if err != nil {
		return appauth.User{}, invalidAuthulaJWT(op, "session claim is invalid")
	}

	boundPrincipal, bindingErr := v.authSvc.GetE2EPrincipalByAuthulaUserID(ctx, authulaUserID)
	if bindingErr == nil {
		if !v.e2e.Enabled || v.e2e.PrincipalID <= 0 || boundPrincipal.User.ID != v.e2e.PrincipalID {
			return appauth.User{}, invalidAuthulaJWT(op, "e2e authentication is disabled")
		}

		principal, principalErr := v.authSvc.GetE2ESessionPrincipal(ctx, sessionID)
		if principalErr != nil || authsvc.ValidateE2ESessionPrincipal(
			principal,
			v.e2e.PrincipalID,
			authulaUserID,
			sessionID,
			time.Now(),
		) != nil {
			return appauth.User{}, invalidAuthulaJWT(op, "e2e session binding is invalid")
		}

		user := principal.User
		user.IsE2E = true
		user.E2ERunID = principal.RunID
		return user, nil
	}
	if !errors.Is(bindingErr, appauth.ErrUserNotFound) {
		return appauth.User{}, invalidAuthulaJWT(op, "e2e binding lookup failed")
	}

	tokenHash := hashJWT(token)
	now := time.Now()
	if user, ok := v.cachedUser(tokenHash, now); ok {
		return user, nil
	}

	authulaUser, err := v.auth.CoreServices().UserService.GetByID(ctx, authulaUserID)
	if err != nil || authulaUser == nil {
		return appauth.User{}, invalidAuthulaJWT(op, "authula user not found")
	}
	if authsvc.IsMarkedE2EAuthulaMetadata(authulaUser.Metadata) {
		return appauth.User{}, invalidAuthulaJWT(op, "orphaned e2e authula principal")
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

	v.setCachedUser(tokenHash, user, now.Add(authulaJWTCacheTTL))
	return user, nil
}

func invalidAuthulaJWT(operation, reason string) error {
	return human_error.Unauthorized(
		fmt.Errorf("%s: %s", operation, reason),
		human_error.MsgInvalidOrExpiredToken,
	)
}

func jwtSessionID(token string) (string, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return "", fmt.Errorf("invalid JWT format")
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return "", fmt.Errorf("decode JWT payload: %w", err)
	}
	var claims struct {
		SessionID string `json:"session_id"`
	}
	if err = json.Unmarshal(payload, &claims); err != nil {
		return "", fmt.Errorf("decode JWT claims: %w", err)
	}
	if claims.SessionID == "" {
		return "", fmt.Errorf("missing session ID")
	}
	return claims.SessionID, nil
}

func hashJWT(token string) string {
	digest := sha256.Sum256([]byte(token))
	return hex.EncodeToString(digest[:])
}

func (v *AuthulaJWTValidator) cachedUser(
	tokenHash string,
	now time.Time,
) (appauth.User, bool) {
	v.cacheMu.RLock()
	cached, ok := v.userByHash[tokenHash]
	v.cacheMu.RUnlock()
	if !ok || !now.Before(cached.expiresAt) {
		if ok {
			v.cacheMu.Lock()
			delete(v.userByHash, tokenHash)
			v.cacheMu.Unlock()
		}
		return appauth.User{}, false
	}

	return cached.user, true
}

func (v *AuthulaJWTValidator) setCachedUser(
	tokenHash string,
	user appauth.User,
	expiresAt time.Time,
) {
	v.cacheMu.Lock()
	v.userByHash[tokenHash] = cachedAuthulaJWT{
		user:      user,
		expiresAt: expiresAt,
	}
	v.cacheMu.Unlock()
}
