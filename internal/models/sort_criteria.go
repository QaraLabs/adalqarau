package models

import pb_shared "github.com/DACA-Project/daca-api/internal/pb/shared/v1"

type SortCriteria struct {
	SortField string                  `json:"sortField"`
	SortOrder pb_shared.SortOrder     `json:"sortOrder"`
	Indicator pb_shared.SortIndicator `json:"indicator"`
}
