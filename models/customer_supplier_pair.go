package models

type CustomerSupplierPair struct {
	CustomerBIN string `json:"customer_bin" db:"customer_bin"`
	SupplierBIN string `json:"supplier_bin" db:"supplier_bin"`
	Count       int    `json:"count" db:"count"`
}
