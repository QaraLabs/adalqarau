package analysis

import "github.com/QaraLabs/adalqarau/src/backend/internal/model/company"

type ContractFragmentation struct {
	ID                 int64
	CustomerBIN        string
	SupplierBIN        string
	Customer           company.Company
	Supplier           company.Company
	RefEnstruCode      string
	RefEnstruName      *string
	RefEnstruDesc      *string
	RefEnstruExtraDesc *string
	FaktTradeName      string
	RegionID           int32
	Year               int32
	MonthStart         int32
	MonthEnd           int32
	TotalSum           float64
	AvgMonthSum        float64
	MonthsCount        int32
	ContractCount      int32
	MonthSums          map[int32]float64
	Contracts          []ContractFragmentationContract
}

type ContractFragmentationContract struct {
	ID                int64                          `json:"id"`
	ContractNumberSys string                         `json:"contract_number_sys"`
	ContractDate      string                         `json:"contract_date"`
	ContractSum       float64                        `json:"contract_sum"`
	FaktSum           float64                        `json:"fakt_sum"`
	PaySum            float64                        `json:"pay_sum"`
	PayDate           string                         `json:"pay_date"`
	Payments          []ContractFragmentationPayment `json:"payments"`
}

type ContractFragmentationPayment struct {
	PayDate string  `json:"pay_date"`
	PaySum  float64 `json:"pay_sum"`
}
