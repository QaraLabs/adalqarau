package migrations

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"
	"github.com/riverqueue/river/riverdriver/riverdatabasesql"
	"github.com/riverqueue/river/rivermigrate"
)

const (
	DefaultPath             = "./migrations"
	DefaultOverallTimeout   = 10 * time.Minute
	DefaultConnectTimeout   = 10 * time.Second
	DefaultLockTimeout      = 30 * time.Second
	DefaultStatementTimeout = 5 * time.Minute
	DefaultUnlockTimeout    = 10 * time.Second
	migrationLockTimeoutKey = "lock_timeout"
	migrationStatementKey   = "statement_timeout"
	migrationConnectTimeout = "connect_timeout"
	migrationSessionOptions = "options"

	// RiverSchema holds the job engine's own tables. A Goose migration creates
	// the schema; River's migrator owns everything inside it.
	RiverSchema = "river"
)

var ErrInvalidConfig = errors.New("invalid migration configuration")

type Config struct {
	DSN              string
	Path             string
	OverallTimeout   time.Duration
	ConnectTimeout   time.Duration
	LockTimeout      time.Duration
	StatementTimeout time.Duration
	UnlockTimeout    time.Duration
}

func ConfigFromEnv(dsn string) (Config, error) {
	cfg := Config{
		DSN:              dsn,
		Path:             envOrDefault("MIGRATION_PATH", DefaultPath),
		OverallTimeout:   DefaultOverallTimeout,
		ConnectTimeout:   DefaultConnectTimeout,
		LockTimeout:      DefaultLockTimeout,
		StatementTimeout: DefaultStatementTimeout,
		UnlockTimeout:    DefaultUnlockTimeout,
	}

	for _, item := range []struct {
		name   string
		target *time.Duration
	}{
		{name: "MIGRATION_OVERALL_TIMEOUT", target: &cfg.OverallTimeout},
		{name: "MIGRATION_CONNECT_TIMEOUT", target: &cfg.ConnectTimeout},
		{name: "MIGRATION_DDL_LOCK_TIMEOUT", target: &cfg.LockTimeout},
		{name: "MIGRATION_STATEMENT_TIMEOUT", target: &cfg.StatementTimeout},
		{name: "MIGRATION_UNLOCK_TIMEOUT", target: &cfg.UnlockTimeout},
	} {
		value := strings.TrimSpace(os.Getenv(item.name))
		if value == "" {
			continue
		}
		parsed, err := time.ParseDuration(value)
		if err != nil || parsed <= 0 {
			return Config{}, fmt.Errorf("%w: %s=%q must be a positive duration", ErrInvalidConfig, item.name, value)
		}
		*item.target = parsed
	}
	if value := strings.TrimSpace(os.Getenv("MIGRATION_LOCK_TIMEOUT")); value != "" && strings.TrimSpace(os.Getenv("MIGRATION_DDL_LOCK_TIMEOUT")) == "" {
		parsed, err := time.ParseDuration(value)
		if err != nil || parsed <= 0 {
			return Config{}, fmt.Errorf("%w: MIGRATION_LOCK_TIMEOUT=%q must be a positive duration", ErrInvalidConfig, value)
		}
		cfg.LockTimeout = parsed
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c Config) Validate() error {
	if strings.TrimSpace(c.DSN) == "" {
		return fmt.Errorf("%w: DSN is required", ErrInvalidConfig)
	}
	if strings.TrimSpace(c.Path) == "" {
		return fmt.Errorf("%w: migration path is required", ErrInvalidConfig)
	}
	for name, value := range map[string]time.Duration{
		"overall timeout":   c.OverallTimeout,
		"connect timeout":   c.ConnectTimeout,
		"DDL lock timeout":  c.LockTimeout,
		"statement timeout": c.StatementTimeout,
	} {
		if value <= 0 {
			return fmt.Errorf("%w: %s must be positive", ErrInvalidConfig, name)
		}
	}
	if c.UnlockTimeout < 0 {
		return fmt.Errorf("%w: unlock timeout must not be negative", ErrInvalidConfig)
	}
	return nil
}

func (c Config) unlockTimeout() time.Duration {
	if c.UnlockTimeout > 0 {
		return c.UnlockTimeout
	}
	return DefaultUnlockTimeout
}

func Run(ctx context.Context, cfg Config) error {
	if err := cfg.Validate(); err != nil {
		return err
	}

	runCtx, cancel := context.WithTimeout(ctx, cfg.OverallTimeout)
	defer cancel()

	dsn, err := dsnWithTimeouts(cfg)
	if err != nil {
		return fmt.Errorf("build migration DSN: %w", err)
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return fmt.Errorf("open migration database: %w", err)
	}
	defer db.Close()

	connectCtx, connectCancel := context.WithTimeout(runCtx, cfg.ConnectTimeout)
	err = db.PingContext(connectCtx)
	connectCancel()
	if err != nil {
		return fmt.Errorf("ping migration database: %w", err)
	}

	sessionLocker, err := lock.NewPostgresSessionLocker(
		lock.WithLockTimeout(retryPeriodSeconds(cfg.LockTimeout), retryThreshold(cfg.LockTimeout)),
		lock.WithUnlockTimeout(retryPeriodSeconds(cfg.unlockTimeout()), retryThreshold(cfg.unlockTimeout())),
	)
	if err != nil {
		return fmt.Errorf("configure migration lock: %w", err)
	}
	provider, err := goose.NewProvider(
		goose.DialectPostgres,
		db,
		os.DirFS(cfg.Path),
		goose.WithSessionLocker(sessionLocker),
	)
	if err != nil {
		return fmt.Errorf("create migration provider: %w", err)
	}
	if _, err = provider.Up(runCtx); err != nil {
		if runCtx.Err() != nil {
			return fmt.Errorf("migration timeout: %w", runCtx.Err())
		}
		return fmt.Errorf("apply migrations: %w", err)
	}
	if err = migrateRiver(runCtx, db, sessionLocker, cfg.unlockTimeout()); err != nil {
		if runCtx.Err() != nil {
			return fmt.Errorf("migration timeout: %w", runCtx.Err())
		}
		return err
	}
	return nil
}

// migrateRiver brings River's tables to the version of the linked library.
// It runs after Goose so the schema exists, and is a no-op once current.
//
// River's migrator takes no lock of its own, so it runs under the session lock
// Goose uses. The deploy-time migrator and the runtime's start-up gate then
// cannot create River's tables at the same time.
func migrateRiver(
	ctx context.Context,
	db *sql.DB,
	locker lock.SessionLocker,
	unlockTimeout time.Duration,
) (err error) {
	conn, err := db.Conn(ctx)
	if err != nil {
		return fmt.Errorf("acquire River migration lock connection: %w", err)
	}
	defer func() { _ = conn.Close() }()
	if err = locker.SessionLock(ctx, conn); err != nil {
		return fmt.Errorf("acquire River migration lock: %w", err)
	}
	defer func() {
		// Unlock even when the migration context is already done.
		unlockCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), unlockTimeout)
		defer cancel()
		if unlockErr := locker.SessionUnlock(unlockCtx, conn); unlockErr != nil && err == nil {
			err = fmt.Errorf("release River migration lock: %w", unlockErr)
		}
	}()

	migrator, err := rivermigrate.New(riverdatabasesql.New(db), &rivermigrate.Config{Schema: RiverSchema})
	if err != nil {
		return fmt.Errorf("create River migrator: %w", err)
	}
	if _, err = migrator.Migrate(ctx, rivermigrate.DirectionUp, nil); err != nil {
		return fmt.Errorf("apply River migrations: %w", err)
	}
	return nil
}

func dsnWithTimeouts(cfg Config) (string, error) {
	parsed, err := url.Parse(cfg.DSN)
	if err != nil {
		return "", err
	}
	values := parsed.Query()
	values.Set(migrationConnectTimeout, strconv.FormatInt(maxSeconds(cfg.ConnectTimeout), 10))
	values.Set(migrationSessionOptions, fmt.Sprintf(
		"-c %s=%s -c %s=%s",
		migrationLockTimeoutKey,
		postgresDuration(cfg.LockTimeout),
		migrationStatementKey,
		postgresDuration(cfg.StatementTimeout),
	))
	// pgx reads the query literally, so a space must be %20: the "+" that
	// url.Values emits would become part of the option name.
	parsed.RawQuery = strings.ReplaceAll(values.Encode(), "+", "%20")
	return parsed.String(), nil
}

func postgresDuration(value time.Duration) string {
	milliseconds := max(value.Milliseconds(), 1)
	return strconv.FormatInt(milliseconds, 10) + "ms"
}

func maxSeconds(value time.Duration) int64 {
	seconds := int64(value / time.Second)
	if value%time.Second != 0 {
		seconds++
	}
	if seconds < 1 {
		return 1
	}
	return seconds
}

func retryPeriodSeconds(time.Duration) uint64 {
	return 1
}

func retryThreshold(value time.Duration) uint64 {
	seconds := maxSeconds(value)
	if seconds < 1 {
		return 1
	}
	return uint64(seconds)
}

func envOrDefault(name, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(name)); value != "" {
		return value
	}
	return fallback
}
