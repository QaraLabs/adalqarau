package models

import (
	"encoding/json"
	"fmt"
	"strconv"
)

type ContractPayment struct {
	ContractID int64   `db:"contract_id"`
	PayDate    string  `json:"payDate" db:"pay_date"`
	PaySum     float64 `json:"paySum" db:"pay_sum"`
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

	if aux.PaySum != "" {
		var err error
		if cp.PaySum, err = strconv.ParseFloat(aux.PaySum, 64); err != nil {
			return fmt.Errorf("failed to parse PaySum: %v", err)
		}
	}

	return nil
}
