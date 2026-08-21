package partnershipintensity

import (
	"github.com/QaraLabs/adalqarau/src/backend/internal/app/protomapping"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/partnership_intensity/v1"
)

func toProtoCustomerSupplierPair(pair analysis.CustomerSupplierPair) *pb.PartnershipIntensity {
	return &pb.PartnershipIntensity{
		Id:                 pair.ID,
		Count:              int32(pair.Count),
		CustomerPercentage: pair.CustomerPercentage,
		SupplierPercentage: pair.SupplierPercentage,
		Supplier:           protomapping.ToProtoSupplier(pair.Supplier),
		Customer:           protomapping.ToProtoCustomer(pair.Customer),
		Year:               pair.Year,
		RegionId:           pair.RegionID,
	}
}

func toProtoCustomerSupplierPairs(pairs []analysis.CustomerSupplierPair) []*pb.PartnershipIntensity {
	if len(pairs) == 0 {
		return nil
	}

	result := make([]*pb.PartnershipIntensity, 0, len(pairs))
	for _, pair := range pairs {
		result = append(result, toProtoCustomerSupplierPair(pair))
	}
	return result
}
