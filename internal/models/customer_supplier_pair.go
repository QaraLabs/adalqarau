package models

type CustomerSupplierPairSortCriteria int

const (
	CustomerSupplierPairCount CustomerSupplierPairSortCriteria = iota
	CustomerSupplierSupplierPercentage
	CustomerSupplierCustomerPercentage
)

func (c CustomerSupplierPairSortCriteria) String() string {
	return [...]string{
		"count",
		"supplier_percentage",
		"customer_percentage",
	}[c]
}

type CustomerSupplierPair struct {
	ID                 int64   `json:"id" db:"id"`
	CustomerBIN        string  `json:"customer_bin" db:"customer_bin"`
	SupplierBIN        string  `json:"supplier_bin" db:"supplier_bin"`
	Count              int     `json:"count" db:"count"`
	IsDeleted          bool    `json:"is_deleted" db:"is_deleted"`
	CustomerPercentage float64 `json:"customer_percentage" db:"customer_percentage"`
	SupplierPercentage float64 `json:"supplier_percentage" db:"supplier_percentage"`
}

type ContractsCustomerSupplierRaw struct {
	Contract []struct {
		ContractID        int64  `json:"id"`
		CustomerBIN       string `json:"customerBin"`
		SupplierBIN       string `json:"supplierBiin"`
		CrDate            string `json:"crdate"`
		LastUpdateDate    string `json:"lastUpdateDate"`
		FinYear           int    `json:"finYear"`
		RefContractTypeId int    `json:"refContractTypeId"`
		RootID            int64  `json:"rootId"`
	} `json:"Contract"`
}
