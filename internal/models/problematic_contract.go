package models

type ProblematicContract struct {
	ID                int64    `json:"id" db:"id"`
	ContractNumberSys string   `json:"contract_number_sys" db:"contract_number_sys"`
	CrDate            string   `json:"crdate" db:"crdate"`
	PayDate           string   `json:"pay_date" db:"pay_date"`
	ActTypes          []string `json:"act_types" db:"act_types"`
	PaySum            float64  `json:"pay_sum"`
}
