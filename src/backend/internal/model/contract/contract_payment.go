package contract

import (
	"encoding/json"
	"fmt"
)

type Payment struct {
	ID         int64   `db:"id"          json:"id"`
	ContractID int64   `db:"contract_id" json:"contractId"`
	ActID      int64   `db:"act_id"      json:"actId"`
	CreateDate string  `db:"create_date" json:"createDate"`
	PayDate    string  `db:"pay_date"    json:"payDate"`
	PaySum     float64 `db:"pay_sum"     json:"paySum"`
	Currency   string  `db:"currency"    json:"currency"`
	Rate       float64 `db:"rate"        json:"rate"`
	// Ordinal is the payment's position in its contract's snapshot. An export
	// resumes from it, because payments of one contract may share a date.
	Ordinal int64 `db:"-" json:"-"`
}

func (cp *Payment) UnmarshalJSON(data []byte) error {
	type Alias struct {
		ID         int64  `json:"id"`
		ContractID int64  `json:"contractId"`
		ActID      int64  `json:"actId"`
		CreateDate string `json:"createDate"`
		PayDate    string `json:"payDate"`
		PaySum     any    `json:"paySum"`
		Currency   string `json:"currency"`
		Rate       any    `json:"rate"`
	}

	var aux Alias
	if err := json.Unmarshal(data, &aux); err != nil {
		return fmt.Errorf("unmarshal: %w", err)
	}

	cp.ID = aux.ID
	cp.ContractID = aux.ContractID
	cp.ActID = aux.ActID
	cp.CreateDate = aux.CreateDate
	cp.PayDate = aux.PayDate
	cp.Currency = aux.Currency

	paySum, err := parseFloat("paySum", aux.PaySum)
	if err != nil {
		return fmt.Errorf("parse PaySum: %w", err)
	}
	cp.PaySum = paySum
	rate, err := parseFloat("rate", aux.Rate)
	if err != nil {
		return fmt.Errorf("parse Rate: %w", err)
	}
	cp.Rate = rate

	return nil
}
