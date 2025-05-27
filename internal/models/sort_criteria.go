package models

import pb_shared "github.com/DACA-Project/daca-api/internal/pb/shared"

type SortCriteria struct {
	SortField string
	SortOrder pb_shared.SortOrder
	Indicator pb_shared.SortIndicator
}
