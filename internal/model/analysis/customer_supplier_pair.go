package analysis

import (
	"github.com/DACA-Project/daca-api/internal/model/common"
	"github.com/DACA-Project/daca-api/internal/model/company"
	pb "github.com/DACA-Project/daca-api/internal/pb/customer_supplier_pair/v1"
)

type CustomerSupplierPair struct {
	ID                 int64                  `json:"id"                  db:"id"                  yaml:"id"`
	CustomerBIN        string                 `json:"customer_bin"        db:"customer_bin"        yaml:"customer_bin"`
	SupplierBIN        string                 `json:"supplier_bin"        db:"supplier_bin"        yaml:"supplier_bin"`
	Count              int                    `json:"count"               db:"count"               yaml:"count"`
	CustomerPercentage float64                `json:"customer_percentage" db:"customer_percentage" yaml:"customer_percentage"`
	SupplierPercentage float64                `json:"supplier_percentage" db:"supplier_percentage" yaml:"supplier_percentage"`
	Customer           company.Company        `json:"customer"            db:"-"                   yaml:"customer"`
	Supplier           company.Company        `json:"supplier"            db:"-"                   yaml:"supplier"`
	Status             common.IndicatorStatus `json:"status"              db:"status"              yaml:"status"`
	Reason             *string                `json:"reason,omitempty"    db:"reason"              yaml:"reason,omitempty"`
	Hidden             bool                   `json:"hidden"              db:"hidden"              yaml:"hidden"`
}

func (p *CustomerSupplierPair) ToProto() *pb.CustomerSupplierPair {
	return &pb.CustomerSupplierPair{
		Id:                 p.ID,
		CustomerBin:        p.CustomerBIN,
		SupplierBin:        p.SupplierBIN,
		Count:              int32(p.Count),
		CustomerPercentage: p.CustomerPercentage,
		SupplierPercentage: p.SupplierPercentage,
		Supplier:           p.Supplier.ToProtoSupplier(),
		Customer:           p.Customer.ToProtoCustomer(),
	}
}

func (p *CustomerSupplierPair) ToProtoSlice(
	pairs []CustomerSupplierPair,
) []*pb.CustomerSupplierPair {
	var pbPairs []*pb.CustomerSupplierPair
	for _, pair := range pairs {
		pbPairs = append(pbPairs, pair.ToProto())
	}
	return pbPairs
}
