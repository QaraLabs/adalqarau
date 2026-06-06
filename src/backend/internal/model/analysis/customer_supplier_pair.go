package analysis

import (
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/partnership_intensity/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
)

type CustomerSupplierPair struct {
	ID                 int64                  `json:"id"                         db:"id"`
	CustomerBIN        string                 `json:"customer_bin"               db:"customer_bin"`
	SupplierBIN        string                 `json:"supplier_bin"               db:"supplier_bin"`
	Count              int                    `json:"count"                      db:"count"`
	CustomerPercentage float64                `json:"customer_percentage"        db:"customer_percentage"`
	SupplierPercentage float64                `json:"supplier_percentage"        db:"supplier_percentage"`
	Customer           company.Company        `json:"customer"`
	Supplier           company.Company        `json:"supplier"`
	Status             common.IndicatorStatus `json:"status"`
	Reason             *string                `json:"reason,omitempty"`
	AssignedTo         *string                `json:"assigned_to,omitempty"`
	AssignedToName     *string                `json:"assigned_to_name,omitempty"`
	Hidden             bool                   `json:"hidden"                     db:"hidden"`
	Year               int32                  `json:"year"                       db:"year"`
}

func (p *CustomerSupplierPair) ToProto() *pb.PartnershipIntensity {
	return &pb.PartnershipIntensity{
		Id:                 p.ID,
		Count:              int32(p.Count),
		CustomerPercentage: p.CustomerPercentage,
		SupplierPercentage: p.SupplierPercentage,
		Supplier:           p.Supplier.ToProtoSupplier(),
		Customer:           p.Customer.ToProtoCustomer(),
		Status:             pbshared.IndicatorStatus(p.Status),
		Reason:             p.Reason,
		AssignedTo:         p.AssignedTo,
		AssignedToName:     p.AssignedToName,
		Year:               p.Year,
	}
}

func (p *CustomerSupplierPair) ToProtoSlice(
	pairs []CustomerSupplierPair,
) []*pb.PartnershipIntensity {
	if len(pairs) == 0 {
		return nil
	}

	pbPairs := make([]*pb.PartnershipIntensity, 0, len(pairs))
	for _, pair := range pairs {
		pbPairs = append(pbPairs, pair.ToProto())
	}
	return pbPairs
}
