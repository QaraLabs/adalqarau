package api

import (
	"context"
	"crypto/sha256"
	"encoding/hex"

	"fmt"
	"sync"
	"time"

	authula "github.com/Authula/authula"
	authulamodels "github.com/Authula/authula/models"
	authulaservices "github.com/Authula/authula/services"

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

	cacheMu    sync.RWMutex
	userByHash map[string]cachedAuthulaJWT
}

func NewAuthulaJWTValidator(
	auth *authula.Auth,
	authSvc *authsvc.Service,
) (*AuthulaJWTValidator, error) {
	if auth == nil || authSvc == nil {
		return nil, fmt.Errorf("authula JWT validator dependencies are unavailable")
	}
	jwtService, jwtServiceOK := auth.ServiceRegistry.Get(authulamodels.ServiceJWT.String()).(authulaservices.JWTService)
	if !jwtServiceOK {
		return nil, fmt.Errorf("authula JWT service is unavailable")
	}
	return &AuthulaJWTValidator{
		auth:       auth,
		authSvc:    authSvc,
		jwtService: jwtService,

		userByHash: make(map[string]cachedAuthulaJWT),
	}, nil
}

func (v *AuthulaJWTValidator) ValidateToken(
	ctx context.Context,
	token string,
) (appauth.User, error) {
	const op = "internal.AuthulaJWTValidator.ValidateToken"

	actor, err := v.jwtService.ValidateToken(ctx, token)
	if err != nil || actor == nil || actor.Type != authulamodels.ActorUser || actor.ID == "" {
		return appauth.User{}, invalidAuthulaJWT(op, "token validation failed")
	}
	authulaUserID := actor.ID
	sessionID, sessionClaimOK := actor.GetClaimString("session_id")
	if !sessionClaimOK || sessionID == "" {
		return appauth.User{}, invalidAuthulaJWT(op, "session claim is invalid")
	}

	tokenHash := hashJWT(token)
	now := time.Now()
	if user, cacheHit := v.cachedUser(tokenHash, now); cacheHit {
		return user, nil
	}

	authulaUser, err := v.auth.CoreServices().UserService.GetByID(ctx, authulaUserID)
	if err != nil || authulaUser == nil {
		return appauth.User{}, invalidAuthulaJWT(op, "authula user not found")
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
