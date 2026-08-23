package export

import (
	"fmt"

	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
)

type SortCriteria struct {
	SortField string                 `json:"sortField"`
	SortOrder pbshared.SortOrder     `json:"sortOrder"`
	Indicator pbshared.SortIndicator `json:"indicator"`
}

func (sc *SortCriteria) FromProto(criteria []*pbshared.SortCriteria) ([]SortCriteria, error) {
	const op = "export.SortCriteria.FromProto"

	if len(criteria) == 0 {
		return nil, nil
	}

	extractedCriteria := make([]SortCriteria, 0, len(criteria))

	for _, crit := range criteria {
		indicator := crit.GetIndicator()
		sortField := crit.GetSortField()

		if sortField == "" {
			return nil, fmt.Errorf("%s: sort field cannot be empty", op)
		}

		extractedCriteria = append(extractedCriteria, SortCriteria{
			SortField: sortField,
			SortOrder: crit.GetSortOrder(),
			Indicator: indicator,
		})
	}

	return extractedCriteria, nil
}
