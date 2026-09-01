package protomapping

import (
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
)

func ContractsToProto(contracts []contract.Contract) []*pbshared.Contract {
	result := make([]*pbshared.Contract, len(contracts))
	for index, value := range contracts {
		result[index] = &pbshared.Contract{
			Id:                value.ID,
			ContractSum:       value.ContractSum,
			FaktSum:           value.FaktSum,
			RootId:            value.RootID,
			ParentId:          value.ParentID,
			CustomerBin:       value.CustomerBIN,
			SupplierBin:       value.SupplierBIN,
			Crdate:            value.CrDate,
			LastUpdateDate:    value.LastUpdateDate,
			FinYear:           int32(value.FinYear),
			FaktTradeMethod:   value.FaktTradeName,
			FaktTradeMethodKk: value.FaktTradeNameKk,
		}
	}
	return result
}
