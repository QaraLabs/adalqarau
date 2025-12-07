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

// enrichCobidders adds company information to the co-bidder pairs.
func (s *Service) enrichCobidders(
	ctx context.Context,
	cobidders []analysis.FrequentCobidder,
) ([]analysis.FrequentCobidder, error) {
	if len(cobidders) == 0 {
		return cobidders, nil
	}

	// Collect unique BINs from both participants.
	bins := make(map[string]struct{})
	for _, c := range cobidders {
		if c.ParticipantBIN1 != "" {
			bins[c.ParticipantBIN1] = struct{}{}
		}
		if c.ParticipantBIN2 != "" {
			bins[c.ParticipantBIN2] = struct{}{}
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
	}

	return cobidders, nil
}
