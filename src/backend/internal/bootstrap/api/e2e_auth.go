package api

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"

	authula "github.com/Authula/authula"
	authulamodels "github.com/Authula/authula/models"
	emailpasswordplugin "github.com/Authula/authula/plugins/email-password"
	emailpasswordconstants "github.com/Authula/authula/plugins/email-password/constants"
	jwtservices "github.com/Authula/authula/plugins/jwt/services"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	authsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

const (
	e2eSignInPath                   = "/api/auth/e2e/sign-in"
	e2eSessionTTL                   = time.Hour
	e2eLoginWindow                  = 15 * time.Minute
	e2eLoginMaxClientFailures       = 5
	e2eLoginMaxGlobalFailures       = 25
	e2eLoginBodyLimit               = 4096
	e2eRateLimitLockKey       int64 = 0x4532454C494D4954
	e2eCleanupTimeout               = 5 * time.Second
)

var errAnotherE2ERunActive = errors.New("another e2e run is active")

type e2eSignInRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	RunID    string `json:"runId"`
}

type e2eSignInHandler struct {
	auth          *authula.Auth
	emailPassword *emailpasswordplugin.EmailPasswordPlugin
	authSvc       *authsvc.Service
	jwtService    jwtservices.TokenService
	pool          *pgxpool.Pool
	queriesForTx  func(pgx.Tx) e2eQueries
	settings      config.E2EPasswordAuthSettings
	limiterKey    []byte
	passwordSlot  chan struct{}
	dummyHash     string
	now           func() time.Time
}

type e2eQueries interface {
	AcquireE2EAdvisoryLock(context.Context, int64) error
	CreateE2ETestSession(context.Context, db.CreateE2ETestSessionParams) error
	DecrementE2ELoginRateLimit(context.Context, db.DecrementE2ELoginRateLimitParams) error
	DeleteE2ESessionsByAppUserID(context.Context, int32) error
	DeleteExpiredE2ELoginRateLimits(context.Context, pgtype.Timestamptz) error
	DeleteSingleE2ELoginRateLimit(context.Context, db.DeleteSingleE2ELoginRateLimitParams) error
	E2ESuiteOwnerAllowsRun(context.Context, db.E2ESuiteOwnerAllowsRunParams) (bool, error)
	MarkExpiredE2ETestRunsRecoveryRequired(
		context.Context,
		db.MarkExpiredE2ETestRunsRecoveryRequiredParams,
	) error
	GetUnfinishedE2ETestRunForUpdate(
		context.Context,
		int32,
	) (db.GetUnfinishedE2ETestRunForUpdateRow, error)
	GetE2ELoginRateLimit(context.Context, db.GetE2ELoginRateLimitParams) (db.GetE2ELoginRateLimitRow, error)
	IncrementE2ELoginRateLimit(context.Context, db.IncrementE2ELoginRateLimitParams) error
	UpsertActiveE2ETestRun(context.Context, db.UpsertActiveE2ETestRunParams) (int64, error)
}

func newE2ESignInHandler(
	auth *authula.Auth,
	emailPassword *emailpasswordplugin.EmailPasswordPlugin,
	authSvc *authsvc.Service,
	pool *pgxpool.Pool,
	queriesForTx func(pgx.Tx) e2eQueries,
	settings config.E2EPasswordAuthSettings,
	limiterKey string,
) (http.Handler, error) {
	if auth == nil || emailPassword == nil || emailPassword.Api == nil || authSvc == nil ||
		pool == nil || queriesForTx == nil || !settings.Enabled ||
		settings.PrincipalID <= 0 || settings.Origin == "" || strings.TrimSpace(limiterKey) == "" {
		return nil, fmt.Errorf("invalid e2e sign-in configuration")
	}
	dummyHash, err := auth.CoreServices().PasswordService.Hash("not-an-e2e-credential")
	if err != nil {
		return nil, fmt.Errorf("create e2e dummy password hash: %w", err)
	}
	jwtService, ok := auth.ServiceRegistry.Get(authulamodels.ServiceJWT.String()).(jwtservices.TokenService)
	if !ok {
		return nil, fmt.Errorf("authula JWT service is unavailable")
	}
	return &e2eSignInHandler{
		auth:          auth,
		emailPassword: emailPassword,
		authSvc:       authSvc,
		jwtService:    jwtService,
		pool:          pool,
		queriesForTx:  queriesForTx,
		settings:      settings,
		limiterKey:    []byte(limiterKey),
		passwordSlot:  make(chan struct{}, 1),
		dummyHash:     dummyHash,
		now:           time.Now,
	}, nil
}

func (h *e2eSignInHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}
	_, transportAllowed := e2eRequestTransport(r, h.settings)
	if !transportAllowed {
		writeE2EAuthJSON(w, http.StatusForbidden, map[string]any{"message": "request denied"})
		logE2ELoginAudit(r, h.settings.PrincipalID, "transport_denied")
		return
	}
	if !e2eSignInOriginAllowed(r.Header.Get("Origin"), h.settings.Origin) {
		writeE2EAuthJSON(w, http.StatusForbidden, map[string]any{"message": "request denied"})
		logE2ELoginAudit(r, h.settings.PrincipalID, "origin_denied")
		return
	}
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		writeE2EAuthJSON(w, http.StatusUnsupportedMediaType, map[string]any{"message": "invalid request"})
		logE2ELoginAudit(r, h.settings.PrincipalID, "content_type_denied")
		return
	}

	clientAddress := trustedClientAddress(r, h.settings.TrustedProxies)
	clientHash := h.subjectHash(clientAddress.String())
	retryAfter, err := h.reserveLoginAttempt(r.Context(), clientHash)
	if err != nil {
		writeE2EAuthJSON(w, http.StatusServiceUnavailable, map[string]any{"message": "sign-in unavailable"})
		logE2ELoginAudit(r, h.settings.PrincipalID, "limiter_error")
		return
	}
	if retryAfter > 0 {
		w.Header().Set("Retry-After", retryAfterHeader(retryAfter))
		writeE2EAuthJSON(w, http.StatusTooManyRequests, map[string]any{"message": "try again later"})
		logE2ELoginAudit(r, h.settings.PrincipalID, "rate_limited")
		return
	}

	select {
	case h.passwordSlot <- struct{}{}:
		defer func() { <-h.passwordSlot }()
	default:
		h.releaseLoginAttempt(r.Context(), clientHash)
		w.Header().Set("Retry-After", "1")
		writeE2EAuthJSON(w, http.StatusTooManyRequests, map[string]any{"message": "try again later"})
		logE2ELoginAudit(r, h.settings.PrincipalID, "password_worker_busy")
		return
	}

	input, runID, ok := decodeE2ESignInRequest(w, r)
	if !ok {
		logE2ELoginAudit(r, h.settings.PrincipalID, "invalid_request")
		return
	}

	session, principal, err := h.authenticateAndCreateSession(
		r.Context(),
		input,
		runID,
		clientAddress,
		boundedUserAgent(r.UserAgent()),
	)
	if errors.Is(err, authsvc.ErrInvalidE2ECredentials) {
		writeE2EAuthJSON(w, http.StatusUnauthorized, map[string]any{"message": "invalid credentials"})
		logE2ELoginAudit(r, h.settings.PrincipalID, "denied")
		return
	}
	if errors.Is(err, errAnotherE2ERunActive) {
		h.releaseLoginAttempt(r.Context(), clientHash)
		writeE2EAuthJSON(w, http.StatusConflict, map[string]any{"message": "another test run is active"})
		logE2ELoginAudit(r, h.settings.PrincipalID, "run_conflict")
		return
	}
	if err != nil {
		h.releaseLoginAttempt(r.Context(), clientHash)
		slog.Error("E2E sign-in failed", slog.Any("error", err))
		writeE2EAuthJSON(w, http.StatusInternalServerError, map[string]any{"message": "sign-in failed"})
		logE2ELoginAudit(r, h.settings.PrincipalID, "session_error")
		return
	}

	h.releaseLoginAttempt(r.Context(), clientHash)
	writeE2EAuthJSON(w, http.StatusOK, map[string]any{
		"principalId":  principal.User.ID,
		"access_token": session.Token,
		"user": map[string]any{
			"username":          principal.User.Username,
			"name":              principal.User.Name,
			"roles":             principal.User.Roles.ToProto(),
			"regions":           principal.User.Regions.ToProto(),
			"provider":          principal.User.Provider,
			"telegramConnected": principal.User.TelegramConnected,
			"googleEmail":       principal.User.GoogleEmail,
		},
	})
	logE2ELoginAudit(r, h.settings.PrincipalID, "success")
}

type createdE2ESession struct {
	Token     string
	ID        string
	ExpiresAt time.Time
}

func (h *e2eSignInHandler) authenticateAndCreateSession(
	ctx context.Context,
	input e2eSignInRequest,
	runID uuid.UUID,
	clientAddress netip.Addr,
	userAgent string,
) (createdE2ESession, authsvc.E2EPrincipal, error) {
	tx, err := h.pool.Begin(ctx)
	if err != nil {
		return createdE2ESession{}, authsvc.E2EPrincipal{}, fmt.Errorf("begin login lock: %w", err)
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
	queries := h.queriesForTx(tx)
	if err = queries.AcquireE2EAdvisoryLock(ctx, authsvc.E2ELoginLockKey); err != nil {
		return createdE2ESession{}, authsvc.E2EPrincipal{}, fmt.Errorf("lock e2e login: %w", err)
	}
	if err = queries.AcquireE2EAdvisoryLock(ctx, authsvc.E2ELifecycleLockKey); err != nil {
		return createdE2ESession{}, authsvc.E2EPrincipal{}, fmt.Errorf("lock e2e lifecycle: %w", err)
	}

	principal, err := h.authSvc.ResolveE2EPrincipalByUsername(
		ctx,
		h.settings.PrincipalID,
		input.Username,
	)
	if err != nil {
		h.auth.CoreServices().PasswordService.Verify(input.Password, h.dummyHash)
		return createdE2ESession{}, authsvc.E2EPrincipal{}, err
	}

	now := h.now().UTC()
	expiresAt := now.Add(e2eSessionTTL)
	authulaUser, err := h.auth.CoreServices().UserService.GetByID(ctx, principal.AuthulaUserID)
	if err != nil || authulaUser == nil || authulaUser.ID != principal.AuthulaUserID ||
		!authsvc.IsMarkedE2EAuthulaMetadata(authulaUser.Metadata) {
		return createdE2ESession{}, authsvc.E2EPrincipal{}, authsvc.ErrInvalidE2ECredentials
	}
	ipAddress := clientAddress.String()
	signInCtx := context.WithValue(ctx, e2eEmailPasswordContextKey{}, true)
	result, err := h.emailPassword.Api.SignIn(
		signInCtx,
		authulaUser.Email,
		input.Password,
		nil,
		&ipAddress,
		&userAgent,
	)
	if errors.Is(err, emailpasswordconstants.ErrInvalidCredentials) ||
		errors.Is(err, authsvc.ErrInvalidE2ECredentials) {
		return createdE2ESession{}, authsvc.E2EPrincipal{}, authsvc.ErrInvalidE2ECredentials
	}
	if err != nil || result == nil || result.User == nil || result.Session == nil ||
		result.User.ID != principal.AuthulaUserID {
		return createdE2ESession{}, authsvc.E2EPrincipal{}, fmt.Errorf("authenticate e2e principal")
	}
	created := result.Session
	deleteCreated := true
	defer func() {
		if deleteCreated {
			cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), e2eCleanupTimeout)
			defer cancel()
			_ = h.auth.CoreServices().SessionService.Delete(cleanupCtx, created.ID)
		}
	}()
	created.ExpiresAt = expiresAt
	created, err = h.auth.CoreServices().SessionService.Update(ctx, created)
	if err != nil || created == nil {
		return createdE2ESession{}, authsvc.E2EPrincipal{}, fmt.Errorf("limit e2e session lifetime")
	}
	if err = prepareE2ERun(ctx, queries, principal.User.ID, runID, now, expiresAt); err != nil {
		return createdE2ESession{}, authsvc.E2EPrincipal{}, err
	}

	if err = queries.DeleteE2ESessionsByAppUserID(ctx, principal.User.ID); err != nil {
		return createdE2ESession{}, authsvc.E2EPrincipal{}, fmt.Errorf("delete previous e2e binding: %w", err)
	}

	err = queries.CreateE2ETestSession(ctx, db.CreateE2ETestSessionParams{
		AuthulaSessionID:  created.ID,
		AppUserID:         principal.User.ID,
		RunID:             pgUUID(runID),
		CredentialVersion: principal.CredentialVersion,
		ExpiresAt:         pgTimestamptz(created.ExpiresAt),
	})
	if err != nil {
		return createdE2ESession{}, authsvc.E2EPrincipal{}, fmt.Errorf("bind e2e session: %w", err)
	}
	if err = tx.Commit(ctx); err != nil {
		return createdE2ESession{}, authsvc.E2EPrincipal{}, fmt.Errorf("commit e2e session: %w", err)
	}
	tokenPair, err := h.jwtService.GenerateUserToken(
		ctx,
		principal.AuthulaUserID,
		created.ID,
		nil,
	)
	if err != nil {
		return createdE2ESession{}, authsvc.E2EPrincipal{}, fmt.Errorf("generate e2e JWT: %w", err)
	}
	deleteCreated = false
	return createdE2ESession{
		Token: tokenPair.AccessToken, ID: created.ID, ExpiresAt: created.ExpiresAt,
	}, principal, nil
}

func prepareE2ERun(
	ctx context.Context,
	queries e2eQueries,
	principalID int32,
	runID uuid.UUID,
	now time.Time,
	expiresAt time.Time,
) error {
	ownerAllowsRun, err := queries.E2ESuiteOwnerAllowsRun(
		ctx,
		db.E2ESuiteOwnerAllowsRunParams{RunID: pgUUID(runID), AppUserID: principalID},
	)
	if err != nil {
		return fmt.Errorf("verify e2e suite owner: %w", err)
	}
	if !ownerAllowsRun {
		return errAnotherE2ERunActive
	}

	err = queries.MarkExpiredE2ETestRunsRecoveryRequired(
		ctx,
		db.MarkExpiredE2ETestRunsRecoveryRequiredParams{
			ObservedAt: pgTimestamptz(now),
			AppUserID:  principalID,
		},
	)
	if err != nil {
		return fmt.Errorf("expire stale e2e run: %w", err)
	}

	unfinishedRun, err := queries.GetUnfinishedE2ETestRunForUpdate(ctx, principalID)
	if err == nil {
		if unfinishedRun.State != "active" || !unfinishedRun.RunID.Valid ||
			unfinishedRun.RunID.Bytes != [16]byte(runID) {
			return errAnotherE2ERunActive
		}
	}
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("inspect active e2e run: %w", err)
	}

	rowsAffected, err := queries.UpsertActiveE2ETestRun(ctx, db.UpsertActiveE2ETestRunParams{
		RunID:     pgUUID(runID),
		AppUserID: principalID,
		StartedAt: pgTimestamptz(now),
		ExpiresAt: pgTimestamptz(expiresAt),
	})
	if err != nil {
		return fmt.Errorf("register e2e run: %w", err)
	}
	if rowsAffected != 1 {
		return errAnotherE2ERunActive
	}
	return nil
}

func decodeE2ESignInRequest(
	w http.ResponseWriter,
	r *http.Request,
) (e2eSignInRequest, uuid.UUID, bool) {
	var input e2eSignInRequest
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, e2eLoginBodyLimit))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil || decoder.Decode(&struct{}{}) != io.EOF {
		writeE2EAuthJSON(w, http.StatusBadRequest, map[string]any{"message": "invalid request"})
		return e2eSignInRequest{}, uuid.Nil, false
	}
	input.Username = strings.TrimSpace(input.Username)
	runID, err := uuid.Parse(input.RunID)
	if input.Username == "" || input.Password == "" || err != nil || runID.String() != input.RunID {
		writeE2EAuthJSON(w, http.StatusBadRequest, map[string]any{"message": "invalid request"})
		return e2eSignInRequest{}, uuid.Nil, false
	}
	return input, runID, true
}

func (h *e2eSignInHandler) reserveLoginAttempt(
	ctx context.Context,
	clientHash string,
) (time.Duration, error) {
	tx, err := h.pool.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("begin e2e limiter transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
	queries := h.queriesForTx(tx)
	if err = queries.AcquireE2EAdvisoryLock(ctx, e2eRateLimitLockKey); err != nil {
		return 0, fmt.Errorf("lock e2e limiter: %w", err)
	}

	now := h.now().UTC()
	windowStart := now.Add(-e2eLoginWindow)
	if err = queries.DeleteExpiredE2ELoginRateLimits(ctx, pgTimestamptz(windowStart)); err != nil {
		return 0, fmt.Errorf("prune e2e limiter: %w", err)
	}

	globalHash := h.subjectHash("global")
	globalAttempts, globalStarted, err := loginLimitState(ctx, queries, "global", globalHash)
	if err != nil {
		return 0, err
	}
	clientAttempts, clientStarted, err := loginLimitState(ctx, queries, "client", clientHash)
	if err != nil {
		return 0, err
	}
	if globalAttempts >= e2eLoginMaxGlobalFailures {
		return remainingWindow(now, globalStarted), nil
	}
	if clientAttempts >= e2eLoginMaxClientFailures {
		return remainingWindow(now, clientStarted), nil
	}

	if err = incrementLoginLimit(ctx, queries, "global", globalHash, now); err != nil {
		return 0, err
	}
	if err = incrementLoginLimit(ctx, queries, "client", clientHash, now); err != nil {
		return 0, err
	}
	if err = tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("commit e2e limiter reservation: %w", err)
	}
	return 0, nil
}

func (h *e2eSignInHandler) releaseLoginAttempt(ctx context.Context, clientHash string) {
	cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), e2eCleanupTimeout)
	defer cancel()
	tx, err := h.pool.Begin(cleanupCtx)
	if err != nil {
		return
	}
	defer func() { _ = tx.Rollback(cleanupCtx) }()
	queries := h.queriesForTx(tx)
	if err = queries.AcquireE2EAdvisoryLock(cleanupCtx, e2eRateLimitLockKey); err != nil {
		return
	}
	for _, item := range []struct {
		scope string
		hash  string
	}{
		{scope: "global", hash: h.subjectHash("global")},
		{scope: "client", hash: clientHash},
	} {
		params := db.DeleteSingleE2ELoginRateLimitParams{
			Scope: item.scope, SubjectHash: item.hash,
		}
		if err = queries.DeleteSingleE2ELoginRateLimit(cleanupCtx, params); err != nil {
			return
		}
		if err = queries.DecrementE2ELoginRateLimit(
			cleanupCtx,
			db.DecrementE2ELoginRateLimitParams(params),
		); err != nil {
			return
		}
	}
	_ = tx.Commit(cleanupCtx)
}

func loginLimitState(
	ctx context.Context,
	queries e2eQueries,
	scope string,
	subjectHash string,
) (int, time.Time, error) {
	row, err := queries.GetE2ELoginRateLimit(ctx, db.GetE2ELoginRateLimitParams{
		Scope: scope, SubjectHash: subjectHash,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, time.Time{}, nil
	}
	if err != nil {
		return 0, time.Time{}, fmt.Errorf("read e2e limiter state: %w", err)
	}
	if !row.WindowStartedAt.Valid {
		return 0, time.Time{}, fmt.Errorf("read e2e limiter state: invalid window")
	}
	return int(row.Attempts), row.WindowStartedAt.Time, nil
}

func incrementLoginLimit(
	ctx context.Context,
	queries e2eQueries,
	scope string,
	subjectHash string,
	now time.Time,
) error {
	err := queries.IncrementE2ELoginRateLimit(ctx, db.IncrementE2ELoginRateLimitParams{
		Scope: scope, SubjectHash: subjectHash, WindowStartedAt: pgTimestamptz(now),
	})
	if err != nil {
		return fmt.Errorf("reserve e2e limiter slot: %w", err)
	}
	return nil
}

func remainingWindow(now, started time.Time) time.Duration {
	if started.IsZero() {
		return e2eLoginWindow
	}
	remaining := started.Add(e2eLoginWindow).Sub(now)
	if remaining < time.Second {
		return time.Second
	}
	return remaining
}

func trustedClientAddress(r *http.Request, trustedProxies []netip.Prefix) netip.Addr {
	peer := remoteAddress(r.RemoteAddr)
	if !addressInPrefixes(peer, trustedProxies) {
		return peer
	}
	forwarded := strings.Split(r.Header.Get("X-Forwarded-For"), ",")
	for index := len(forwarded) - 1; index >= 0; index-- {
		candidate, err := netip.ParseAddr(strings.TrimSpace(forwarded[index]))
		if err != nil {
			return peer
		}
		candidate = candidate.Unmap()
		if !addressInPrefixes(candidate, trustedProxies) {
			return candidate
		}
	}
	return peer
}

func e2eSignInOriginAllowed(requestOrigin, configuredOrigin string) bool {
	if requestOrigin == configuredOrigin {
		return true
	}
	configured, configuredErr := url.Parse(configuredOrigin)
	request, requestErr := url.Parse(requestOrigin)
	if configuredErr != nil || requestErr != nil {
		return false
	}
	if !isLoopbackHostname(request.Hostname()) || !isLoopbackHostname(configured.Hostname()) {
		return false
	}
	if request.Scheme != configured.Scheme {
		return false
	}
	return request.Hostname() == configured.Hostname()
}

func isLoopbackHostname(hostname string) bool {
	if strings.EqualFold(hostname, "localhost") {
		return true
	}
	address := net.ParseIP(hostname)
	return address != nil && address.IsLoopback()
}

func e2eRequestTransport(
	r *http.Request,
	settings config.E2EPasswordAuthSettings,
) (secure bool, allowed bool) {
	if settings.InsecureLoopbackHTTP &&
		e2eSignInOriginAllowed(r.Header.Get("Origin"), settings.Origin) &&
		isLoopbackHostname((&url.URL{Host: r.Host}).Hostname()) {
		return false, true
	}
	if r.TLS != nil {
		return true, true
	}

	peer := remoteAddress(r.RemoteAddr)
	if peer.IsValid() && addressInPrefixes(peer, settings.TrustedProxies) &&
		forwardedProto(r.Header.Get("X-Forwarded-Proto")) == "https" {
		return true, true
	}
	if settings.InsecureLoopbackHTTP && directPeerIsLocal(r.RemoteAddr) {
		return false, true
	}
	return false, false
}

func forwardedProto(value string) string {
	parts := strings.Split(value, ",")
	if len(parts) == 0 {
		return ""
	}
	return strings.ToLower(strings.TrimSpace(parts[len(parts)-1]))
}

func directPeerIsLocal(remoteAddr string) bool {
	trimmed := strings.TrimSpace(remoteAddr)
	if strings.HasPrefix(trimmed, "/") || strings.HasPrefix(trimmed, "@") ||
		strings.EqualFold(trimmed, "unix") {
		return true
	}
	address := remoteAddress(trimmed)
	return address.IsValid() && address.IsLoopback()
}

func remoteAddress(remoteAddr string) netip.Addr {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		host = remoteAddr
	}
	address, err := netip.ParseAddr(strings.TrimSpace(host))
	if err != nil {
		return netip.Addr{}
	}
	return address.Unmap()
}

func addressInPrefixes(address netip.Addr, prefixes []netip.Prefix) bool {
	for _, prefix := range prefixes {
		if prefix.Contains(address) {
			return true
		}
	}
	return false
}

func (h *e2eSignInHandler) subjectHash(subject string) string {
	mac := hmac.New(sha256.New, h.limiterKey)
	_, _ = io.WriteString(mac, subject)
	return hex.EncodeToString(mac.Sum(nil))
}

func boundedUserAgent(value string) string {
	const maxUserAgentLength = 512
	if len(value) <= maxUserAgentLength {
		return value
	}
	return value[:maxUserAgentLength]
}

func retryAfterHeader(duration time.Duration) string {
	seconds := int64((duration + time.Second - 1) / time.Second)
	if seconds < 1 {
		seconds = 1
	}
	return fmt.Sprintf("%d", seconds)
}

func pgUUID(value uuid.UUID) pgtype.UUID {
	return pgtype.UUID{Bytes: [16]byte(value), Valid: true}
}

func pgTimestamptz(value time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: value, Valid: true}
}

func writeE2EAuthJSON(w http.ResponseWriter, status int, payload map[string]any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func logE2ELoginAudit(r *http.Request, principalID int32, outcome string) {
	logger.Info(r.Context(), "E2E principal audit",
		slog.String("event", "e2e_authentication"),
		slog.Int64("principal_id", int64(principalID)),
		slog.String("procedure", e2eSignInPath),
		slog.String("outcome", outcome),
	)
}
