package frequent_cobidders

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/model/analysis"
	"github.com/DACA-Project/daca-api/internal/model/company"
	"github.com/DACA-Project/daca-api/internal/model/export"
)

// GetFrequentCobidders retrieves a paginated list of frequent co-bidder pairs.
func (s *Service) GetFrequentCobidders(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]analysis.FrequentCobidder, int, error) {
	// Handle 3-4 BINs separately - query tender_participants directly
	if len(filter.FilterBINs) >= 3 && len(filter.FilterBINs) <= 4 {
		cobidders, err := s.repo.GetMultiBINJointParticipation(ctx, filter.FilterBINs, filter)
		if err != nil {
			return nil, 0, err
		}

		cobidders, err = s.enrichCobidders(ctx, cobidders)
		if err != nil {
			return nil, 0, err
		}

		totalCount, err := s.repo.GetMultiBINTotalCount(ctx, filter.FilterBINs, filter)
		if err != nil {
			return nil, 0, err
		}

		return cobidders, int(totalCount), nil
	}

	// Standard 0-2 BINs filter - use frequent_cobidders table
	cobidders, err := s.repo.GetFrequentCobidders(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	cobidders, err = s.enrichCobidders(ctx, cobidders)
	if err != nil {
		return nil, 0, err
	}

	totalCount, err := s.repo.GetTotalCount(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	return cobidders, int(totalCount), nil
}

// GetAvailableYears returns the list of years with available data.
func (s *Service) GetAvailableYears(ctx context.Context) ([]int32, error) {
	return s.repo.GetAvailableYears(ctx)
}

//nolint:gocognit // Multiple nil checks for optional participants increase complexity but logic is straightforward
func (s *Service) enrichCobidders(
	ctx context.Context,
	cobidders []analysis.FrequentCobidder,
) ([]analysis.FrequentCobidder, error) {
	if len(cobidders) == 0 {
		return cobidders, nil
	}

	// Collect unique BINs from all participants (1-4).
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

	// Enrich cobidders with company data.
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
		// Enrich participant 3 if present
		if cobidders[i].ParticipantBIN3 != nil && *cobidders[i].ParticipantBIN3 != "" {
			if comp, exists := companies[*cobidders[i].ParticipantBIN3]; exists {
				cobidders[i].Participant3 = comp
			} else {
				cobidders[i].Participant3 = &company.Company{BIN: *cobidders[i].ParticipantBIN3}
			}
		}
		// Enrich participant 4 if present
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
