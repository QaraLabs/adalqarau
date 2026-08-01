package e2eprincipal

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"

	authula "github.com/Authula/authula"
	authulaconfig "github.com/Authula/authula/config"
	authulamodels "github.com/Authula/authula/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	authmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	authsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/auth"
)

const (
	operatorCleanupTimeout = 5 * time.Second
	authulaManagedPassword = "authula-managed"
)

var e2eUsernamePattern = regexp.MustCompile(`^[a-z][a-z0-9._-]{2,63}$`)

type credential struct {
	AppUserID         int32
	Username          string
	Provider          string
	GoogleSub         *string
	GoogleEmail       *string
	Regions           []int32
	Name              *string
	Roles             []int32
	TelegramID        *int64
	AuthulaUserID     string
	PasswordHash      string
	Enabled           bool
	CredentialVersion int64
}

type Queries interface {
	AcquireE2EAdvisoryLock(context.Context, int64) error
	CreateE2EAppUser(context.Context, db.CreateE2EAppUserParams) (int32, error)
	CreateE2ETestCredential(context.Context, db.CreateE2ETestCredentialParams) error
	DeleteE2ESessionsByAppUserID(context.Context, int32) error
	GetE2ECredentialByAppUserID(context.Context, int32) (db.GetE2ECredentialByAppUserIDRow, error)
	GetE2ECredentialForUpdate(context.Context, int32) (db.GetE2ECredentialForUpdateRow, error)
	GetE2ECredentialSingletonForUpdate(context.Context) (db.GetE2ECredentialSingletonForUpdateRow, error)
	GetUnfinishedE2ETestRunForUpdate(
		context.Context,
		int32,
	) (db.GetUnfinishedE2ETestRunForUpdateRow, error)
	RepairE2EAppPrincipal(context.Context, db.RepairE2EAppPrincipalParams) (int64, error)
	RotateE2ETestCredentialDisabled(context.Context, db.RotateE2ETestCredentialDisabledParams) error
	SetE2ETestCredentialEnabled(context.Context, db.SetE2ETestCredentialEnabledParams) error
}

type QueriesForTx func(pgx.Tx) Queries

func Run(
	ctx context.Context,
	args []string,
	stdin io.Reader,
	stdout io.Writer,
	queriesForTx QueriesForTx,
) error {
	if len(args) == 0 {
		return fmt.Errorf("operation is required: provision, rotate, disable, or status")
	}
	cfg, err := config.LoadConfig()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	pool, err := pgxpool.New(ctx, config.DatabaseDSN(*cfg))
	if err != nil {
		return fmt.Errorf("connect app database: %w", err)
	}
	defer pool.Close()
	if err = pool.Ping(ctx); err != nil {
		return fmt.Errorf("ping app database: %w", err)
	}
	if queriesForTx == nil {
		return fmt.Errorf("database queries are required")
	}

	auth := newAuthulaCore(*cfg)
	defer func() {
		_ = auth.CloseSystems()
		_ = auth.ClosePlugins()
	}()

	switch args[0] {
	case "provision":
		username, password, parseErr := parseProvision(args[1:], stdin)
		if parseErr != nil {
			return parseErr
		}
		return provision(ctx, pool, queriesForTx, auth, username, password, stdout)
	case "rotate":
		principalID, password, parseErr := parseRotate(args[1:], stdin)
		if parseErr != nil {
			return parseErr
		}
		return rotate(ctx, pool, queriesForTx, auth, principalID, password, stdout)
	case "disable", "status":
		principalID, parseErr := parsePrincipalID(args[0], args[1:])
		if parseErr != nil {
			return parseErr
		}
		if args[0] == "disable" {
			return disable(ctx, pool, queriesForTx, auth, principalID, stdout)
		}
		return status(ctx, pool, queriesForTx, auth, principalID, stdout)
	default:
		return fmt.Errorf("unsupported operation")
	}
}

func parseProvision(args []string, stdin io.Reader) (string, []byte, error) {
	if rejectsPasswordArgument(args) {
		return "", nil, fmt.Errorf("password must be supplied only through stdin")
	}
	fs := flag.NewFlagSet("provision", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	username := fs.String("username", "", "principal username")
	passwordStdin := fs.Bool("password-stdin", false, "read password from stdin")
	if err := fs.Parse(args); err != nil || fs.NArg() != 0 || !*passwordStdin {
		return "", nil, fmt.Errorf("--username and --password-stdin are required")
	}
	normalizedUsername := strings.ToLower(strings.TrimSpace(*username))
	if !e2eUsernamePattern.MatchString(normalizedUsername) {
		return "", nil, fmt.Errorf("username must be 3 to 64 lowercase ASCII characters")
	}
	password, err := readPassword(stdin)
	if err != nil {
		return "", nil, err
	}
	return normalizedUsername, password, nil
}

func parseRotate(args []string, stdin io.Reader) (int32, []byte, error) {
	if rejectsPasswordArgument(args) {
		return 0, nil, fmt.Errorf("password must be supplied only through stdin")
	}
	fs := flag.NewFlagSet("rotate", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	principalID := fs.Int64("principal-id", 0, "immutable app principal ID")
	passwordStdin := fs.Bool("password-stdin", false, "read password from stdin")
	if err := fs.Parse(args); err != nil || fs.NArg() != 0 || !*passwordStdin ||
		*principalID <= 0 || *principalID > math.MaxInt32 {
		return 0, nil, fmt.Errorf("--principal-id and --password-stdin are required")
	}
	password, err := readPassword(stdin)
	if err != nil {
		return 0, nil, err
	}
	return int32(*principalID), password, nil
}

func rejectsPasswordArgument(args []string) bool {
	for _, arg := range args {
		if arg == "--password" || strings.HasPrefix(arg, "--password=") {
			return true
		}
	}
	return false
}

func parsePrincipalID(operation string, args []string) (int32, error) {
	fs := flag.NewFlagSet(operation, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	principalID := fs.Int64("principal-id", 0, "immutable app principal ID")
	if err := fs.Parse(args); err != nil || fs.NArg() != 0 ||
		*principalID <= 0 || *principalID > math.MaxInt32 {
		return 0, fmt.Errorf("valid --principal-id is required")
	}
	return int32(*principalID), nil
}

func readPassword(stdin io.Reader) ([]byte, error) {
	password, err := io.ReadAll(io.LimitReader(stdin, 67))
	if err != nil {
		return nil, fmt.Errorf("read password: %w", err)
	}
	password = bytes.TrimSuffix(password, []byte("\n"))
	password = bytes.TrimSuffix(password, []byte("\r"))
	if len(password) < 32 || len(password) > 64 || bytes.ContainsAny(password, "\x00\r\n") {
		return nil, fmt.Errorf("password must be 32 to 64 bytes without control line breaks")
	}
	return password, nil
}

func newAuthulaCore(cfg config.Config) *authula.Auth {
	databaseURL := strings.TrimSpace(os.Getenv("AUTHULA_DATABASE_URL"))
	if databaseURL == "" {
		databaseURL = config.DatabaseDSN(cfg)
	}
	secret := strings.TrimSpace(os.Getenv("AUTHULA_SECRET"))
	if secret == "" {
		secret = cfg.AuthSecretKey
	}
	coreConfig := authulaconfig.NewConfig(
		authulaconfig.WithAppName("AdalQarau E2E principal operator"),
		authulaconfig.WithSecret(secret),
		authulaconfig.WithDatabase(authulamodels.DatabaseConfig{Provider: "postgres", URL: databaseURL}),
	)
	return authula.New(&authula.AuthConfig{Config: coreConfig})
}

func beginLocked(
	ctx context.Context,
	pool *pgxpool.Pool,
	queriesForTx QueriesForTx,
) (pgx.Tx, Queries, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return nil, nil, err
	}
	queries := queriesForTx(tx)
	if err = queries.AcquireE2EAdvisoryLock(ctx, authsvc.E2ELoginLockKey); err != nil {
		_ = tx.Rollback(context.WithoutCancel(ctx))
		return nil, nil, err
	}
	if err = queries.AcquireE2EAdvisoryLock(ctx, authsvc.E2ELifecycleLockKey); err != nil {
		_ = tx.Rollback(context.WithoutCancel(ctx))
		return nil, nil, err
	}
	return tx, queries, nil
}

func provision(
	ctx context.Context,
	pool *pgxpool.Pool,
	queriesForTx QueriesForTx,
	auth *authula.Auth,
	username string,
	password []byte,
	stdout io.Writer,
) error {
	tx, queries, err := beginLocked(ctx, pool, queriesForTx)
	if err != nil {
		return fmt.Errorf("begin provision transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()

	existing, err := findCredentialForUpdate(ctx, queries, 0)
	if err == nil {
		if existing.Username != username {
			return fmt.Errorf("the singleton e2e principal already has a different username")
		}
		if err = validateImmutableCredential(existing, existing.AppUserID); err != nil {
			return err
		}
		if err = validateAuthulaMarker(ctx, auth, existing.AuthulaUserID); err != nil {
			return err
		}
		account, accountErr := authulaEmailAccount(ctx, auth, existing.AuthulaUserID)
		if accountErr != nil {
			return accountErr
		}
		if account == nil {
			if !auth.CoreServices().PasswordService.Verify(string(password), existing.PasswordHash) {
				return fmt.Errorf("credential exists; use rotate for a new password")
			}
			if err = createAuthulaEmailAccount(ctx, auth, existing.AuthulaUserID, password); err != nil {
				return err
			}
		} else if account.Password == nil ||
			!auth.CoreServices().PasswordService.Verify(string(password), *account.Password) {
			return fmt.Errorf("credential exists; use rotate for a new password")
		}
		if existing.PasswordHash != authulaManagedPassword {
			if err = queries.RotateE2ETestCredentialDisabled(
				ctx,
				db.RotateE2ETestCredentialDisabledParams{
					AppUserID: existing.AppUserID, PasswordHash: authulaManagedPassword,
				},
			); err != nil {
				return fmt.Errorf("retire application password hash: %w", err)
			}
			if err = queries.SetE2ETestCredentialEnabled(ctx, db.SetE2ETestCredentialEnabledParams{
				AppUserID: existing.AppUserID, Enabled: existing.Enabled,
			}); err != nil {
				return fmt.Errorf("restore credential state: %w", err)
			}
		}
		if err = repairAppPrincipal(ctx, queries, existing.AppUserID, existing.AuthulaUserID, username); err != nil {
			return err
		}
		repaired, findErr := findCredential(ctx, queries, existing.AppUserID)
		if findErr != nil {
			return fmt.Errorf("verify repaired principal: %w", findErr)
		}
		if err = validateCredential(repaired, existing.AppUserID); err != nil {
			return err
		}
		if err = tx.Commit(ctx); err != nil {
			return fmt.Errorf("commit principal repair: %w", err)
		}
		_, _ = fmt.Fprintf(stdout, "principal_id=%d state=%s binding=valid\n", existing.AppUserID, enabledState(existing.Enabled))
		return nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("inspect singleton credential: %w", err)
	}

	metadata := map[string]any{authsvc.E2EAuthulaMetadataKey: true}
	syntheticEmail := "e2e-" + uuid.NewString() + "@adalqarau.invalid"
	authulaUser, err := auth.CoreServices().UserService.Create(
		ctx,
		authsvc.E2EPrincipalName,
		syntheticEmail,
		true,
		nil,
		metadata,
	)
	if err != nil {
		return fmt.Errorf("create authula principal: %w", err)
	}
	deleteCreated := true
	defer func() {
		if !deleteCreated {
			return
		}
		cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), operatorCleanupTimeout)
		defer cancel()
		_ = auth.CoreServices().UserService.Delete(cleanupCtx, authulaUser.ID)
	}()

	if err = createAuthulaEmailAccount(ctx, auth, authulaUser.ID, password); err != nil {
		return err
	}
	var appUserID int32
	principalName := authsvc.E2EPrincipalName
	appUserID, err = queries.CreateE2EAppUser(ctx, db.CreateE2EAppUserParams{
		Username: username,
		RegionID: region.AllConcreteRegions().ToInt32s(),
		Name:     &principalName,
		RoleIds:  []int32{int32(authmodel.UserRoleAdmin)},
	})
	if err != nil {
		return fmt.Errorf("create app principal: %w", err)
	}
	if err = queries.CreateE2ETestCredential(ctx, db.CreateE2ETestCredentialParams{
		AppUserID: appUserID, AuthulaUserID: authulaUser.ID, PasswordHash: authulaManagedPassword,
	}); err != nil {
		return fmt.Errorf("bind e2e credential: %w", err)
	}
	if err = tx.Commit(ctx); err != nil {
		commitErr := err
		reconcileCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), operatorCleanupTimeout)
		defer cancel()
		committed, reconcileErr := reconcileProvision(
			reconcileCtx,
			pool,
			queriesForTx,
			appUserID,
			username,
			authulaUser.ID,
		)
		if reconcileErr != nil {
			deleteCreated = false
			return fmt.Errorf(
				"commit provision transaction was ambiguous; Authula principal retained for reconciliation: %w",
				errors.Join(commitErr, reconcileErr),
			)
		}
		if !committed {
			return fmt.Errorf("commit provision transaction: %w", commitErr)
		}
		deleteCreated = false
		_, _ = fmt.Fprintf(
			stdout,
			"principal_id=%d state=enabled binding=valid commit=reconciled\n",
			appUserID,
		)
		return nil
	}
	deleteCreated = false
	_, _ = fmt.Fprintf(stdout, "principal_id=%d state=enabled binding=valid\n", appUserID)
	return nil
}

func rotate(
	ctx context.Context,
	pool *pgxpool.Pool,
	queriesForTx QueriesForTx,
	auth *authula.Auth,
	principalID int32,
	password []byte,
	stdout io.Writer,
) error {
	tx, queries, err := beginLocked(ctx, pool, queriesForTx)
	if err != nil {
		return fmt.Errorf("begin rotation transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
	current, err := findCredentialForUpdate(ctx, queries, principalID)
	if err != nil {
		return fmt.Errorf("find principal: %w", err)
	}
	if err = validateImmutableCredential(current, principalID); err != nil {
		return err
	}
	if err = validateAuthulaMarker(ctx, auth, current.AuthulaUserID); err != nil {
		return err
	}
	account, err := authulaEmailAccount(ctx, auth, current.AuthulaUserID)
	if err != nil {
		return err
	}
	if account == nil {
		if err = createAuthulaEmailAccount(ctx, auth, current.AuthulaUserID, password); err != nil {
			return err
		}
	} else {
		hash, hashErr := auth.CoreServices().PasswordService.Hash(string(password))
		if hashErr != nil {
			return fmt.Errorf("hash authula password: %w", hashErr)
		}
		account.Password = &hash
		if _, err = auth.CoreServices().AccountService.Update(ctx, account); err != nil {
			return fmt.Errorf("update authula password: %w", err)
		}
	}
	if err = queries.RotateE2ETestCredentialDisabled(
		ctx,
		db.RotateE2ETestCredentialDisabledParams{
			AppUserID: principalID, PasswordHash: authulaManagedPassword,
		},
	); err != nil {
		return fmt.Errorf("disable credential for rotation: %w", err)
	}
	if err = clearDurableSessionsAndRuns(ctx, queries, principalID); err != nil {
		return err
	}
	if err = repairAppPrincipal(ctx, queries, principalID, current.AuthulaUserID, current.Username); err != nil {
		return err
	}
	repaired, err := findCredential(ctx, queries, principalID)
	if err != nil {
		return fmt.Errorf("verify repaired principal: %w", err)
	}
	if err = validateCredential(repaired, principalID); err != nil {
		return err
	}
	revokeErr := auth.CoreServices().SessionService.DeleteAllByUserID(ctx, current.AuthulaUserID)
	if revokeErr == nil {
		if err = queries.SetE2ETestCredentialEnabled(ctx, db.SetE2ETestCredentialEnabledParams{
			AppUserID: principalID, Enabled: true,
		}); err != nil {
			return fmt.Errorf("enable rotated credential: %w", err)
		}
	}
	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit credential rotation: %w", err)
	}
	if revokeErr != nil {
		return fmt.Errorf("sessions could not be revoked; credential remains disabled: %w", revokeErr)
	}
	_, _ = fmt.Fprintf(stdout, "principal_id=%d state=enabled binding=valid\n", principalID)
	return nil
}

func disable(
	ctx context.Context,
	pool *pgxpool.Pool,
	queriesForTx QueriesForTx,
	auth *authula.Auth,
	principalID int32,
	stdout io.Writer,
) error {
	tx, queries, err := beginLocked(ctx, pool, queriesForTx)
	if err != nil {
		return fmt.Errorf("begin disable transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
	current, err := findCredentialForUpdate(ctx, queries, principalID)
	if err != nil {
		return fmt.Errorf("find principal: %w", err)
	}
	if err = validateImmutableCredential(current, principalID); err != nil {
		return err
	}
	if err = queries.SetE2ETestCredentialEnabled(ctx, db.SetE2ETestCredentialEnabledParams{
		AppUserID: principalID, Enabled: false,
	}); err != nil {
		return fmt.Errorf("disable credential: %w", err)
	}
	if err = clearDurableSessionsAndRuns(ctx, queries, principalID); err != nil {
		return err
	}
	if err = repairAppPrincipal(ctx, queries, principalID, current.AuthulaUserID, current.Username); err != nil {
		return err
	}
	revokeErr := auth.CoreServices().SessionService.DeleteAllByUserID(ctx, current.AuthulaUserID)
	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit disabled credential: %w", err)
	}
	if revokeErr != nil {
		return fmt.Errorf("credential disabled but authula session revocation failed: %w", revokeErr)
	}
	_, _ = fmt.Fprintf(stdout, "principal_id=%d state=disabled binding=valid\n", principalID)
	return nil
}

func status(
	ctx context.Context,
	pool *pgxpool.Pool,
	queriesForTx QueriesForTx,
	auth *authula.Auth,
	principalID int32,
	stdout io.Writer,
) error {
	tx, queries, err := beginLocked(ctx, pool, queriesForTx)
	if err != nil {
		return fmt.Errorf("begin status transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
	current, err := findCredentialForUpdate(ctx, queries, principalID)
	if err != nil {
		return fmt.Errorf("find principal: %w", err)
	}
	if err = validateCredential(current, principalID); err != nil {
		return err
	}
	if err = validateAuthulaMarker(ctx, auth, current.AuthulaUserID); err != nil {
		return err
	}
	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("complete status check: %w", err)
	}
	_, _ = fmt.Fprintf(
		stdout,
		"principal_id=%d state=%s credential_version=%d binding=valid\n",
		principalID,
		enabledState(current.Enabled),
		current.CredentialVersion,
	)
	return nil
}

func clearDurableSessionsAndRuns(ctx context.Context, queries Queries, principalID int32) error {
	unfinished, err := queries.GetUnfinishedE2ETestRunForUpdate(ctx, principalID)
	if err == nil {
		return fmt.Errorf(
			"e2e run %v is %s; recover it before changing credentials",
			unfinished.RunID,
			unfinished.State,
		)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("inspect unfinished e2e run: %w", err)
	}
	if err = queries.DeleteE2ESessionsByAppUserID(ctx, principalID); err != nil {
		return fmt.Errorf("delete durable session binding: %w", err)
	}
	return nil
}

func reconcileProvision(
	ctx context.Context,
	pool *pgxpool.Pool,
	queriesForTx QueriesForTx,
	principalID int32,
	username string,
	authulaUserID string,
) (bool, error) {
	tx, queries, err := beginLocked(ctx, pool, queriesForTx)
	if err != nil {
		return false, fmt.Errorf("begin provision reconciliation: %w", err)
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
	current, err := findCredential(ctx, queries, principalID)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("read provision reconciliation: %w", err)
	}
	if current.Username != username || current.AuthulaUserID != authulaUserID ||
		validateCredential(current, principalID) != nil {
		return false, fmt.Errorf("provision reconciliation found an unexpected singleton binding")
	}
	if err = tx.Commit(ctx); err != nil {
		return false, fmt.Errorf("complete provision reconciliation: %w", err)
	}
	return true, nil
}

func findCredential(ctx context.Context, queries Queries, principalID int32) (credential, error) {
	row, err := queries.GetE2ECredentialByAppUserID(ctx, principalID)
	if err != nil {
		return credential{}, err
	}
	return credentialFromAppUserRow(row), nil
}

func findCredentialForUpdate(
	ctx context.Context,
	queries Queries,
	principalID int32,
) (credential, error) {
	if principalID == 0 {
		row, err := queries.GetE2ECredentialSingletonForUpdate(ctx)
		if err != nil {
			return credential{}, err
		}
		return credentialFromSingletonRow(row), nil
	}
	row, err := queries.GetE2ECredentialForUpdate(ctx, principalID)
	if err != nil {
		return credential{}, err
	}
	return credentialFromForUpdateRow(row), nil
}

func credentialFromAppUserRow(row db.GetE2ECredentialByAppUserIDRow) credential {
	return credential{
		AppUserID:         row.ID,
		Username:          row.Username,
		Provider:          row.Provider,
		GoogleSub:         row.GoogleSub,
		GoogleEmail:       row.GoogleEmail,
		Regions:           row.RegionID,
		Name:              row.Name,
		Roles:             row.RoleIds,
		TelegramID:        row.TelegramID,
		AuthulaUserID:     row.AuthulaUserID,
		PasswordHash:      row.PasswordHash,
		Enabled:           row.Enabled,
		CredentialVersion: row.CredentialVersion,
	}
}

func credentialFromForUpdateRow(row db.GetE2ECredentialForUpdateRow) credential {
	return credentialFromAppUserRow(db.GetE2ECredentialByAppUserIDRow(row))
}

func credentialFromSingletonRow(row db.GetE2ECredentialSingletonForUpdateRow) credential {
	return credentialFromAppUserRow(db.GetE2ECredentialByAppUserIDRow(row))
}

func validateCredential(current credential, expectedPrincipalID int32) error {
	if err := validateImmutableCredential(current, expectedPrincipalID); err != nil {
		return err
	}
	expectedRegions := region.AllConcreteRegions().ToInt32s()
	actualRegions := slices.Clone(current.Regions)
	slices.Sort(expectedRegions)
	slices.Sort(actualRegions)
	name := ""
	if current.Name != nil {
		name = *current.Name
	}
	if current.TelegramID != nil || name != authsvc.E2EPrincipalName ||
		!slices.Equal(actualRegions, expectedRegions) ||
		!slices.Equal(current.Roles, []int32{int32(authmodel.UserRoleAdmin)}) {
		return fmt.Errorf("e2e principal binding invariant mismatch")
	}
	return nil
}

func validateImmutableCredential(current credential, expectedPrincipalID int32) error {
	if current.AppUserID != expectedPrincipalID ||
		!e2eUsernamePattern.MatchString(current.Username) ||
		current.Provider != authmodel.ProviderE2E ||
		current.GoogleSub != nil || current.GoogleEmail != nil ||
		strings.TrimSpace(current.AuthulaUserID) == "" ||
		strings.TrimSpace(current.PasswordHash) == "" || current.CredentialVersion <= 0 {
		return fmt.Errorf("e2e principal immutable binding mismatch")
	}
	return nil
}

func repairAppPrincipal(
	ctx context.Context,
	queries Queries,
	principalID int32,
	authulaUserID string,
	username string,
) error {
	principalName := authsvc.E2EPrincipalName
	rowsAffected, err := queries.RepairE2EAppPrincipal(ctx, db.RepairE2EAppPrincipalParams{
		AppUserID:     principalID,
		RegionID:      region.AllConcreteRegions().ToInt32s(),
		RoleIds:       []int32{int32(authmodel.UserRoleAdmin)},
		Name:          &principalName,
		Username:      username,
		AuthulaUserID: authulaUserID,
	})
	if err != nil {
		return fmt.Errorf("repair app principal: %w", err)
	}
	if rowsAffected != 1 {
		return fmt.Errorf("repair app principal: immutable binding mismatch")
	}
	return nil
}

func validateAuthulaMarker(ctx context.Context, auth *authula.Auth, authulaUserID string) error {
	user, err := auth.CoreServices().UserService.GetByID(ctx, authulaUserID)
	if err != nil || user == nil || user.ID != authulaUserID ||
		!authsvc.IsMarkedE2EAuthulaMetadata(user.Metadata) {
		return fmt.Errorf("authula principal marker mismatch")
	}
	return nil
}

func authulaEmailAccount(
	ctx context.Context,
	auth *authula.Auth,
	authulaUserID string,
) (*authulamodels.Account, error) {
	account, err := auth.CoreServices().AccountService.GetByUserIDAndProvider(
		ctx,
		authulaUserID,
		authulamodels.AuthProviderEmail.String(),
	)
	if err != nil {
		return nil, fmt.Errorf("get authula email account: %w", err)
	}
	return account, nil
}

func createAuthulaEmailAccount(
	ctx context.Context,
	auth *authula.Auth,
	authulaUserID string,
	password []byte,
) error {
	user, err := auth.CoreServices().UserService.GetByID(ctx, authulaUserID)
	if err != nil || user == nil {
		return fmt.Errorf("get authula principal for password account")
	}
	hash, err := auth.CoreServices().PasswordService.Hash(string(password))
	if err != nil {
		return fmt.Errorf("hash authula password: %w", err)
	}
	if _, err = auth.CoreServices().AccountService.Create(
		ctx,
		authulaUserID,
		user.Email,
		authulamodels.AuthProviderEmail.String(),
		&hash,
	); err != nil {
		return fmt.Errorf("create authula email account: %w", err)
	}
	return nil
}

func enabledState(enabled bool) string {
	if enabled {
		return "enabled"
	}
	return "disabled"
}
