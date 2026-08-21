package analysis

import "github.com/QaraLabs/adalqarau/src/backend/internal/model/company"

type CustomerSupplierPair struct {
	ID                 int64           `json:"id"                         db:"id"`
	CustomerBIN        string          `json:"customer_bin"               db:"customer_bin"`
	SupplierBIN        string          `json:"supplier_bin"               db:"supplier_bin"`
	Count              int             `json:"count"                      db:"count"`
	CustomerPercentage float64         `json:"customer_percentage"        db:"customer_percentage"`
	SupplierPercentage float64         `json:"supplier_percentage"        db:"supplier_percentage"`
	Customer           company.Company `json:"customer"`
	Supplier           company.Company `json:"supplier"`
	Year               int32           `json:"year"                       db:"year"`
	RegionID           int32           `json:"region_id"                  db:"region_id"`
}
