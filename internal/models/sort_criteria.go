package models

import pb_shared "github.com/DACA-Project/daca-api/internal/pb/shared/v1"

type SortCriteria struct {
	SortField string
	SortOrder pb_shared.SortOrder
	Indicator pb_shared.SortIndicator
}
