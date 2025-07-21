package models

import (
	"time"

	pb "github.com/DACA-Project/daca-api/internal/pb/dumping_contracts/v1"
)

type DumpingContract struct {
	ID                int64     `json:"id"                           db:"id"`
	ContractNumberSys string    `json:"contract_number_sys"          db:"contract_number_sys"`
	DumpingPercentage float64   `json:"dumping_percentage"           db:"dumping_percentage"`
	TotalPlannedSum   float64   `json:"total_planned_sum"            db:"total_planned_sum"`
	TotalContractSum  float64   `json:"total_contract_sum"           db:"total_contract_sum"`
	FaktTradeName     string    `json:"fakt_trade_name"              db:"fakt_trade_name"`
	CustomerBIN       string    `json:"customer_bin"                 db:"customer_bin"`
	SupplierBIN       string    `json:"supplier_bin"                 db:"supplier_bin"`
	RegionID          int       `json:"region_id"                    db:"region_id"`
	Year              int       `json:"year"                         db:"year"`
	Status            int       `json:"status"                       db:"status"`
	Reason            string    `json:"reason,omitempty"             db:"reason"`
	CreatedAt         time.Time `json:"created_at,omitempty"         db:"created_at"`
	LastContractDate  *string   `json:"last_contract_date,omitempty" db:"last_contract_date"`

	Customer Company `json:"customer"`
	Supplier Company `json:"supplier"`
}

func (d *DumpingContract) ToProto() *pb.DumpingContract {
	return &pb.DumpingContract{
		Id:                d.ID,
		DumpingPercentage: d.DumpingPercentage,
		TotalPlannedSum:   d.TotalPlannedSum,
		TotalContractSum:  d.TotalContractSum,
		FaktTradeMethod:   d.FaktTradeName,
		Customer:          d.Customer.ToProtoCustomer(),
		Supplier:          d.Supplier.ToProtoSupplier(),
	}
}
