package models

type Region struct {
	RegionID int32    `json:"regionId" db:"region_id"`
	Values   []string `json:"values"   db:"values"`
}
