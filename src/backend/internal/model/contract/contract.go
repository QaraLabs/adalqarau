package contract

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

// MinFinYear represents the minimum financial year supported in the system.
const MinFinYear = 2016

type Contract struct {
	ID                    int64            `json:"id"                    db:"id"`
	ContractSum           float64          `json:"contractSum"           db:"contract_sum"`
	FaktSum               float64          `json:"faktSum"               db:"fakt_sum"`
	RootID                int64            `json:"rootId"                db:"root_id"`
	ParentID              int64            `json:"parentId"              db:"parent_id"`
	RefContractYearTypeID int64            `json:"refContractYearTypeId" db:"ref_contract_year_type_id"`
	CustomerBIN           string           `json:"customerBin"           db:"customer_bin"`
	SupplierBIN           string           `json:"supplierBiin"          db:"supplier_bin"`
	CrDate                string           `json:"crdate"                db:"crdate"`
	LastUpdateDate        string           `json:"lastUpdateDate"        db:"last_update_date"`
	FinYear               int              `json:"finYear"               db:"fin_year"`
	RefContractStatusID   int64            `json:"refContractStatusId"   db:"ref_contract_status_id"`
	RefSubjectTypeID      int64            `json:"refSubjectTypeId"      db:"ref_subject_type_id"`
	RefContractTypeID     int64            `json:"refContractTypeId"     db:"ref_contract_type_id"`
	CustomerLegalAddress  string           `json:"customerLegalAddress"  db:"customer_legal_address"`
	SupplierLegalAddress  string           `json:"supplierLegalAddress"  db:"supplier_legal_address"`
	TrdBuyID              int64            `json:"trdBuyId"              db:"trd_buy_id"`
	TrdBuyNumberAnno      string           `json:"trdBuyNumberAnno"      db:"trd_buy_number_anno"`
	Supplier              company.Company  `json:"Supplier"              db:"-"`
	Customer              company.Company  `json:"Customer"              db:"-"`
	Acts                  []Act            `json:"Acts"                  db:"-"`
	ContractNumberSys     string           `json:"contractNumberSys"     db:"contract_number_sys"`
	ContractPayments      []Payment        `json:"ContractPayment"       db:"-"`
	RegionID              int32            `json:"regionId"              db:"region_id"`
	FaktTradeMethods      FaktTradeMethods `json:"FaktTradeMethods"      db:"-"`
	FaktTradeName         string           `json:"faktTradeName"         db:"fakt_trade_name"`
	FaktTradeNameKk       string           `json:"faktTradeNameKk"       db:"fakt_trade_name_kk"`
	ContractUnits         []Unit           `json:"ContractUnits"         db:"-"`
	TrdBuy                TrdBuy           `json:"TrdBuy"                db:"-"`
}

type RegionBackfillCandidate struct {
	ID                   int64
	CustomerLegalAddress string
}

type TrdBuy struct {
	TotalSum float64 `json:"totalSum" db:"plan_sum"`
}

type FaktTradeMethods struct {
	NameRu string `json:"nameRu" db:"fakt_trade_name"`
	NameKk string `json:"nameKk" db:"fakt_trade_name_kk"`
}

type Act struct {
	TypeAct int64 `json:"typeAct" db:"type_act"`
}

type Unit struct {
	Plans *Plan `json:"Plans" db:"-"`
}

func (c *Contract) UnmarshalJSON(data []byte) error {
	const op = "contract.Contract.UnmarshalJSON"

	var aux contractJSON
	if err := json.Unmarshal(data, &aux); err != nil {
		return fmt.Errorf("%s: unmarshal: %w", op, err)
	}

	contractSum, err := parseFloat(op, "contractSum", aux.ContractSum)
	if err != nil {
		return fmt.Errorf("%s: failed to parse contractSum: %w", op, err)
	}

	faktSum, err := parseFloat(op, "faktSum", aux.FaktSum)
	if err != nil {
		return fmt.Errorf("%s: failed to parse faktSum: %w", op, err)
	}

	c.assignFromJSON(aux, contractSum, faktSum)
	return nil
}

func parseFloat(op, fieldName string, val any) (float64, error) {
	switch v := val.(type) {
	case float64:
		return v, nil
	case string:
		if v == "" {
			return 0, nil
		}
		f, err := strconv.ParseFloat(v, 64)
		if err != nil {
			logger.Warn(context.Background(), "Failed to parse float from string",
				slog.String("op", op),
				slog.String("field", fieldName),
				slog.String("value", v),
				logger.WithError(err))
			return 0, fmt.Errorf("invalid float value for field %s: %s", fieldName, v)
		}
		return f, nil
	case int:
		return float64(v), nil
	case int64:
		return float64(v), nil
	case nil:
		return 0, nil
	default:
		logger.Warn(context.Background(), "Unexpected type for float field",
			slog.String("op", op),
			slog.String("field", fieldName),
			slog.String("type", fmt.Sprintf("%T", v)),
			slog.String("value", fmt.Sprintf("%v", v)))
		return 0, fmt.Errorf("unsupported type %T for field %s", v, fieldName)
	}
}

type contractJSON struct {
	ID                    int64            `json:"id"`
	ContractSum           any              `json:"contractSum"`
	FaktSum               any              `json:"faktSum"`
	RootID                int64            `json:"rootId"`
	ParentID              int64            `json:"parentId"`
	RefContractYearTypeID int64            `json:"refContractYearTypeId"`
	CustomerBIN           string           `json:"customerBin"`
	SupplierBIN           string           `json:"supplierBiin"`
	CrDate                string           `json:"crdate"`
	LastUpdateDate        string           `json:"lastUpdateDate"`
	FinYear               int              `json:"finYear"`
	RefContractStatusID   int64            `json:"refContractStatusId"`
	RefSubjectTypeID      int64            `json:"refSubjectTypeId"`
	RefContractTypeID     int64            `json:"refContractTypeId"`
	CustomerLegalAddress  string           `json:"customerLegalAddress"`
	SupplierLegalAddress  string           `json:"supplierLegalAddress"`
	TrdBuyID              int64            `json:"trdBuyId"`
	TrdBuyNumberAnno      string           `json:"trdBuyNumberAnno"`
	Supplier              company.Company  `json:"Supplier"`
	Customer              company.Company  `json:"Customer"`
	Acts                  []Act            `json:"Acts"`
	ContractNumberSys     string           `json:"contractNumberSys"`
	ContractPayments      []Payment        `json:"ContractPayment"`
	RegionID              int32            `json:"regionId"`
	FaktTradeMethods      FaktTradeMethods `json:"FaktTradeMethods"`
	FaktTradeName         string           `json:"faktTradeName"`
	FaktTradeNameKk       string           `json:"faktTradeNameKk"`
	ContractUnits         []Unit           `json:"ContractUnits"`
	TrdBuy                TrdBuy           `json:"TrdBuy"`
}

func (c *Contract) assignFromJSON(aux contractJSON, contractSum, faktSum float64) {
	*c = Contract{
		ID:                    aux.ID,
		ContractSum:           contractSum,
		FaktSum:               faktSum,
		RootID:                aux.RootID,
		ParentID:              aux.ParentID,
		RefContractYearTypeID: aux.RefContractYearTypeID,
		CustomerBIN:           aux.CustomerBIN,
		SupplierBIN:           aux.SupplierBIN,
		CrDate:                aux.CrDate,
		LastUpdateDate:        aux.LastUpdateDate,
		FinYear:               aux.FinYear,
		RefContractStatusID:   aux.RefContractStatusID,
		RefSubjectTypeID:      aux.RefSubjectTypeID,
		RefContractTypeID:     aux.RefContractTypeID,
		CustomerLegalAddress:  aux.CustomerLegalAddress,
		SupplierLegalAddress:  aux.SupplierLegalAddress,
		TrdBuyID:              aux.TrdBuyID,
		TrdBuyNumberAnno:      aux.TrdBuyNumberAnno,
		Supplier:              aux.Supplier,
		Customer:              aux.Customer,
		Acts:                  aux.Acts,
		ContractNumberSys:     aux.ContractNumberSys,
		ContractPayments:      aux.ContractPayments,
		RegionID:              aux.RegionID,
		FaktTradeMethods:      aux.FaktTradeMethods,
		FaktTradeName:         firstNonEmpty(aux.FaktTradeName, aux.FaktTradeMethods.NameRu),
		FaktTradeNameKk:       firstNonEmpty(aux.FaktTradeNameKk, aux.FaktTradeMethods.NameKk),
		ContractUnits:         aux.ContractUnits,
		TrdBuy:                aux.TrdBuy,
	}
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func (c *Contract) ToContractsProto(
	contracts []Contract,
) []*pbshared.Contract {
	pbContracts := make([]*pbshared.Contract, len(contracts))
	for i, contract := range contracts {
		pbContracts[i] = &pbshared.Contract{
			Id:                contract.ID,
			ContractSum:       contract.ContractSum,
			FaktSum:           contract.FaktSum,
			RootId:            contract.RootID,
			ParentId:          contract.ParentID,
			CustomerBin:       contract.CustomerBIN,
			SupplierBin:       contract.SupplierBIN,
			Crdate:            contract.CrDate,
			LastUpdateDate:    contract.LastUpdateDate,
			FinYear:           int32(contract.FinYear),
			FaktTradeMethod:   contract.FaktTradeName,
			FaktTradeMethodKk: contract.FaktTradeNameKk,
		}
	}
	return pbContracts
}

// ValidateInvariants validates contract model invariants before persistence or usage.
func (c *Contract) ValidateInvariants() error {
	const op = "contract.Contract.ValidateInvariants"

	badRequest := func(msg string) error {
		return human_error.BadRequest(fmt.Errorf("%s: %s", op, msg), msg)
	}

	// Validate contract sum is not negative
	if c.ContractSum < 0 {
		return badRequest("сумма договора не может быть отрицательной")
	}

	// Validate fakt sum is not negative
	if c.FaktSum < 0 {
		return badRequest("фактическая сумма не может быть отрицательной")
	}

	// Validate ID is not negative
	if c.ID < 0 {
		return badRequest("ID договора не может быть отрицательным")
	}

	// Validate RootID is not negative
	if c.RootID < 0 {
		return badRequest("ID корневого договора не может быть отрицательным")
	}

	// Validate ParentID is not negative
	if c.ParentID < 0 {
		return badRequest("ID родительского договора не может быть отрицательным")
	}

	// Validate RefContractYearTypeID is positive
	if c.RefContractYearTypeID <= 0 {
		return badRequest("ID типа года договора должен быть положительным")
	}

	// Validate CustomerBIN is not blank
	if c.CustomerBIN == "" {
		return badRequest("БИН заказчика не может быть пустым")
	}

	// Validate SupplierBIN is not blank
	if c.SupplierBIN == "" {
		return badRequest("БИН поставщика не может быть пустым")
	}

	// Validate CrDate is not blank
	if c.CrDate == "" {
		return badRequest("дата создания не может быть пустой")
	}

	// Validate FinYear is positive and within range
	if c.FinYear <= 0 {
		return badRequest("финансовый год должен быть положительным")
	}
	if c.FinYear < MinFinYear || c.FinYear > time.Now().Year() {
		return badRequest(
			fmt.Sprintf("финансовый год должен быть между 2016 и %d", time.Now().Year()),
		)
	}

	// Validate RefContractStatusID is positive
	if c.RefContractStatusID <= 0 {
		return badRequest("ID статуса договора должен быть положительным")
	}

	// Validate RefSubjectTypeID is positive
	if c.RefSubjectTypeID <= 0 {
		return badRequest("ID типа предмета должен быть положительным")
	}

	// Validate RefContractTypeID is positive
	if c.RefContractTypeID <= 0 {
		return badRequest("ID типа договора должен быть положительным")
	}

	// Validate region
	reg := region.FromInt32(c.RegionID)
	if !reg.IsValid() {
		return badRequest("недопустимое значение региона")
	}

	return nil
}
