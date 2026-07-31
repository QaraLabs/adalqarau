package api

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	authula "github.com/Authula/authula"
	authulamodels "github.com/Authula/authula/models"
	jwtrepositories "github.com/Authula/authula/plugins/jwt/repositories"
	jwtservices "github.com/Authula/authula/plugins/jwt/services"
	jwtplugintypes "github.com/Authula/authula/plugins/jwt/types"
	"github.com/google/uuid"
	"google.golang.org/api/idtoken"

	authsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/auth"
)

var errInvalidGoogleCredential = errors.New("invalid google credential")

type googleAuthenticator struct {
	auth              *authula.Auth
	authSvc           *authsvc.Service
	clientID          string
	jwtService        *jwtservices.JWTServiceImpl
	refreshRepository jwtservices.RefreshTokenRepository
	validate          func(context.Context, string, string) (*idtoken.Payload, error)
	now               func() time.Time
}

func newGoogleAuthenticator(
	auth *authula.Auth,
	authSvc *authsvc.Service,
	clientID string,
) (*googleAuthenticator, error) {
	if auth == nil || authSvc == nil || strings.TrimSpace(clientID) == "" {
		return nil, fmt.Errorf("invalid google sign-in configuration")
	}
	jwtService, ok := auth.ServiceRegistry.Get(authulamodels.ServiceJWT.String()).(*jwtservices.JWTServiceImpl)
	if !ok {
		return nil, fmt.Errorf("authula JWT service is unavailable")
	}
	return &googleAuthenticator{
		auth:              auth,
		authSvc:           authSvc,
		clientID:          strings.TrimSpace(clientID),
		jwtService:        jwtService,
		refreshRepository: jwtrepositories.NewRefreshTokenRepository(auth.DB()),
		validate:          idtoken.Validate,
		now:               time.Now,
	}, nil
}

func (h *googleAuthenticator) SignIn(
	ctx context.Context,
	credential string,
) (string, string, error) {
	payload, err := h.validate(ctx, strings.TrimSpace(credential), h.clientID)
	if err != nil {
		return "", "", errInvalidGoogleCredential
	}
	tokens, err := h.authenticate(ctx, payload)
	if err != nil {
		return "", "", err
	}
	return tokens.AccessToken, tokens.RefreshToken, nil
}

func (h *googleAuthenticator) authenticate(
	ctx context.Context,
	payload *idtoken.Payload,
) (*jwtplugintypes.TokenPair, error) {
	identity, err := googleIdentityFromPayload(payload)
	if err != nil {
		return nil, err
	}
	user, err := h.findOrCreateAuthulaUser(ctx, identity)
	if err != nil {
		return nil, fmt.Errorf("resolve authula user: %w", err)
	}
	if authsvc.IsMarkedE2EAuthulaMetadata(user.Metadata) {
		return nil, errInvalidGoogleCredential
	}
	isE2E, err := h.authSvc.IsE2EAuthulaUser(ctx, user.ID)
	if err != nil {
		return nil, fmt.Errorf("check e2e binding: %w", err)
	}
	if isE2E {
		return nil, errInvalidGoogleCredential
	}
	if _, err = h.authSvc.UpsertGoogleUser(ctx, user.ID, user.Email, user.Name); err != nil {
		return nil, fmt.Errorf("sync app user: %w", err)
	}

	session, err := h.createSession(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	keepSession := false
	defer func() {
		if !keepSession {
			_ = h.auth.CoreServices().SessionService.Delete(context.WithoutCancel(ctx), session.ID)
		}
	}()

	tokens, err := h.jwtService.GenerateTokens(ctx, user.ID, session.ID)
	if err != nil {
		return nil, fmt.Errorf("generate authula JWTs: %w", err)
	}
	expiresAt := h.now().Add(refreshTokenTTL)
	if session.ExpiresAt.Before(expiresAt) {
		expiresAt = session.ExpiresAt
	}
	err = h.refreshRepository.StoreRefreshToken(ctx, &jwtplugintypes.RefreshToken{
		ID:        uuid.NewString(),
		SessionID: session.ID,
		TokenHash: jwtservices.HashRefreshToken(tokens.RefreshToken),
		ExpiresAt: expiresAt,
		CreatedAt: h.now(),
	})
	if err != nil {
		return nil, fmt.Errorf("store authula refresh token: %w", err)
	}

	keepSession = true
	return tokens, nil
}

type googleIdentity struct {
	Subject string
	Email   string
	Name    string
	Picture *string
}

func googleIdentityFromPayload(payload *idtoken.Payload) (googleIdentity, error) {
	if payload == nil || strings.TrimSpace(payload.Subject) == "" {
		return googleIdentity{}, errInvalidGoogleCredential
	}
	email, emailOK := payload.Claims["email"].(string)
	emailVerified, verifiedOK := payload.Claims["email_verified"].(bool)
	if !emailOK || strings.TrimSpace(email) == "" || !verifiedOK || !emailVerified {
		return googleIdentity{}, errInvalidGoogleCredential
	}
	name, _ := payload.Claims["name"].(string)
	name = strings.TrimSpace(name)
	if name == "" {
		name = strings.TrimSpace(email)
	}
	picture, _ := payload.Claims["picture"].(string)
	picture = strings.TrimSpace(picture)
	var picturePointer *string
	if picture != "" {
		picturePointer = &picture
	}
	return googleIdentity{
		Subject: strings.TrimSpace(payload.Subject),
		Email:   strings.TrimSpace(email),
		Name:    name,
		Picture: picturePointer,
	}, nil
}

func (h *googleAuthenticator) findOrCreateAuthulaUser(
	ctx context.Context,
	identity googleIdentity,
) (*authulamodels.User, error) {
	core := h.auth.CoreServices()
	account, err := core.AccountService.GetByProviderAndAccountID(
		ctx,
		authulamodels.AuthProviderGoogle.String(),
		identity.Subject,
	)
	if err != nil {
		return nil, err
	}
	if account != nil {
		return core.UserService.GetByID(ctx, account.UserID)
	}

	user, err := core.UserService.GetByEmail(ctx, identity.Email)
	if err != nil {
		return nil, err
	}
	if user == nil {
		user, err = core.UserService.Create(
			ctx,
			identity.Name,
			identity.Email,
			true,
			identity.Picture,
			nil,
		)
		if err != nil {
			return nil, err
		}
	}
	_, err = core.AccountService.Create(
		ctx,
		user.ID,
		identity.Subject,
		authulamodels.AuthProviderGoogle.String(),
		nil,
	)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (h *googleAuthenticator) createSession(
	ctx context.Context,
	userID string,
) (*authulamodels.Session, error) {
	core := h.auth.CoreServices()
	token, err := core.TokenService.Generate()
	if err != nil {
		return nil, fmt.Errorf("generate authula session token: %w", err)
	}
	session, err := core.SessionService.Create(
		ctx,
		userID,
		core.TokenService.Hash(token),
		nil,
		nil,
		refreshTokenTTL,
	)
	if err != nil {
		return nil, fmt.Errorf("create authula session: %w", err)
	}
	if session == nil {
		return nil, fmt.Errorf("create authula session: empty result")
	}
	return session, nil
}
