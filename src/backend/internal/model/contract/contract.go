package contract

import (
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
)

// MinFinYear represents the minimum financial year supported in the system.
const MinFinYear = 2016

type Contract struct {
	ID                      int64            `json:"id"                    db:"id"`
	ContractSum             float64          `json:"contractSum"           db:"contract_sum"`
	FaktSum                 float64          `json:"faktSum"               db:"fakt_sum"`
	RootID                  int64            `json:"rootId"                db:"root_id"`
	ParentID                int64            `json:"parentId"              db:"parent_id"`
	RefContractYearTypeID   int64            `json:"refContractYearTypeId" db:"ref_contract_year_type_id"`
	CustomerBIN             string           `json:"customerBin"           db:"customer_bin"`
	SupplierBIN             string           `json:"supplierBiin"          db:"supplier_bin"`
	CrDate                  string           `json:"crdate"                db:"crdate"`
	LastUpdateDate          string           `json:"lastUpdateDate"        db:"last_update_date"`
	FinYear                 int              `json:"finYear"               db:"fin_year"`
	RefContractStatusID     int64            `json:"refContractStatusId"   db:"ref_contract_status_id"`
	Deleted                 int              `json:"deleted"               db:"deleted"`
	RefSubjectTypeID        int64            `json:"refSubjectTypeId"      db:"ref_subject_type_id"`
	RefContractTypeID       int64            `json:"refContractTypeId"     db:"ref_contract_type_id"`
	CustomerLegalAddress    string           `json:"customerLegalAddress"  db:"customer_legal_address"`
	SupplierLegalAddress    string           `json:"supplierLegalAddress"  db:"supplier_legal_address"`
	TrdBuyID                int64            `json:"trdBuyId"              db:"trd_buy_id"`
	TrdBuyNumberAnno        string           `json:"trdBuyNumberAnno"      db:"trd_buy_number_anno"`
	SignDate                string           `json:"signDate"              db:"sign_date"`
	EcEndDate               string           `json:"ecEndDate"             db:"ec_end_date"`
	PlanExecDate            string           `json:"planExecDate"          db:"plan_exec_date"`
	FaktExecDate            string           `json:"faktExecDate"          db:"fakt_exec_date"`
	ContractEndDate         string           `json:"contractEndDate"       db:"contract_end_date"`
	RefContractCancelID     int64            `json:"refContractCancelId"   db:"ref_contract_cancel_id"`
	RefCurrencyCode         string           `json:"refCurrencyCode"       db:"ref_currency_code"`
	ExchangeRate            float64          `json:"exchangeRate"          db:"exchange_rate"`
	Supplier                company.Company  `json:"Supplier"              db:"-"`
	Customer                company.Company  `json:"Customer"              db:"-"`
	Acts                    []Act            `json:"Acts"                  db:"-"`
	ContractNumberSys       string           `json:"contractNumberSys"     db:"contract_number_sys"`
	ContractPayments        []Payment        `json:"ContractPayment"       db:"-"`
	RegionID                int32            `json:"regionId"              db:"region_id"`
	FaktTradeMethods        FaktTradeMethods `json:"FaktTradeMethods"      db:"-"`
	FaktTradeName           string           `json:"faktTradeName"         db:"fakt_trade_name"`
	FaktTradeNameKk         string           `json:"faktTradeNameKk"       db:"fakt_trade_name_kk"`
	ContractUnits           []Unit           `json:"ContractUnits"         db:"-"`
	TrdBuy                  TrdBuy           `json:"TrdBuy"                db:"-"`
	RefContractStatus       Reference        `json:"RefContractStatus"    db:"-"`
	RefContractCancel       Reference        `json:"RefContractCancel"    db:"-"`
	RefContractStatusName   string           `json:"refContractStatusName" db:"ref_contract_status_name"`
	RefContractStatusNameKk string           `json:"refContractStatusNameKk" db:"ref_contract_status_name_kk"`
	RefContractCancelName   string           `json:"refContractCancelName" db:"ref_contract_cancel_name"`
	RefContractCancelNameKk string           `json:"refContractCancelNameKk" db:"ref_contract_cancel_name_kk"`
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

type Reference struct {
	NameRu string `json:"nameRu"`
	NameKk string `json:"nameKk"`
}

type Act struct {
	ID            int64   `json:"id"            db:"id"`
	AktDate       string  `json:"aktDate"       db:"akt_date"`
	NumberAct     string  `json:"numberAct"     db:"number_act"`
	ApproveDate   string  `json:"approveDate"   db:"approve_date"`
	RevokeDate    string  `json:"revokeDate"    db:"revoke_date"`
	CreateDateAct string  `json:"createDateAct" db:"create_date_act"`
	StatusID      int64   `json:"statusId"      db:"status_id"`
	StatusNameRu  string  `json:"statusNameRu"  db:"status_name_ru"`
	StatusNameKk  string  `json:"statusNameKz"  db:"status_name_kk"`
	IsDeleted     int     `json:"isDeleted"     db:"is_deleted"`
	DayOverdue    int     `json:"dayOverdue"    db:"day_overdue"`
	SumAvans      float64 `json:"sumAvans"      db:"sum_avans"`
	SumBeginning  float64 `json:"sumBeginning"  db:"sum_beginning"`
	SumFine       float64 `json:"sumFine"       db:"sum_fine"`
	SumPreviously float64 `json:"sumPreviously" db:"sum_previously"`
	TypeAct       int64   `json:"typeAct"       db:"type_act"`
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

	contractSum, err := parseFloat("contractSum", aux.ContractSum)
	if err != nil {
		return fmt.Errorf("%s: failed to parse contractSum: %w", op, err)
	}

	faktSum, err := parseFloat("faktSum", aux.FaktSum)
	if err != nil {
		return fmt.Errorf("%s: failed to parse faktSum: %w", op, err)
	}

	c.assignFromJSON(aux, contractSum, faktSum)
	return nil
}

func parseFloat(fieldName string, val any) (float64, error) {
	switch v := val.(type) {
	case float64:
		return v, nil
	case string:
		if v == "" {
			return 0, nil
		}
		f, err := strconv.ParseFloat(v, 64)
		if err != nil {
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
	Deleted               int              `json:"deleted"`
	RefSubjectTypeID      int64            `json:"refSubjectTypeId"`
	RefContractTypeID     int64            `json:"refContractTypeId"`
	CustomerLegalAddress  string           `json:"customerLegalAddress"`
	SupplierLegalAddress  string           `json:"supplierLegalAddress"`
	TrdBuyID              int64            `json:"trdBuyId"`
	TrdBuyNumberAnno      string           `json:"trdBuyNumberAnno"`
	SignDate              string           `json:"signDate"`
	EcEndDate             string           `json:"ecEndDate"`
	PlanExecDate          string           `json:"planExecDate"`
	FaktExecDate          string           `json:"faktExecDate"`
	ContractEndDate       string           `json:"contractEndDate"`
	RefContractCancelID   int64            `json:"refContractCancelId"`
	RefCurrencyCode       string           `json:"refCurrencyCode"`
	ExchangeRate          float64          `json:"exchangeRate"`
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
	RefContractStatus     Reference        `json:"RefContractStatus"`
	RefContractCancel     Reference        `json:"RefContractCancel"`
}

func (c *Contract) assignFromJSON(aux contractJSON, contractSum, faktSum float64) {
	*c = Contract{
		ID:                      aux.ID,
		ContractSum:             contractSum,
		FaktSum:                 faktSum,
		RootID:                  aux.RootID,
		ParentID:                aux.ParentID,
		RefContractYearTypeID:   aux.RefContractYearTypeID,
		CustomerBIN:             aux.CustomerBIN,
		SupplierBIN:             aux.SupplierBIN,
		CrDate:                  aux.CrDate,
		LastUpdateDate:          aux.LastUpdateDate,
		FinYear:                 aux.FinYear,
		RefContractStatusID:     aux.RefContractStatusID,
		Deleted:                 aux.Deleted,
		RefSubjectTypeID:        aux.RefSubjectTypeID,
		RefContractTypeID:       aux.RefContractTypeID,
		CustomerLegalAddress:    aux.CustomerLegalAddress,
		SupplierLegalAddress:    aux.SupplierLegalAddress,
		TrdBuyID:                aux.TrdBuyID,
		TrdBuyNumberAnno:        aux.TrdBuyNumberAnno,
		SignDate:                aux.SignDate,
		EcEndDate:               aux.EcEndDate,
		PlanExecDate:            aux.PlanExecDate,
		FaktExecDate:            aux.FaktExecDate,
		ContractEndDate:         aux.ContractEndDate,
		RefContractCancelID:     aux.RefContractCancelID,
		RefCurrencyCode:         aux.RefCurrencyCode,
		ExchangeRate:            aux.ExchangeRate,
		Supplier:                aux.Supplier,
		Customer:                aux.Customer,
		Acts:                    aux.Acts,
		ContractNumberSys:       aux.ContractNumberSys,
		ContractPayments:        aux.ContractPayments,
		RegionID:                aux.RegionID,
		FaktTradeMethods:        aux.FaktTradeMethods,
		FaktTradeName:           firstNonEmpty(aux.FaktTradeName, aux.FaktTradeMethods.NameRu),
		FaktTradeNameKk:         firstNonEmpty(aux.FaktTradeNameKk, aux.FaktTradeMethods.NameKk),
		ContractUnits:           aux.ContractUnits,
		TrdBuy:                  aux.TrdBuy,
		RefContractStatus:       aux.RefContractStatus,
		RefContractCancel:       aux.RefContractCancel,
		RefContractStatusName:   aux.RefContractStatus.NameRu,
		RefContractStatusNameKk: aux.RefContractStatus.NameKk,
		RefContractCancelName:   aux.RefContractCancel.NameRu,
		RefContractCancelNameKk: aux.RefContractCancel.NameKk,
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

// ValidateInvariants validates contract model invariants before persistence or usage.
func (c *Contract) ValidateInvariants() error {
	const op = "contract.Contract.ValidateInvariants"

	badRequest := func(reason apperror.Reason) error {
		return apperror.BadRequest(fmt.Errorf("%s: %s", op, reason), reason)
	}

	// Validate contract sum is not negative
	if c.ContractSum < 0 {
		return badRequest(apperror.ReasonContractSumNegative)
	}

	// Validate fakt sum is not negative
	if c.FaktSum < 0 {
		return badRequest(apperror.ReasonActualSumNegative)
	}

	// Validate ID is not negative
	if c.ID < 0 {
		return badRequest(apperror.ReasonContractIDNegative)
	}

	// Validate RootID is not negative
	if c.RootID < 0 {
		return badRequest(apperror.ReasonRootContractIDNegative)
	}

	// Validate ParentID is not negative
	if c.ParentID < 0 {
		return badRequest(apperror.ReasonParentContractIDNegative)
	}

	// Validate RefContractYearTypeID is positive
	if c.RefContractYearTypeID <= 0 {
		return badRequest(apperror.ReasonContractYearTypeIDNotPositive)
	}

	// Validate CustomerBIN is not blank
	if c.CustomerBIN == "" {
		return badRequest(apperror.ReasonCustomerBINRequired)
	}

	// Validate SupplierBIN is not blank
	if c.SupplierBIN == "" {
		return badRequest(apperror.ReasonSupplierBINRequired)
	}

	// Validate CrDate is not blank
	if c.CrDate == "" {
		return badRequest(apperror.ReasonCreatedAtRequired)
	}

	// Validate FinYear is positive and within range
	if c.FinYear <= 0 {
		return badRequest(apperror.ReasonFinancialYearNotPositive)
	}
	if c.FinYear < MinFinYear || c.FinYear > time.Now().Year() {
		return badRequest(apperror.ReasonFinancialYearOutOfRange)
	}

	// Validate RefContractStatusID is positive
	if c.RefContractStatusID <= 0 {
		return badRequest(apperror.ReasonContractStatusIDNotPositive)
	}

	// Validate RefSubjectTypeID is positive
	if c.RefSubjectTypeID <= 0 {
		return badRequest(apperror.ReasonSubjectTypeIDNotPositive)
	}

	// Validate RefContractTypeID is positive
	if c.RefContractTypeID <= 0 {
		return badRequest(apperror.ReasonContractTypeIDNotPositive)
	}

	// Validate region
	reg := region.FromInt32(c.RegionID)
	if !reg.IsValid() {
		return badRequest(apperror.ReasonInvalidRegion)
	}

	return nil
}
