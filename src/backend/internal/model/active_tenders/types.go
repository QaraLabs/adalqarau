package activetenders

import "time"

type Tender struct {
	ID             int64
	Number         string
	NameRu         string
	NameKk         string
	CustomerBin    string
	CustomerNameRu string
	CustomerNameKk string
	CustomerRegion int32
	PublishedAt    time.Time
	Deadline       time.Time
	StatusID       int32
	StatusRu       string
	StatusKk       string
	TotalSum       float64
	Items          []Item
}

// Page preserves the source cursor even when non-active records are filtered out.
type Page struct {
	Tenders   []Tender
	NextAfter int64
	HasMore   bool
}

type Item struct {
	ID int64
	// LotID identifies a lot-only item; zero retains the original plan identity.
	LotID                  int64
	TenderID               int64
	NameRu                 string
	NameKk                 string
	EnstruCode             string
	UnitCode               string
	Quantity               float64
	Amount                 float64
	HistoricalAveragePrice *float64
}
