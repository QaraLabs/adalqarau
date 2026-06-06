package contract

import (
	"encoding/json"
	"fmt"
	"strconv"
)

type Payment struct {
	ContractID int64   `db:"contract_id" json:"contractId"`
	PayDate    string  `db:"pay_date"    json:"payDate"`
	PaySum     float64 `db:"pay_sum"     json:"paySum"`
}

func (cp *Payment) UnmarshalJSON(data []byte) error {
	const op = "contract.Payment.UnmarshalJSON"

	type Alias struct {
		ContractID int64  `json:"contractId"`
		PayDate    string `json:"payDate"`
		PaySum     string `json:"paySum"`
	}

	var aux Alias
	if err := json.Unmarshal(data, &aux); err != nil {
		return fmt.Errorf("%s: unmarshal: %w", op, err)
	}

	cp.ContractID = aux.ContractID
	cp.PayDate = aux.PayDate

	if aux.PaySum != "" {
		var err error
		if cp.PaySum, err = strconv.ParseFloat(aux.PaySum, 64); err != nil {
			return fmt.Errorf("%s: parse PaySum: %w", op, err)
		}
	}

	return nil
}
