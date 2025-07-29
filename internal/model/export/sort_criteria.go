package export

import (
	pb_shared "github.com/DACA-Project/daca-api/internal/pb/shared/v1"
	"github.com/pkg/errors"
)

type SortCriteria struct {
	SortField string                  `json:"sortField"`
	SortOrder pb_shared.SortOrder     `json:"sortOrder"`
	Indicator pb_shared.SortIndicator `json:"indicator"`
}

func (sc *SortCriteria) FromProto(criteria []*pb_shared.SortCriteria) ([]SortCriteria, error) {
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
