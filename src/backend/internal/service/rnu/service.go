package rnu

import (
	"context"
	"errors"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/rnu"
)

const (
	rnuPageSize = 200
	rnuMaxPages = 500
)

type Source interface {
	FetchRNUPage(context.Context, int64, int) ([]rnu.Entry, int64, bool, error)
}

type Repository interface {
	ReplaceAll(context.Context, []rnu.Entry) error
	Count(context.Context) (int64, error)
	ListCompany(context.Context, string, []int32, bool) ([]rnu.Entry, error)
}

// IngestionMarker records that facts are changing, so the nightly build runs.
type IngestionMarker interface {
	BumpIngestionGeneration(context.Context) error
}

type Service struct {
	repository Repository
	marker     IngestionMarker
}

func NewService(repository Repository, marker IngestionMarker) *Service {
	return &Service{repository: repository, marker: marker}
}

// Sync replaces the register with what the source returns now and reports how
// many entries it holds. The size guard compares with the published register.
func (s *Service) Sync(ctx context.Context, source Source) (int, error) {
	entries := make([]rnu.Entry, 0, rnuPageSize)
	var after int64
	seen := map[int64]struct{}{0: {}}
	for page := range rnuMaxPages {
		batch, next, more, fetchErr := source.FetchRNUPage(ctx, after, rnuPageSize)
		if fetchErr != nil {
			return 0, fetchErr
		}
		entries = append(entries, batch...)
		if !more {
			if len(entries) == 0 {
				return 0, fmt.Errorf("RNU snapshot contained no public legal-entity entries; refusing reconciliation")
			}
			// Before the first build there is no published register to shrink
			// from, and refusing here would leave that build without one.
			previous, countErr := s.repository.Count(ctx)
			if countErr != nil && !errors.Is(countErr, apperror.ErrAnalyticsNotBuilt) {
				return 0, fmt.Errorf("count existing RNU snapshot: %w", countErr)
			}
			if previous > 0 && int64(len(entries))*2 < previous {
				return 0, fmt.Errorf(
					"RNU snapshot shrank from %d to %d entries; refusing destructive reconciliation",
					previous, len(entries),
				)
			}
			if replaceErr := s.replace(ctx, entries); replaceErr != nil {
				return 0, replaceErr
			}
			return len(entries), nil
		}
		// OWS cursors follow source order, which may be descending by ID.
		if _, repeated := seen[next]; next <= 0 || repeated {
			return 0, fmt.Errorf("RNU cursor did not advance on page %d", page+1)
		}
		after = next
		seen[after] = struct{}{}
	}
	return 0, fmt.Errorf("RNU synchronization reached the %d-page safety limit", rnuMaxPages)
}

func (s *Service) replace(ctx context.Context, entries []rnu.Entry) error {
	if err := s.marker.BumpIngestionGeneration(ctx); err != nil {
		return fmt.Errorf("mark ingestion: %w", err)
	}
	if err := s.repository.ReplaceAll(ctx, entries); err != nil {
		return err
	}
	if err := s.marker.BumpIngestionGeneration(ctx); err != nil {
		return fmt.Errorf("mark ingestion: %w", err)
	}
	return nil
}

func (s *Service) ListCompany(
	ctx context.Context,
	bin string,
	regionIDs []int32,
	hasAllRegions bool,
) ([]rnu.Entry, error) {
	if bin == "" {
		return nil, fmt.Errorf("company BIN is required")
	}
	return s.repository.ListCompany(ctx, bin, regionIDs, hasAllRegions)
}
