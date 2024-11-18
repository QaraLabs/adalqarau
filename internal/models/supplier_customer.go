package models

type SupplierSummary struct {
	SupplierBIN          string               `json:"supplier_bin"`
	ContractDiff         ContractDiff         `json:"contract_diff"`
	CustomerSupplierPair CustomerSupplierPair `json:"customer_supplier_pair"`
	ProblematicContract  ProblematicContract  `json:"problematic_contract"`
}

type CustomerSummary struct {
	CustomerBIN          string               `json:"customer_bin"`
	ContractDiff         ContractDiff         `json:"contract_diff"`
	CustomerSupplierPair CustomerSupplierPair `json:"customer_supplier_pair"`
	ProblematicContract  ProblematicContract  `json:"problematic_contract"`
}

type CustomerSupplier struct {
	CustomerBIN          string               `json:"customer_bin"`
	SupplierBIN          string               `json:"supplier_bin"`
	ContractDiff         ContractDiff         `json:"contract_diff"`
	CustomerSupplierPair CustomerSupplierPair `json:"customer_supplier_pair"`
	ProblematicContract  ProblematicContract  `json:"problematic_contract"`
}
