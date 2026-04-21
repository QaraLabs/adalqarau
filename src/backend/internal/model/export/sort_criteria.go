package export

import (
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	"github.com/pkg/errors"
)

type SortCriteria struct {
	SortField string                 `json:"sortField"`
	SortOrder pbshared.SortOrder     `json:"sortOrder"`
	Indicator pbshared.SortIndicator `json:"indicator"`
}

func (sc *SortCriteria) FromProto(criteria []*pbshared.SortCriteria) ([]SortCriteria, error) {
	var extractedCriteria []SortCriteria

	for _, crit := range criteria {
		indicator := crit.GetIndicator()
		sortField := crit.GetSortField()

		if sortField == "" {
			return nil, errors.New("sort field cannot be empty")
		}

		extractedCriteria = append(extractedCriteria, SortCriteria{
			SortField: sortField,
			SortOrder: crit.GetSortOrder(),
			Indicator: indicator,
		})
	}

	return extractedCriteria, nil
}
