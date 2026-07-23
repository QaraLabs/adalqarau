package excel

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

const (
	spoolLockFile        = ".adalqarau-spool.lock"
	spoolReservationGlob = ".adalqarau-spool-reservation-*"
)

type SpoolBudgetConfig struct {
	Directory         string
	PerExportMaxBytes int64
	GlobalMaxBytes    int64
	MinFreeBytes      int64
	MaxConcurrent     int
}

type SpoolBudget struct {
	config    SpoolBudgetConfig
	freeBytes func(string) (int64, error)
}

type spoolReservation struct {
	file      *os.File
	path      string
	id        string
	directory string
}

type spoolSessionKey struct{}

type spoolSession struct {
	budget      *SpoolBudget
	reservation *spoolReservation
	writer      *quotaWriter
}

func NewSpoolBudget(config SpoolBudgetConfig) (*SpoolBudget, error) {
	if config.Directory == "" {
		return nil, errors.New("spool directory is required")
	}
	if config.PerExportMaxBytes <= 0 || config.GlobalMaxBytes <= 0 || config.MinFreeBytes < 0 || config.MaxConcurrent <= 0 {
		return nil, errors.New("spool quotas and concurrency must be positive")
	}
	if config.PerExportMaxBytes > config.GlobalMaxBytes {
		return nil, errors.New("per-export spool quota exceeds global quota")
	}
	if config.MinFreeBytes > math.MaxInt64-config.GlobalMaxBytes {
		return nil, errors.New("spool quota plus free-space reserve overflows byte accounting")
	}
	if err := os.MkdirAll(config.Directory, 0o750); err != nil {
		return nil, fmt.Errorf("create spool directory: %w", err)
	}
	return &SpoolBudget{config: config, freeBytes: filesystemFreeBytes}, nil
}

func (b *SpoolBudget) acquire(ctx context.Context) (*spoolReservation, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	lock, err := os.OpenFile(filepath.Join(b.config.Directory, spoolLockFile), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, fmt.Errorf("open spool admission lock: %w", err)
	}
	defer lock.Close()
	if err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		return nil, fmt.Errorf("lock spool admission: %w", err)
	}
	defer syscall.Flock(int(lock.Fd()), syscall.LOCK_UN) //nolint:errcheck

	reserved, concurrent, err := b.activeReservations()
	if err != nil {
		return nil, err
	}
	if concurrent >= b.config.MaxConcurrent {
		return nil, fmt.Errorf("spool concurrency budget exhausted: %d active exports", concurrent)
	}
	if reserved > b.config.GlobalMaxBytes-b.config.PerExportMaxBytes {
		return nil, fmt.Errorf("global spool byte quota exhausted: %d bytes reserved", reserved)
	}
	free, err := b.freeBytes(b.config.Directory)
	if err != nil {
		return nil, fmt.Errorf("check spool filesystem free space: %w", err)
	}
	required := b.config.MinFreeBytes + reserved + b.config.PerExportMaxBytes
	if free < required {
		return nil, fmt.Errorf("insufficient spool filesystem space: %d bytes free, %d required", free, required)
	}

	file, err := os.CreateTemp(b.config.Directory, spoolReservationGlob)
	if err != nil {
		return nil, fmt.Errorf("create spool reservation: %w", err)
	}
	reservation := &spoolReservation{
		file: file,
		path: file.Name(),
		id:   filepath.Base(file.Name()),
	}
	reservation.directory = filepath.Join(b.config.Directory, "adalqarau-export-"+reservation.id)
	cleanup := func() {
		_ = file.Close()
		_ = os.Remove(file.Name())
		_ = os.RemoveAll(reservation.directory)
	}
	if err = os.Mkdir(reservation.directory, 0o750); err != nil {
		cleanup()
		return nil, fmt.Errorf("create export spool workspace: %w", err)
	}
	if err = syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		cleanup()
		return nil, fmt.Errorf("lock spool reservation: %w", err)
	}
	if _, err = fmt.Fprintf(file, "%d\n", b.config.PerExportMaxBytes); err != nil {
		cleanup()
		return nil, fmt.Errorf("write spool reservation: %w", err)
	}
	return reservation, nil
}

func (b *SpoolBudget) activeReservations() (int64, int, error) {
	paths, err := filepath.Glob(filepath.Join(b.config.Directory, spoolReservationGlob))
	if err != nil {
		return 0, 0, fmt.Errorf("list spool reservations: %w", err)
	}
	var total int64
	active := 0
	for _, reservationPath := range paths {
		file, openErr := os.OpenFile(reservationPath, os.O_RDWR, 0o600)
		if errors.Is(openErr, os.ErrNotExist) {
			continue
		}
		if openErr != nil {
			return 0, 0, fmt.Errorf("open spool reservation: %w", openErr)
		}
		lockErr := syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if lockErr == nil {
			_ = syscall.Flock(int(file.Fd()), syscall.LOCK_UN)
			_ = file.Close()
			reservationID := filepath.Base(reservationPath)
			staleWorkspaces := []string{
				filepath.Join(b.config.Directory, "adalqarau-export-"+reservationID),
			}
			legacySpools, globErr := filepath.Glob(filepath.Join(
				b.config.Directory,
				"adalqarau-all-indicators-"+reservationID+"-*",
			))
			if globErr != nil {
				return 0, 0, fmt.Errorf("list stale source spool files: %w", globErr)
			}
			staleWorkspaces = append(staleWorkspaces, legacySpools...)
			for _, staleWorkspace := range staleWorkspaces {
				if removeErr := os.RemoveAll(staleWorkspace); removeErr != nil && !errors.Is(removeErr, os.ErrNotExist) {
					return 0, 0, fmt.Errorf("remove stale export spool files: %w", removeErr)
				}
			}
			_ = os.Remove(reservationPath)
			continue
		}
		if !errors.Is(lockErr, syscall.EWOULDBLOCK) && !errors.Is(lockErr, syscall.EAGAIN) {
			_ = file.Close()
			return 0, 0, fmt.Errorf("inspect spool reservation lock: %w", lockErr)
		}
		data, readErr := io.ReadAll(file)
		_ = file.Close()
		if readErr != nil {
			return 0, 0, fmt.Errorf("read spool reservation: %w", readErr)
		}
		amount, parseErr := strconv.ParseInt(strings.TrimSpace(string(data)), 10, 64)
		if parseErr != nil || amount <= 0 {
			return 0, 0, fmt.Errorf("invalid active spool reservation %q", reservationPath)
		}
		if total > b.config.GlobalMaxBytes-amount {
			return 0, 0, errors.New("active spool reservations overflow global quota")
		}
		total += amount
		active++
	}
	return total, active, nil
}

func (r *spoolReservation) release() error {
	if r == nil || r.file == nil {
		return nil
	}
	return errors.Join(
		syscall.Flock(int(r.file.Fd()), syscall.LOCK_UN),
		r.file.Close(),
		os.RemoveAll(r.directory),
		os.Remove(r.path),
	)
}

func (b *SpoolBudget) Begin(ctx context.Context) (context.Context, func() error, error) {
	if session, ok := ctx.Value(spoolSessionKey{}).(*spoolSession); ok && session != nil {
		return ctx, func() error { return nil }, nil
	}
	reservation, err := b.acquire(ctx)
	if err != nil {
		return nil, nil, err
	}
	session := &spoolSession{
		budget:      b,
		reservation: reservation,
		writer: &quotaWriter{
			remaining: b.config.PerExportMaxBytes,
		},
	}
	return context.WithValue(ctx, spoolSessionKey{}, session), reservation.release, nil
}

func spoolSessionFromContext(ctx context.Context) (*spoolSession, bool) {
	session, ok := ctx.Value(spoolSessionKey{}).(*spoolSession)
	return session, ok && session != nil
}

func filesystemFreeBytes(directory string) (int64, error) {
	var stat syscall.Statfs_t
	if err := syscall.Statfs(directory, &stat); err != nil {
		return 0, err
	}
	if stat.Bavail > uint64(^uint64(0)>>1)/uint64(stat.Bsize) {
		return int64(^uint64(0) >> 1), nil
	}
	return int64(stat.Bavail) * int64(stat.Bsize), nil
}

type quotaWriter struct {
	writer    io.Writer
	remaining int64
}

func (w *quotaWriter) Write(data []byte) (int, error) {
	if int64(len(data)) > w.remaining {
		if w.remaining <= 0 {
			return 0, errors.New("per-export spool byte quota exceeded")
		}
		n, err := w.writer.Write(data[:w.remaining])
		w.remaining -= int64(n)
		if err != nil {
			return n, err
		}
		return n, errors.New("per-export spool byte quota exceeded")
	}
	n, err := w.writer.Write(data)
	w.remaining -= int64(n)
	return n, err
}
