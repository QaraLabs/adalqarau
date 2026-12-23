package api

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"

	"fmt"
	"sync"
	"time"

	authula "github.com/Authula/authula"
	authulamodels "github.com/Authula/authula/models"
	authulaservices "github.com/Authula/authula/services"
	"golang.org/x/sync/singleflight"

	"github.com/QaraLabs/adalqarau/src/backend/internal/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	appauth "github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
)

const (
	authulaJWTCacheTTL   = 2 * time.Minute
	maxCachedAuthulaJWTs = 4096
	// sharedLookupTimeout bounds a lookup that no longer ends with a request.
	sharedLookupTimeout = 10 * time.Second
)

type cachedAuthulaJWT struct {
	user      appauth.User
	expiresAt time.Time
}

type AuthulaJWTValidator struct {
	auth       *authula.Auth
	authSvc    *auth.Service
	jwtService authulaservices.JWTService

	cacheMu     sync.RWMutex
	userByHash  map[string]cachedAuthulaJWT
	lookupGroup singleflight.Group
}

func NewAuthulaJWTValidator(
	auth *authula.Auth,
	authSvc *auth.Service,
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
	actor, err := v.jwtService.ValidateToken(ctx, token)
	if err != nil || actor == nil || actor.Type != authulamodels.ActorUser || actor.ID == "" {
		return appauth.User{}, invalidAuthulaJWT("token validation failed")
	}
	authulaUserID := actor.ID
	sessionID, sessionClaimOK := actor.GetClaimString("session_id")
	if !sessionClaimOK || sessionID == "" {
		return appauth.User{}, invalidAuthulaJWT("session claim is invalid")
	}

	tokenHash := hashJWT(token)
	now := time.Now()
	if user, cacheHit := v.cachedUser(tokenHash, now); cacheHit {
		return user, nil
	}

	// Deduplicate concurrent misses for the same token (e.g. a browser loading
	// several RPCs right after token refresh or TTL expiry). The lookup serves
	// every waiting request, so it must not end with the one that started it.
	loaded, err, _ := v.lookupGroup.Do(tokenHash, func() (any, error) {
		lookupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), sharedLookupTimeout)
		defer cancel()
		lookupNow := time.Now()
		if user, cacheHit := v.cachedUser(tokenHash, lookupNow); cacheHit {
			return user, nil
		}
		authulaUser, getErr := v.auth.CoreServices().UserService.GetByID(lookupCtx, authulaUserID)
		if getErr != nil {
			return appauth.User{}, fmt.Errorf("load authula user: %w", getErr)
		}
		if authulaUser == nil {
			return appauth.User{}, invalidAuthulaJWT("authula user not found")
		}
		user, upsertErr := v.authSvc.UpsertGoogleUser(
			lookupCtx,
			authulaUser.ID,
			authulaUser.Email,
			authulaUser.Name,
		)
		if upsertErr != nil {
			return appauth.User{}, fmt.Errorf("sync app user: %w", upsertErr)
		}
		v.setCachedUser(tokenHash, user, lookupNow.Add(authulaJWTCacheTTL), lookupNow)
		return user, nil
	})
	if err != nil {
		return appauth.User{}, err
	}
	user, ok := loaded.(appauth.User)
	if !ok {
		return appauth.User{}, fmt.Errorf("sync app user: unexpected result type %T", loaded)
	}
	return user, nil
}

func invalidAuthulaJWT(reason string) error {
	return apperror.Unauthorized(errors.New(reason), apperror.ReasonInvalidOrExpiredToken)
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
	now time.Time,
) {
	v.cacheMu.Lock()
	if len(v.userByHash) >= maxCachedAuthulaJWTs {
		for hash, entry := range v.userByHash {
			if !now.Before(entry.expiresAt) {
				delete(v.userByHash, hash)
			}
		}
		if len(v.userByHash) >= maxCachedAuthulaJWTs {
			clear(v.userByHash)
		}
	}
	v.userByHash[tokenHash] = cachedAuthulaJWT{
		user:      user,
		expiresAt: expiresAt,
	}
	v.cacheMu.Unlock()
}
