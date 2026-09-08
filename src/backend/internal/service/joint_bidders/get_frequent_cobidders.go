package jointbidders

import (
	"context"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/cache"
)

func (s *Service) GetFrequentCobidders(ctx context.Context, filter export.GetIndicatorFilter) ([]analysis.FrequentCobidder, int, error) {
	const op = "joint_bidders.Service.GetFrequentCobidders"
	// Older persisted rows have no month and decode as the valid unknown-date
	// bucket (0). Do not reuse them for month-scoped contract evidence.
	cacheKey := cache.GenerateKey("joint_bidders:get:v2", filter)
	var cached struct {
		Cobidders []analysis.FrequentCobidder
		Count     int
	}
	if found, _ := s.cache.Get(ctx, cacheKey, &cached); found {
		return cached.Cobidders, cached.Count, nil
	}
	cobidders, total, err := s.repository.List(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}
	cobidders, err = s.enrichCobidders(ctx, cobidders)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}
	_ = s.cache.Set(ctx, cacheKey, struct {
		Cobidders []analysis.FrequentCobidder
		Count     int
	}{cobidders, int(total)})
	return cobidders, int(total), nil
}

func (s *Service) ListExportBatch(ctx context.Context, filter export.GetIndicatorFilter, afterID int64, limit int32) ([]analysis.FrequentCobidder, error) {
	return s.repository.ListExportBatch(ctx, filter, afterID, limit)
}

func (s *Service) GetAvailableYears(ctx context.Context) ([]int32, error) {
	return s.repository.GetAvailableYears(ctx)
}

func (s *Service) GetLastUpdatedAt(ctx context.Context) (*time.Time, error) {
	return s.repository.GetLastUpdatedAt(ctx)
}

func (s *Service) enrichCobidders(
	ctx context.Context,
	cobidders []analysis.FrequentCobidder,
) ([]analysis.FrequentCobidder, error) {
	if len(cobidders) == 0 || s.companyRepo == nil {
		return cobidders, nil
	}

	bins := make(map[string]struct{})
	for _, c := range cobidders {
		if c.ParticipantBIN1 != "" {
			bins[c.ParticipantBIN1] = struct{}{}
		}
		if c.ParticipantBIN2 != "" {
			bins[c.ParticipantBIN2] = struct{}{}
		}
		if c.ParticipantBIN3 != nil && *c.ParticipantBIN3 != "" {
			bins[*c.ParticipantBIN3] = struct{}{}
		}
		if c.ParticipantBIN4 != nil && *c.ParticipantBIN4 != "" {
			bins[*c.ParticipantBIN4] = struct{}{}
		}
	}

	binList := make([]string, 0, len(bins))
	for bin := range bins {
		binList = append(binList, bin)
	}

	if len(binList) == 0 {
		return cobidders, nil
	}

	companies, err := s.companyRepo.GetCompaniesByBINs(ctx, binList)
	if err != nil {
		return nil, err
	}

	for i := range cobidders {
		if comp, exists := companies[cobidders[i].ParticipantBIN1]; exists {
			cobidders[i].Participant1 = *comp
		} else {
			cobidders[i].Participant1 = company.Company{BIN: cobidders[i].ParticipantBIN1}
		}
		if comp, exists := companies[cobidders[i].ParticipantBIN2]; exists {
			cobidders[i].Participant2 = *comp
		} else {
			cobidders[i].Participant2 = company.Company{BIN: cobidders[i].ParticipantBIN2}
		}
		if cobidders[i].ParticipantBIN3 != nil && *cobidders[i].ParticipantBIN3 != "" {
			if comp, exists := companies[*cobidders[i].ParticipantBIN3]; exists {
				cobidders[i].Participant3 = comp
			} else {
				cobidders[i].Participant3 = &company.Company{BIN: *cobidders[i].ParticipantBIN3}
			}
		}
		if cobidders[i].ParticipantBIN4 != nil && *cobidders[i].ParticipantBIN4 != "" {
			if comp, exists := companies[*cobidders[i].ParticipantBIN4]; exists {
				cobidders[i].Participant4 = comp
			} else {
				cobidders[i].Participant4 = &company.Company{BIN: *cobidders[i].ParticipantBIN4}
			}
		}
	}

	return cobidders, nil
}
