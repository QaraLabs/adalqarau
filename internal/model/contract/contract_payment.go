package contract

import (
	"encoding/json"
	"fmt"
	"strconv"
)

type ContractPayment struct {
	ContractID int64   `db:"contract_id" json:"contractId"`
	PayDate    string  `db:"pay_date"    json:"payDate"`
	PaySum     float64 `db:"pay_sum"     json:"paySum"`
}

func (cp *ContractPayment) UnmarshalJSON(data []byte) error {
	type Alias struct {
		ContractID int64  `json:"contractId"`
		PayDate    string `json:"payDate"`
		PaySum     string `json:"paySum"`
	}

	var aux Alias
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}

	cp.ContractID = aux.ContractID
	cp.PayDate = aux.PayDate

	if aux.PaySum != "" {
		var err error
		if cp.PaySum, err = strconv.ParseFloat(aux.PaySum, 64); err != nil {
			return fmt.Errorf("failed to parse PaySum: %w", err)
		}
	}

	return nil
}
