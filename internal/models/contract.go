package models

import (
	"encoding/json"
	"fmt"
	"strconv"
)

type Contract struct {
	ID                    int64             `json:"id" db:"id"`
	ContractSum           float64           `json:"contractSum" db:"contract_sum"`
	ContractSumWnds       float64           `json:"contractSumWnds" db:"contract_sum_wnds"`
	FaktSum               float64           `json:"faktSum" db:"fakt_sum"`
	FaktSumWnds           float64           `json:"faktSumWnds" db:"fakt_sum_wnds"`
	RootID                int64             `json:"rootId" db:"root_id"`
	ParentID              int64             `json:"parentId" db:"parent_id"`
	RefContractYearTypeID int64             `json:"refContractYearTypeId" db:"ref_contract_year_type_id"`
	CustomerBIN           string            `json:"customerBin" db:"customer_bin"`
	SupplierBIN           string            `json:"supplierBiin" db:"supplier_bin"`
	CrDate                string            `json:"crdate" db:"crdate"`
	LastUpdateDate        string            `json:"lastUpdateDate" db:"last_update_date"`
	FinYear               int               `json:"finYear" db:"fin_year"`
	RefContractStatusID   int64             `json:"refContractStatusId" db:"ref_contract_status_id"`
	RefSubjectTypeID      int64             `json:"refSubjectTypeId" db:"ref_subject_type_id"`
	RefContractTypeID     int64             `json:"ref_contract_type_id"`
	Supplier              Supplier          `json:"Supplier" db:"-"`
	Customer              Customer          `json:"Customer" db:"-"`
	Acts                  []Act             `json:"Acts" db:"-"`
	ContractNumberSys     string            `json:"contractNumberSys" db:"contract_number_sys"`
	ContractPayments      []ContractPayment `json:"ContractPayment" db:"-"`
}

type Supplier struct {
	PID                 int64  `json:"pid" db:"pid"`
	BIN                 string `json:"bin" db:"bin"`
	IIN                 string `json:"iin" db:"iin"`
	INN                 string `json:"inn" db:"inn"`
	UNP                 string `json:"unp" db:"unp"`
	NameRu              string `json:"nameRu" db:"name_ru"`
	FullNameRu          string `json:"fullNameRu" db:"full_name_ru"`
	Email               string `json:"email" db:"email"`
	Phone               string `json:"phone" db:"phone"`
	Website             string `json:"website" db:"website"`
	CountryCode         string `json:"countryCode" db:"country_code"`
	Qvazi               int    `json:"qvazi" db:"qvazi"`
	Customer            int    `json:"customer" db:"customer"`
	Organizer           int    `json:"organizer" db:"organizer"`
	MarkNationalCompany int    `json:"markNationalCompany" db:"mark_national_company"`
	Year                int    `json:"year" db:"year"`
	Supplier            int    `json:"supplier" db:"supplier"`
	TypeSupplier        int    `json:"typeSupplier" db:"type_supplier"`
}

type Customer struct {
	PID                 int64  `json:"pid" db:"pid"`
	BIN                 string `json:"bin" db:"bin"`
	IIN                 string `json:"iin" db:"iin"`
	INN                 string `json:"inn" db:"inn"`
	UNP                 string `json:"unp" db:"unp"`
	NameRu              string `json:"nameRu" db:"name_ru"`
	FullNameRu          string `json:"fullNameRu" db:"full_name_ru"`
	Email               string `json:"email" db:"email"`
	Phone               string `json:"phone" db:"phone"`
	Website             string `json:"website" db:"website"`
	CountryCode         string `json:"countryCode" db:"country_code"`
	Qvazi               int    `json:"qvazi" db:"qvazi"`
	Customer            int    `json:"customer" db:"customer"`
	Organizer           int    `json:"organizer" db:"organizer"`
	MarkNationalCompany int    `json:"markNationalCompany" db:"mark_national_company"`
	Year                int    `json:"year" db:"year"`
	Supplier            int    `json:"supplier" db:"supplier"`
	TypeSupplier        int    `json:"typeSupplier" db:"type_supplier"`
}

type Act struct {
	TypeAct int64 `json:"typeAct" db:"type_act"`
}

type ContractPayment struct {
	PayDate string  `json:"payDate" db:"pay_date"`
	PaySum  float64 `json:"paySum" db:"pay_sum"`
}

func (cp *ContractPayment) UnmarshalJSON(data []byte) error {
	type Alias ContractPayment
	aux := &struct {
		PaySum string `json:"paySum"`
		*Alias
	}{
		Alias: (*Alias)(cp),
	}

	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}

	var err error
	if cp.PaySum, err = strconv.ParseFloat(aux.PaySum, 64); err != nil {
		return fmt.Errorf("failed to parse PaySum: %v", err)
	}

	return nil
}

func (c *Contract) UnmarshalJSON(data []byte) error {
	type Alias Contract
	aux := &struct {
		ContractSum     string `json:"contractSum"`
		ContractSumWnds string `json:"contractSumWnds"`
		FaktSum         string `json:"faktSum"`
		FaktSumWnds     string `json:"faktSumWnds"`
		*Alias
	}{
		Alias: (*Alias)(c),
	}

	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}

	var err error
	if c.ContractSum, err = strconv.ParseFloat(aux.ContractSum, 64); err != nil {
		return err
	}
	if c.ContractSumWnds, err = strconv.ParseFloat(aux.ContractSumWnds, 64); err != nil {
		return err
	}
	if c.FaktSum, err = strconv.ParseFloat(aux.FaktSum, 64); err != nil {
		return err
	}
	if c.FaktSumWnds, err = strconv.ParseFloat(aux.FaktSumWnds, 64); err != nil {
		return err
	}

	return nil
}
