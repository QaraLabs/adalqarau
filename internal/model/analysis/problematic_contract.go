package analysis

import (
	"github.com/DACA-Project/daca-api/internal/model/common"
	"github.com/DACA-Project/daca-api/internal/model/company"
	pb "github.com/DACA-Project/daca-api/internal/pb/problematic_contracts/v1"
)

type ProblematicContract struct {
	ID                int64                  `json:"id"                           db:"id"                  yaml:"id"`
	ContractNumberSys string                 `json:"contract_number_sys"          db:"contract_number_sys" yaml:"contract_number_sys"`
	CrDate            string                 `json:"crdate"                       db:"crdate"              yaml:"crdate"`
	PayDate           string                 `json:"pay_date"                     db:"pay_date"            yaml:"pay_date"`
	ActTypes          []string               `json:"act_types"                    db:"act_types"           yaml:"act_types"`
	PaySum            float64                `json:"pay_sum"                      db:"pay_sum"             yaml:"pay_sum"`
	CustomerBIN       string                 `json:"customer_bin"                 db:"customer_bin"        yaml:"customer_bin"`
	SupplierBIN       string                 `json:"supplier_bin"                 db:"supplier_bin"        yaml:"supplier_bin"`
	Customer          company.Company        `json:"customer"                     db:"-"                   yaml:"customer"`
	Supplier          company.Company        `json:"supplier"                     db:"-"                   yaml:"supplier"`
	RegionID          int32                  `json:"region_id"                    db:"region_id"           yaml:"region_id"`
	Year              int32                  `json:"year"                         db:"year"                yaml:"year"`
	FaktTradeName     string                 `json:"fakt_trade_name"              db:"fakt_trade_name"     yaml:"fakt_trade_name"`
	Status            common.IndicatorStatus `json:"status"                       db:"status"              yaml:"status"`
	Reason            *string                `json:"reason,omitempty"             db:"reason"              yaml:"reason,omitempty"`
	LastContractDate  *string                `json:"last_contract_date,omitempty" db:"last_contract_date"  yaml:"last_contract_date,omitempty"`
}

// MapActTypeCodes replaces numeric act type codes with human readable titles in-place.
// Unknown codes are left unchanged.
func (p *ProblematicContract) MapActTypeCodes() {
	actTypeTitles := map[string]string{
		"1": "электронный",
		"2": "бумажный",
	}
	for i, t := range p.ActTypes {
		if title, ok := actTypeTitles[t]; ok {
			p.ActTypes[i] = title
		}
	}
}

func (p *ProblematicContract) ToProto() *pb.ProblematicContract {
	return &pb.ProblematicContract{
		Id:                p.ID,
		ContractNumberSys: p.ContractNumberSys,
		Crdate:            p.CrDate,
		PayDate:           p.PayDate,
		ActTypes:          p.ActTypes,
		PaySum:            p.PaySum,
		Supplier:          p.Supplier.ToProtoSupplier(),
		Customer:          p.Customer.ToProtoCustomer(),
		RegionId:          p.RegionID,
		FaktTradeMethod:   p.FaktTradeName,
	}
}

func (p *ProblematicContract) ToProtoSlice(
	contracts []ProblematicContract,
) []*pb.ProblematicContract {
	var pbContracts []*pb.ProblematicContract
	for _, contract := range contracts {
		pbContracts = append(pbContracts, contract.ToProto())
	}
	return pbContracts
}
