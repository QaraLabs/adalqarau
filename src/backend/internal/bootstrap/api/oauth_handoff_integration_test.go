package api

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	authula "github.com/Authula/authula"
	authulaconfig "github.com/Authula/authula/config"
	authulamodels "github.com/Authula/authula/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	postgrescontainer "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/auth"
	appauth "github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
)

func TestOAuthExchange_PostgreSQL(t *testing.T) {
	t.Setenv("TESTCONTAINERS_RYUK_DISABLED", "true")
	testcontainers.SkipIfProviderIsNotHealthy(t)
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	container, err := postgrescontainer.Run(ctx,
		"postgres:18.4-alpine@sha256:9a8afca54e7861fd90fab5fdf4c42477a6b1cb7d293595148e674e0a3181de15",
		postgrescontainer.BasicWaitStrategies(),
	)
	require.NoError(t, err)
	testcontainers.CleanupContainer(t, container)
	databaseURL, err := container.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)
	config, err := pgx.ParseConfig(databaseURL)
	require.NoError(t, err)
	db := bun.NewDB(stdlib.OpenDB(*config), pgdialect.New())
	defer func() { require.NoError(t, db.Close()) }()
	auth := authula.New(&authula.AuthConfig{
		DB: db,
		Config: authulaconfig.NewConfig(
			authulaconfig.WithSecret("oauth-integration-test-only-secret"),
			authulaconfig.WithDatabase(authulamodels.DatabaseConfig{Provider: "postgres"}),
			authulaconfig.WithSession(authulamodels.SessionConfig{ExpiresIn: time.Hour, AutoCleanup: false}),
		),
	})
	defer func() { require.NoError(t, auth.CloseSystems()) }()
	handoff := &oauthHandoff{logger: slog.New(slog.DiscardHandler), auth: auth}
	user := &authulamodels.User{ID: uuid.NewString(), Email: "oauth@example.test", Name: "OAuth test"}
	_, err = db.NewInsert().Model(user).Exec(ctx)
	require.NoError(t, err)
	session := &authulamodels.Session{ID: uuid.NewString(), UserID: user.ID, Token: "session-test-token", ExpiresAt: time.Now().Add(time.Hour)}
	_, err = db.NewInsert().Model(session).Exec(ctx)
	require.NoError(t, err)

	exchange := func(ctx context.Context, code string) *authulamodels.RequestContext {
		r := httptest.NewRequestWithContext(ctx, http.MethodPost, oauthExchangePath, strings.NewReader(`{"code":"`+code+`"}`))
		rc := &authulamodels.RequestContext{Request: r, ResponseWriter: httptest.NewRecorder(), Values: make(map[string]any)}
		r = r.WithContext(authulamodels.NewContextWithRequestContext(ctx, rc))
		rc.Request = r
		handoff.exchangeCode(rc.ResponseWriter, r)
		return rc
	}
	t.Run("shared JWT lookup outlives its first caller", func(t *testing.T) {
		requireSharedJWTLookupOutlivesItsFirstCaller(t, auth, user.ID)
	})
	createCode := func(t *testing.T, code string, typ authulamodels.VerificationType, sessionID string, ttl time.Duration) {
		t.Helper()
		_, createErr := auth.CoreServices().VerificationService.Create(ctx, user.ID, auth.CoreServices().TokenService.Hash(code), typ, sessionID, ttl)
		require.NoError(t, createErr)
	}

	t.Run("concurrent redemption has one winner", func(t *testing.T) {
		createCode(t, "concurrent", oauthHandoffVerificationType, session.ID, time.Minute)
		// Both requests must finish their reads before either DELETE reaches PostgreSQL.
		// The old unchecked Delete deterministically authenticates both requests here.
		barrier := &oauthDeleteBarrier{arrived: make(chan struct{}, 2), release: make(chan struct{})}
		db.AddQueryHook(barrier)
		requestCtx, requestCancel := context.WithTimeout(ctx, 10*time.Second)
		defer requestCancel()
		requestCtx = context.WithValue(requestCtx, oauthDeleteBarrierKey{}, true)
		results := make(chan *authulamodels.RequestContext, 2)
		var wg sync.WaitGroup
		for range 2 {
			wg.Go(func() { results <- exchange(requestCtx, "concurrent") })
		}
		for range 2 {
			select {
			case <-barrier.arrived:
			case <-requestCtx.Done():
				t.Fatal("both exchanges did not reach DELETE")
			}
		}
		close(barrier.release)
		wg.Wait()
		close(results)
		successes := 0
		for rc := range results {
			if rc.Values[authulamodels.ContextAuthSuccess.String()] == true {
				successes++
				require.Equal(t, http.StatusOK, rc.ResponseStatus)
				require.Equal(t, user.ID, rc.Actor.ID)
				require.Equal(t, session.ID, rc.Values[authulamodels.ContextSessionID.String()])
			} else {
				require.Equal(t, http.StatusUnauthorized, rc.ResponseStatus)
				require.Nil(t, rc.Actor)
			}
		}
		require.Equal(t, 1, successes)
		require.Equal(t, http.StatusUnauthorized, exchange(ctx, "concurrent").ResponseStatus)
	})

	otherUser := &authulamodels.User{ID: uuid.NewString(), Email: "other@example.test", Name: "Other user"}
	_, err = db.NewInsert().Model(otherUser).Exec(ctx)
	require.NoError(t, err)
	mismatch := &authulamodels.Session{ID: uuid.NewString(), UserID: otherUser.ID, Token: "mismatch", ExpiresAt: time.Now().Add(time.Hour)}
	expired := &authulamodels.Session{ID: uuid.NewString(), UserID: user.ID, Token: "expired", ExpiresAt: time.Now().Add(-time.Second)}
	for _, otherSession := range []*authulamodels.Session{mismatch, expired} {
		_, err = db.NewInsert().Model(otherSession).Exec(ctx)
		require.NoError(t, err)
	}
	for _, tc := range []struct {
		name      string
		typ       authulamodels.VerificationType
		sessionID string
		ttl       time.Duration
	}{
		{"expired code", oauthHandoffVerificationType, session.ID, -time.Second},
		{"wrong type", authulamodels.TypeEmailVerification, session.ID, time.Minute},
		{"missing session", oauthHandoffVerificationType, uuid.NewString(), time.Minute},
		{"session mismatch", oauthHandoffVerificationType, mismatch.ID, time.Minute},
		{"expired session", oauthHandoffVerificationType, expired.ID, time.Minute},
	} {
		t.Run(tc.name, func(t *testing.T) {
			createCode(t, tc.name, tc.typ, tc.sessionID, tc.ttl)
			rc := exchange(ctx, tc.name)
			require.Equal(t, http.StatusUnauthorized, rc.ResponseStatus)
			require.Nil(t, rc.Actor)
			require.NotEqual(t, true, rc.Values[authulamodels.ContextAuthSuccess.String()])
		})
	}
	require.Equal(t, http.StatusUnauthorized, exchange(ctx, "unknown").ResponseStatus)
	require.Equal(t, http.StatusBadRequest, exchange(ctx, "").ResponseStatus)
}

func requireSharedJWTLookupOutlivesItsFirstCaller(t *testing.T, authulaAuth *authula.Auth, authulaUserID string) {
	t.Helper()
	users := &blockedUserSync{entered: make(chan struct{}, 2), release: make(chan struct{})}
	authSvc, err := auth.NewAuthService(auth.Dependencies{
		Repository: unusedUserRepository{}, GoogleUsers: users, AdminEmail: "admin@example.test",
	})
	require.NoError(t, err)
	validator := &AuthulaJWTValidator{
		auth:       authulaAuth,
		authSvc:    authSvc,
		jwtService: userJWTService(authulaUserID),
		userByHash: make(map[string]cachedAuthulaJWT),
	}
	validate := func(ctx context.Context) <-chan error {
		done := make(chan error, 1)
		go func() {
			_, validateErr := validator.ValidateToken(ctx, "shared-token")
			done <- validateErr
		}()
		return done
	}

	firstCtx, disconnectFirst := context.WithCancel(t.Context())
	first := validate(firstCtx)
	<-users.entered
	second := validate(t.Context())
	// The second request has to join the lookup of the first one. If it is
	// late, it looks the user up itself and the test passes without proof.
	time.Sleep(100 * time.Millisecond)
	disconnectFirst()
	close(users.release)
	<-first
	require.NoError(t, <-second, "a disconnected client must not reject another request with the same token")
}

type unusedUserRepository struct{ auth.Repository }

type userJWTService string

func (s userJWTService) ValidateToken(context.Context, string) (*authulamodels.Actor, error) {
	return &authulamodels.Actor{
		ID: string(s), Type: authulamodels.ActorUser, Claims: map[string]any{"session_id": "session"},
	}, nil
}

type blockedUserSync struct {
	entered chan struct{}
	release chan struct{}
}

func (s *blockedUserSync) UpsertGoogleUser(ctx context.Context, user appauth.User) (appauth.User, error) {
	s.entered <- struct{}{}
	<-s.release
	return user, ctx.Err()
}

type oauthDeleteBarrierKey struct{}

type oauthDeleteBarrier struct {
	arrived chan struct{}
	release chan struct{}
}

func (b *oauthDeleteBarrier) BeforeQuery(ctx context.Context, event *bun.QueryEvent) context.Context {
	if ctx.Value(oauthDeleteBarrierKey{}) == true && event.Operation() == "DELETE" {
		b.arrived <- struct{}{}
		select {
		case <-b.release:
		case <-ctx.Done():
		}
	}
	return ctx
}

func (*oauthDeleteBarrier) AfterQuery(context.Context, *bun.QueryEvent) {}
