package rnu

import (
	"context"
	"fmt"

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
	ReplaceAll(context.Context, []rnu.Entry) (int64, error)
	Count(context.Context) (int64, error)
	ListCompany(context.Context, string, []int32, bool) ([]rnu.Entry, error)
}

type Service struct {
	repository Repository
}

func NewService(repository Repository) *Service { return &Service{repository: repository} }

func (s *Service) Sync(ctx context.Context, source Source) (int, int64, error) {
	entries := make([]rnu.Entry, 0, rnuPageSize)
	var after int64
	seen := map[int64]struct{}{0: {}}
	for page := range rnuMaxPages {
		batch, next, more, fetchErr := source.FetchRNUPage(ctx, after, rnuPageSize)
		if fetchErr != nil {
			return 0, 0, fetchErr
		}
		entries = append(entries, batch...)
		if !more {
			if len(entries) == 0 {
				return 0, 0, fmt.Errorf("RNU snapshot contained no public legal-entity entries; refusing reconciliation")
			}
			previous, countErr := s.repository.Count(ctx)
			if countErr != nil {
				return 0, 0, fmt.Errorf("count existing RNU snapshot: %w", countErr)
			}
			if previous > 0 && int64(len(entries))*2 < previous {
				return 0, 0, fmt.Errorf(
					"RNU snapshot shrank from %d to %d entries; refusing destructive reconciliation",
					previous, len(entries),
				)
			}
			deleted, replaceErr := s.repository.ReplaceAll(ctx, entries)
			if replaceErr != nil {
				return 0, 0, replaceErr
			}
			return len(entries), deleted, nil
		}
		// OWS cursors follow source order, which may be descending by ID.
		if _, repeated := seen[next]; next <= 0 || repeated {
			return 0, 0, fmt.Errorf("RNU cursor did not advance on page %d", page+1)
		}
		after = next
		seen[after] = struct{}{}
	}
	return 0, 0, fmt.Errorf("RNU synchronization reached the %d-page safety limit", rnuMaxPages)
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
