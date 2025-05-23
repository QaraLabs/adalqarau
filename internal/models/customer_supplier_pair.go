package models

type CustomerSupplierPair struct {
	ID                 int64           `json:"id"                  db:"id"`
	CustomerBIN        string          `json:"customer_bin"        db:"customer_bin"`
	SupplierBIN        string          `json:"supplier_bin"        db:"supplier_bin"`
	Count              int             `json:"count"               db:"count"`
	CustomerPercentage float64         `json:"customer_percentage" db:"customer_percentage"`
	SupplierPercentage float64         `json:"supplier_percentage" db:"supplier_percentage"`
	Customer           Company         `json:"customer"`
	Supplier           Company         `json:"supplier"`
	Status             IndicatorStatus `json:"status"`
	Reason             *string         `json:"reason,omitempty"`
	Hidden             bool            `json:"hidden"              db:"hidden"`
}
