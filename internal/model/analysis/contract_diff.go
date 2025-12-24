package analysis

import (
	"github.com/DACA-Project/daca-api/internal/model/common"
	"github.com/DACA-Project/daca-api/internal/model/company"
	pb "github.com/DACA-Project/daca-api/internal/pb/contract_diff/v1"
	pbshared "github.com/DACA-Project/daca-api/internal/pb/shared/v1"
	"github.com/samber/lo"
)

type ContractDiff struct {
	ID                     int64                  `json:"id"`
	LastID                 int64                  `json:"last_id"`
	FirstID                int64                  `json:"first_id"`
	ContractSumDiffPercent *float64               `json:"contract_sum_diff_percent,omitempty"`
	FaktSumDiffPercent     *float64               `json:"fakt_sum_diff_percent,omitempty"`
	MaxDiffPercent         *float64               `json:"max_diff_percent,omitempty"`
	CalculatedAt           string                 `json:"calculated_at,omitempty"`
	CustomerBIN            string                 `json:"customer_bin,omitempty"`
	SupplierBIN            string                 `json:"supplier_bin,omitempty"`
	FirstContractSum       *float64               `json:"first_contract_sum,omitempty"`
	LastContractSum        *float64               `json:"last_contract_sum,omitempty"`
	FirstFaktSum           *float64               `json:"first_fakt_sum,omitempty"`
	LastFaktSum            *float64               `json:"last_fakt_sum,omitempty"`
	Customer               company.Company        `json:"customer"`
	Supplier               company.Company        `json:"supplier"`
	ContractCount          int                    `json:"contract_count"`
	RegionID               int32                  `json:"region_id"`
	FaktTradeName          string                 `json:"fakt_trade_name"`
	Status                 common.IndicatorStatus `json:"status"`
	Reason                 *string                `json:"reason,omitempty"`
	AssignedTo             *string                `json:"assigned_to,omitempty"`
	AssignedToName         *string                `json:"assigned_to_name,omitempty"`
	LastContractDate       *string                `json:"last_contract_date,omitempty"`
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
		Status:                 pbshared.IndicatorStatus(d.Status),
		Reason:                 d.Reason,
		AssignedTo:             d.AssignedTo,
		AssignedToName:         d.AssignedToName,
	}
}

func (d *ContractDiff) ToProtoSlice(contractDiffs []ContractDiff) []*pb.ContractDiff {
	var pbContractDiffs []*pb.ContractDiff
	for _, diff := range contractDiffs {
		pbContractDiffs = append(pbContractDiffs, diff.ToProto())
	}
	return pbContractDiffs
}
