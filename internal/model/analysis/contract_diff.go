package analysis

import (
	"github.com/DACA-Project/daca-api/internal/model/common"
	"github.com/DACA-Project/daca-api/internal/model/company"
	pb "github.com/DACA-Project/daca-api/internal/pb/contract_diff/v1"
	"github.com/samber/lo"
)

type ContractDiff struct {
	ID                     int64                  `json:"id"                                  db:"id"                        yaml:"id"`
	LastID                 int64                  `json:"last_id"                             db:"last_id"                   yaml:"last_id"`
	FirstID                int64                  `json:"first_id"                            db:"first_id"                  yaml:"first_id"`
	ContractSumDiffPercent *float64               `json:"contract_sum_diff_percent,omitempty" db:"contract_sum_diff_percent" yaml:"contract_sum_diff_percent,omitempty"`
	FaktSumDiffPercent     *float64               `json:"fakt_sum_diff_percent,omitempty"     db:"fakt_sum_diff_percent"     yaml:"fakt_sum_diff_percent,omitempty"`
	MaxDiffPercent         *float64               `json:"max_diff_percent,omitempty"          db:"max_diff_percent"          yaml:"max_diff_percent,omitempty"`
	CalculatedAt           string                 `json:"calculated_at,omitempty"             db:"calculated_at"             yaml:"calculated_at,omitempty"`
	CustomerBIN            string                 `json:"customer_bin,omitempty"              db:"customer_bin"              yaml:"customer_bin,omitempty"`
	SupplierBIN            string                 `json:"supplier_bin,omitempty"              db:"supplier_bin"              yaml:"supplier_bin,omitempty"`
	FirstContractSum       *float64               `json:"first_contract_sum,omitempty"        db:"first_contract_sum"        yaml:"first_contract_sum,omitempty"`
	LastContractSum        *float64               `json:"last_contract_sum,omitempty"         db:"last_contract_sum"         yaml:"last_contract_sum,omitempty"`
	FirstFaktSum           *float64               `json:"first_fakt_sum,omitempty"            db:"first_fakt_sum"            yaml:"first_fakt_sum,omitempty"`
	LastFaktSum            *float64               `json:"last_fakt_sum,omitempty"             db:"last_fakt_sum"             yaml:"last_fakt_sum,omitempty"`
	Customer               company.Company        `json:"customer"                            db:"-"                         yaml:"customer"`
	Supplier               company.Company        `json:"supplier"                            db:"-"                         yaml:"supplier"`
	ContractCount          int                    `json:"contract_count"                      db:"contract_count"            yaml:"contract_count"`
	RegionID               int32                  `json:"region_id"                           db:"region_id"                 yaml:"region_id"`
	FaktTradeName          string                 `json:"fakt_trade_name"                     db:"fakt_trade_name"           yaml:"fakt_trade_name"`
	Status                 common.IndicatorStatus `json:"status"                              db:"status"                    yaml:"status"`
	Reason                 *string                `json:"reason,omitempty"                    db:"reason"                    yaml:"reason,omitempty"`
	LastContractDate       *string                `json:"last_contract_date,omitempty"        db:"last_contract_date"        yaml:"last_contract_date,omitempty"`
}

func (d *ContractDiff) ToProto() *pb.ContractDiff {
	return &pb.ContractDiff{
		Id:                     d.ID,
		LastId:                 d.LastID,
		FirstId:                d.FirstID,
		ContractSumDiffPercent: lo.FromPtr(d.ContractSumDiffPercent),
		FaktSumDiffPercent:     lo.FromPtr(d.FaktSumDiffPercent),
		CustomerBin:            d.CustomerBIN,
		SupplierBin:            d.SupplierBIN,
		Customer:               d.Customer.ToProtoCustomer(),
		Supplier:               d.Supplier.ToProtoSupplier(),
		RegionId:               d.RegionID,
		FaktTradeMethod:        d.FaktTradeName,
	}
}

func (d *ContractDiff) ToProtoSlice(contractDiffs []ContractDiff) []*pb.ContractDiff {
	var pbContractDiffs []*pb.ContractDiff
	for _, diff := range contractDiffs {
		pbContractDiffs = append(pbContractDiffs, diff.ToProto())
	}
	return pbContractDiffs
}
