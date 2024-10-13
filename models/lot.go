package models

import (
	"encoding/json"
	"errors"
	"time"
)

type Lot struct {
	ID                 int64     `json:"id" db:"id"`
	LotNumber          string    `json:"lot_number" db:"lot_number"`
	RefLotStatusID     int       `json:"ref_lot_status_id" db:"ref_lot_status_id"`
	LastUpdateDate     time.Time `json:"last_update_date" db:"last_update_date"`
	UnionLots          bool      `json:"union_lots" db:"union_lots"`
	Count              float64   `json:"count" db:"count"`
	Amount             float64   `json:"amount" db:"amount"`
	NameRU             string    `json:"name_ru" db:"name_ru"`
	NameKZ             string    `json:"name_kz" db:"name_kz"`
	DescriptionRU      string    `json:"description_ru" db:"description_ru"`
	DescriptionKZ      string    `json:"description_kz" db:"description_kz"`
	CustomerID         int64     `json:"customer_id" db:"customer_id"`
	CustomerBIN        string    `json:"customer_bin" db:"customer_bin"`
	CustomerNameRU     string    `json:"customer_name_ru" db:"customer_name_ru"`
	CustomerNameKZ     string    `json:"customer_name_kz" db:"customer_name_kz"`
	TrdBuyNumberAnno   string    `json:"trd_buy_number_anno" db:"trd_buy_number_anno"`
	TrdBuyID           int64     `json:"trd_buy_id" db:"trd_buy_id"`
	Dumping            bool      `json:"dumping" db:"dumping"`
	PsdSign            int       `json:"psd_sign" db:"psd_sign"`
	ConsultingServices bool      `json:"consulting_services" db:"consulting_services"`
	PointList          []int     `json:"point_list" db:"point_list"`
	IndexDate          time.Time `json:"index_date" db:"index_date"`
	SystemID           int       `json:"system_id" db:"system_id"`
}

func (l *Lot) UnmarshalJSON(data []byte) error {
	type Alias Lot
	aux := &struct {
		LastUpdateDate     string      `json:"last_update_date"`
		IndexDate          string      `json:"index_date"`
		UnionLots          json.Number `json:"union_lots"`
		Dumping            json.Number `json:"dumping"`
		ConsultingServices json.Number `json:"consulting_services"`
		Amount             json.Number `json:"amount"` // Parsing amount as json.Number to handle any precision issues
		*Alias
	}{
		Alias: (*Alias)(l),
	}

	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}

	// Parse LastUpdateDate
	const layout = "2006-01-02 15:04:05"
	if aux.LastUpdateDate != "" {
		parsedTime, err := time.Parse(layout, aux.LastUpdateDate)
		if err != nil {
			return errors.New("error parsing LastUpdateDate: " + err.Error())
		}
		l.LastUpdateDate = parsedTime
	}

	// Parse IndexDate
	if aux.IndexDate != "" {
		parsedTime, err := time.Parse(layout, aux.IndexDate)
		if err != nil {
			return errors.New("error parsing IndexDate: " + err.Error())
		}
		l.IndexDate = parsedTime
	}

	// Parse UnionLots as boolean from json.Number
	l.UnionLots = aux.UnionLots == "1"

	// Parse Dumping as boolean from json.Number
	l.Dumping = aux.Dumping == "1"

	// Parse ConsultingServices as boolean from json.Number
	l.ConsultingServices = aux.ConsultingServices == "1"

	// Parse Amount as float64 from json.Number
	if aux.Amount != "" {
		amt, err := aux.Amount.Float64()
		if err != nil {
			return errors.New("error converting Amount to float64: " + err.Error())
		}
		l.Amount = amt
	}

	return nil
}
