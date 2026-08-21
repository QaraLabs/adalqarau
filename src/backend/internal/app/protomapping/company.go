package protomapping

import (
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
)

func ToProtoCustomer(value company.Company) *pbshared.Customer {
	return &pbshared.Customer{
		Pid:        value.PID,
		Bin:        value.BIN,
		Name:       value.NameRu,
		FullName:   value.FullNameRu,
		NameKk:     value.NameKk,
		FullNameKk: value.FullNameKk,
	}
}

func ToProtoSupplier(value company.Company) *pbshared.Supplier {
	return &pbshared.Supplier{
		Pid:        value.PID,
		Bin:        value.BIN,
		Name:       value.NameRu,
		FullName:   value.FullNameRu,
		NameKk:     value.NameKk,
		FullNameKk: value.FullNameKk,
	}
}
