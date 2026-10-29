package contract

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	postgresretry "github.com/QaraLabs/adalqarau/src/backend/internal/tools/retry/postgres"
	"github.com/jackc/pgx/v5"
)

var errInvalidBatchSize = errors.New("batch size must be positive")

// Save stores contracts with their children and returns them as stored: one
// snapshot per contract (the newest of the input), with the region and
// company BINs resolved. Callers that forward contracts elsewhere use the
// returned slice so every store holds the same values.
func (r *Repository) Save(
	ctx context.Context,
	contracts []contract.Contract,
	batchSize int,
) ([]contract.Contract, error) {
	if batchSize <= 0 {
		return nil, fmt.Errorf("save contracts: %w (got %d)", errInvalidBatchSize, batchSize)
	}

	if err := r.markIngestion(ctx); err != nil {
		return nil, fmt.Errorf("save contracts: %w", err)
	}
	enrichedContracts := r.enrichRegionData(ctx, contracts)
	stored := newestContractSnapshots(r.updateBins(enrichedContracts))
	if err := r.saveContractsBatches(ctx, stored, batchSize); err != nil {
		return nil, fmt.Errorf("save contracts: %w", err)
	}
	if err := r.markIngestion(ctx); err != nil {
		return nil, fmt.Errorf("save contracts: %w", err)
	}
	return stored, nil
}

func (r *Repository) saveContractsBatches(
	ctx context.Context,
	contracts []contract.Contract,
	batchSize int,
) error {
	totalContracts := len(contracts)

	for start := 0; start < totalContracts; start += batchSize {
		end := totalContracts
		if batchSize < totalContracts-start {
			end = start + batchSize
		}

		if err := r.saveContractBatch(ctx, contracts[start:end]); err != nil {
			return err
		}
	}

	return nil
}

func (r *Repository) saveContractBatch(ctx context.Context, contractBatch []contract.Contract) error {
	if r.txSource == nil || r.queries == nil || r.queriesForTx == nil {
		return fmt.Errorf("contract service database is not configured")
	}

	settersForTx := func(tx pgx.Tx) postgresretry.TransactionQueries {
		return r.queriesForTx(tx)
	}
	return postgresretry.RetryTransaction(ctx, r.txSource, settersForTx, func(tx pgx.Tx) error {
		queries := r.queriesForTx(tx)
		accepted, err := upsertContractsJSON(ctx, queries, contractBatch)
		if err != nil {
			return fmt.Errorf("insert contracts batch: %w", err)
		}
		if len(accepted) == 0 {
			return nil
		}

		if err = r.saveContractDetailsBatchTx(ctx, queries, accepted); err != nil {
			return err
		}

		companies := make([]company.Company, 0, len(accepted)*2)
		for _, contractEl := range accepted {
			companies = append(companies, contractEl.Customer, contractEl.Supplier)
		}

		if err = upsertCompaniesJSON(ctx, queries, companies); err != nil {
			return fmt.Errorf("insert companies: %w", err)
		}

		return nil
	})
}

func (r *Repository) saveContractDetailsBatchTx(
	ctx context.Context,
	queries Queries,
	contracts []contract.Contract,
) error {
	if err := reconcileActsJSON(ctx, queries, contracts); err != nil {
		return fmt.Errorf("reconcile acts: %w", err)
	}

	if err := reconcileContractPaymentsJSON(ctx, queries, contracts); err != nil {
		return fmt.Errorf("reconcile payments: %w", err)
	}

	if err := reconcileContractPlansJSON(ctx, queries, contracts); err != nil {
		return fmt.Errorf("reconcile plans: %w", err)
	}

	return nil
}

func (r *Repository) enrichRegionData(
	ctx context.Context,
	contracts []contract.Contract,
) []contract.Contract {
	regionMap := r.buildRegionMap(ctx)
	if regionMap == nil {
		return contracts
	}

	for i, c := range contracts {
		contracts[i].RegionID = r.determineRegionID(c.CustomerLegalAddress, regionMap)
	}

	return contracts
}

func (r *Repository) buildRegionMap(ctx context.Context) map[string]int32 {
	if r.queries == nil {
		return nil
	}

	rows, err := r.queries.ListRegions(ctx)
	if err != nil {
		logger.Warn(ctx, "Failed to fetch regions", logger.WithError(err))
		return nil
	}

	regions := make([]regionAliasSet, 0, len(rows))
	for _, row := range rows {
		regions = append(regions, regionAliasSet{
			regionID: row.RegionID,
			aliases:  row.Values,
		})
	}

	return r.buildSaveContractRegionMap(regions)
}

func (r *Repository) determineRegionID(address string, regionMap map[string]int32) int32 {
	normalizedAddress := normalizeRegionAlias(address)
	if normalizedAddress == "" {
		return 0
	}

	for _, part := range splitAddressParts(address) {
		if regionID, exists := regionMap[part]; exists {
			return regionID
		}
	}

	if isNumeric(normalizedAddress) {
		if regionID, exists := regionMap[normalizedAddress]; exists {
			return regionID
		}
		return 0
	}

	return findRegionIDInAddress(normalizedAddress, regionMap)
}

func isNumeric(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func (r *Repository) updateBins(contracts []contract.Contract) []contract.Contract {
	for i := range contracts {
		contracts[i].Customer.BIN = resolveBIN(
			strings.TrimSpace(contracts[i].Customer.BIN),
			strings.TrimSpace(contracts[i].CustomerBIN),
			strings.TrimSpace(contracts[i].Customer.IIN),
			strings.TrimSpace(contracts[i].Customer.INN),
			strings.TrimSpace(contracts[i].Customer.UNP),
		)

		contracts[i].Supplier.BIN = resolveBIN(
			strings.TrimSpace(contracts[i].Supplier.BIN),
			strings.TrimSpace(contracts[i].SupplierBIN),
			strings.TrimSpace(contracts[i].Supplier.IIN),
			strings.TrimSpace(contracts[i].Supplier.INN),
			strings.TrimSpace(contracts[i].Supplier.UNP),
		)
	}
	return contracts
}

func resolveBIN(bin, binFallback, iin, inn, unp string) string {
	if bin != "" {
		return bin
	}
	if binFallback != "" {
		return binFallback
	}
	if iin == "" {
		if inn == "" {
			inn = unp
		}
		iin = inn
	}
	return iin
}

type contractJSONRow struct {
	ID                      int64   `json:"id"`
	ContractSum             float64 `json:"contract_sum"`
	FaktSum                 float64 `json:"fakt_sum"`
	RootID                  int64   `json:"root_id"`
	ParentID                int64   `json:"parent_id"`
	CustomerBIN             string  `json:"customer_bin"`
	SupplierBIN             string  `json:"supplier_bin"`
	CrDate                  string  `json:"crdate"`
	LastUpdateDate          string  `json:"last_update_date"`
	FinYear                 int     `json:"fin_year"`
	RefContractYearTypeID   int64   `json:"ref_contract_year_type_id"`
	RefContractStatusID     int64   `json:"ref_contract_status_id"`
	Deleted                 int     `json:"deleted"`
	RefSubjectTypeID        int64   `json:"ref_subject_type_id"`
	RefContractTypeID       int64   `json:"ref_contract_type_id"`
	Organizer               bool    `json:"organizer"`
	ContractNumberSys       string  `json:"contract_number_sys"`
	SupplierLegalAddress    string  `json:"supplier_legal_address"`
	CustomerLegalAddress    string  `json:"customer_legal_address"`
	RegionID                int32   `json:"region_id"`
	FaktTradeName           string  `json:"fakt_trade_name"`
	FaktTradeNameKk         string  `json:"fakt_trade_name_kk"`
	TrdBuyID                int64   `json:"trd_buy_id"`
	TrdBuyNumberAnno        string  `json:"trd_buy_number_anno"`
	SignDate                string  `json:"sign_date"`
	EcEndDate               string  `json:"ec_end_date"`
	PlanExecDate            string  `json:"plan_exec_date"`
	FaktExecDate            string  `json:"fakt_exec_date"`
	ContractEndDate         string  `json:"contract_end_date"`
	RefContractCancelID     int64   `json:"ref_contract_cancel_id"`
	RefCurrencyCode         string  `json:"ref_currency_code"`
	ExchangeRate            float64 `json:"exchange_rate"`
	RefContractStatusName   string  `json:"ref_contract_status_name"`
	RefContractStatusNameKk string  `json:"ref_contract_status_name_kk"`
	RefContractCancelName   string  `json:"ref_contract_cancel_name"`
	RefContractCancelNameKk string  `json:"ref_contract_cancel_name_kk"`
}

type companyJSONRow struct {
	PID                 int64  `json:"pid"`
	BIN                 string `json:"bin"`
	NameRu              string `json:"name_ru"`
	FullNameRu          string `json:"full_name_ru"`
	NameKk              string `json:"name_kk"`
	FullNameKk          string `json:"full_name_kk"`
	Email               string `json:"email"`
	Phone               string `json:"phone"`
	Website             string `json:"website"`
	CountryCode         string `json:"country_code"`
	Qvazi               int    `json:"qvazi"`
	Customer            int    `json:"customer"`
	Organizer           int    `json:"organizer"`
	MarkNationalCompany int    `json:"mark_national_company"`
	Year                int    `json:"year"`
	Supplier            int    `json:"supplier"`
	TypeSupplier        string `json:"type_supplier"`
}

type actJSONRow struct {
	ID            int64   `json:"id"`
	ContractID    int64   `json:"contract_id"`
	AktDate       string  `json:"akt_date"`
	NumberAct     string  `json:"number_act"`
	ApproveDate   string  `json:"approve_date"`
	RevokeDate    string  `json:"revoke_date"`
	CreateDateAct string  `json:"create_date_act"`
	StatusID      int64   `json:"status_id"`
	StatusNameRu  string  `json:"status_name_ru"`
	StatusNameKk  string  `json:"status_name_kk"`
	IsDeleted     int     `json:"is_deleted"`
	DayOverdue    int     `json:"day_overdue"`
	SumAvans      float64 `json:"sum_avans"`
	SumBeginning  float64 `json:"sum_beginning"`
	SumFine       float64 `json:"sum_fine"`
	SumPreviously float64 `json:"sum_previously"`
	TypeAct       string  `json:"type_act"`
}

type paymentJSONRow struct {
	ID         int64   `json:"id"`
	ContractID int64   `json:"contract_id"`
	ActID      int64   `json:"act_id"`
	CreateDate string  `json:"create_date"`
	PayDate    string  `json:"pay_date"`
	PaySum     float64 `json:"pay_sum"`
	Currency   string  `json:"currency"`
	Rate       float64 `json:"rate"`
}

type planJSONRow struct {
	ID                       int64   `json:"id"`
	ContractID               int64   `json:"contract_id"`
	RootrecordID             int64   `json:"rootrecord_id"`
	RefTradeMethodsID        int64   `json:"ref_trade_methods_id"`
	RefUnitsCode             string  `json:"ref_units_code"`
	CodeGu                   string  `json:"code_gu"`
	Count                    float64 `json:"count"`
	Price                    float64 `json:"price"`
	Amount                   float64 `json:"amount"`
	RefMonthsID              int64   `json:"ref_months_id"`
	RefPlnPointStatusID      int64   `json:"ref_pln_point_status_id"`
	RefSubjectTypeID         int64   `json:"ref_subject_type_id"`
	RefEnstruCode            string  `json:"ref_enstru_code"`
	RefEnstruID              int64   `json:"ref_enstru_id"`
	DateCreate               string  `json:"date_create"`
	Timestamp                string  `json:"timestamp"`
	RefPointTypeID           int64   `json:"ref_point_type_id"`
	DescRu                   string  `json:"desc_ru"`
	ExtraDescRu              string  `json:"extra_desc_ru"`
	DescKk                   string  `json:"desc_kk"`
	ExtraDescKk              string  `json:"extra_desc_kk"`
	Sum1                     float64 `json:"sum1"`
	SupplyDateRu             string  `json:"supply_date_ru"`
	Prepayment               float64 `json:"prepayment"`
	RefJustificationID       int64   `json:"ref_justification_id"`
	RefAmendmentAgreemTypeID int64   `json:"ref_amendment_agreem_type_id"`
	CreatedinActID           int64   `json:"createdin_act_id"`
	IsActive                 int     `json:"is_active"`
	ActiveActID              int64   `json:"active_act_id"`
	IsDeleted                int     `json:"is_deleted"`
	PlnPointYear             int     `json:"pln_point_year"`
	RefAmendmAgreemJustifID  int64   `json:"ref_amendm_agreem_justif_id"`
}

func upsertContractsJSON(
	ctx context.Context,
	queries Queries,
	contracts []contract.Contract,
) ([]contract.Contract, error) {
	rows := make([]contractJSONRow, 0, len(contracts))
	for _, c := range contracts {
		rows = append(rows, contractJSONRow{
			ID:                      c.ID,
			ContractSum:             c.ContractSum,
			FaktSum:                 c.FaktSum,
			RootID:                  c.RootID,
			ParentID:                c.ParentID,
			CustomerBIN:             c.CustomerBIN,
			SupplierBIN:             c.SupplierBIN,
			CrDate:                  contract.NormalizeOWSTime(c.CrDate),
			LastUpdateDate:          contract.NormalizeOWSTime(c.LastUpdateDate),
			FinYear:                 c.FinYear,
			RefContractYearTypeID:   c.RefContractYearTypeID,
			RefContractStatusID:     c.RefContractStatusID,
			Deleted:                 c.Deleted,
			RefSubjectTypeID:        c.RefSubjectTypeID,
			RefContractTypeID:       c.RefContractTypeID,
			Organizer:               c.Supplier.Organizer == 1,
			ContractNumberSys:       c.ContractNumberSys,
			SupplierLegalAddress:    c.SupplierLegalAddress,
			CustomerLegalAddress:    c.CustomerLegalAddress,
			RegionID:                c.RegionID,
			FaktTradeName:           c.FaktTradeName,
			FaktTradeNameKk:         c.FaktTradeNameKk,
			TrdBuyID:                c.TrdBuyID,
			TrdBuyNumberAnno:        c.TrdBuyNumberAnno,
			SignDate:                contract.NormalizeOWSTime(c.SignDate),
			EcEndDate:               contract.NormalizeOWSTime(c.EcEndDate),
			PlanExecDate:            contract.NormalizeOWSTime(c.PlanExecDate),
			FaktExecDate:            contract.NormalizeOWSTime(c.FaktExecDate),
			ContractEndDate:         contract.NormalizeOWSTime(c.ContractEndDate),
			RefContractCancelID:     c.RefContractCancelID,
			RefCurrencyCode:         c.RefCurrencyCode,
			ExchangeRate:            c.ExchangeRate,
			RefContractStatusName:   c.RefContractStatusName,
			RefContractStatusNameKk: c.RefContractStatusNameKk,
			RefContractCancelName:   c.RefContractCancelName,
			RefContractCancelNameKk: c.RefContractCancelNameKk,
		})
	}

	payload, err := json.Marshal(rows)
	if err != nil {
		return nil, fmt.Errorf("marshal contracts: %w", err)
	}
	if err = queries.UpsertContractsFromJSON(ctx, string(payload)); err != nil {
		return nil, err
	}
	// The upsert holds each parent row lock, including differential no-ops.
	// Read again to see concurrent inserts that committed while the upsert waited.
	ids, err := queries.ListAcceptedContractSnapshotIDs(ctx, string(payload))
	if err != nil {
		return nil, fmt.Errorf("select accepted snapshots: %w", err)
	}
	acceptedIDs := make(map[int64]bool, len(ids))
	for _, id := range ids {
		acceptedIDs[id] = true
	}
	accepted := make([]contract.Contract, 0, len(ids))
	for _, c := range contracts {
		if acceptedIDs[c.ID] {
			accepted = append(accepted, c)
		}
	}
	return accepted, nil
}

func upsertCompaniesJSON(
	ctx context.Context,
	queries Queries,
	companies []company.Company,
) error {
	uniqueCompanies := uniqueCompaniesByPID(companies)
	rows := make([]companyJSONRow, 0, len(uniqueCompanies))
	for _, c := range uniqueCompanies {
		rows = append(rows, companyJSONRow{
			PID:                 c.PID,
			BIN:                 c.BIN,
			NameRu:              c.NameRu,
			FullNameRu:          c.FullNameRu,
			NameKk:              c.NameKk,
			FullNameKk:          c.FullNameKk,
			Email:               c.Email,
			Phone:               c.Phone,
			Website:             c.Website,
			CountryCode:         c.CountryCode,
			Qvazi:               c.Qvazi,
			Customer:            c.Customer,
			Organizer:           c.Organizer,
			MarkNationalCompany: c.MarkNationalCompany,
			Year:                c.Year,
			Supplier:            c.Supplier,
			TypeSupplier:        strconv.Itoa(c.TypeSupplier),
		})
	}

	payload, err := json.Marshal(rows)
	if err != nil {
		return fmt.Errorf("marshal companies: %w", err)
	}
	return queries.UpsertCompaniesFromJSON(ctx, string(payload))
}

func reconcileActsJSON(
	ctx context.Context,
	queries Queries,
	contracts []contract.Contract,
) error {
	rows := make([]actJSONRow, 0)
	for _, c := range contracts {
		if c.Deleted != 0 {
			continue
		}
		for _, act := range c.Acts {
			rows = append(rows, actJSONRow{
				ID:         act.ID,
				ContractID: c.ID,
				AktDate:    contract.NormalizeOWSTime(act.AktDate), NumberAct: act.NumberAct,
				ApproveDate: contract.NormalizeOWSTime(act.ApproveDate), RevokeDate: contract.NormalizeOWSTime(act.RevokeDate),
				CreateDateAct: contract.NormalizeOWSTime(act.CreateDateAct), StatusID: act.StatusID,
				StatusNameRu: act.StatusNameRu, StatusNameKk: act.StatusNameKk,
				IsDeleted: act.IsDeleted, DayOverdue: act.DayOverdue,
				SumAvans: act.SumAvans, SumBeginning: act.SumBeginning,
				SumFine: act.SumFine, SumPreviously: act.SumPreviously,
				TypeAct: strconv.Itoa(int(act.TypeAct)),
			})
		}
	}

	payload, err := json.Marshal(rows)
	if err != nil {
		return fmt.Errorf("marshal acts: %w", err)
	}
	if err = queries.DeleteActsByContractIDs(ctx, contractIDs(contracts)); err != nil {
		return err
	}
	return queries.InsertActsFromJSON(ctx, string(payload))
}

func reconcileContractPaymentsJSON(
	ctx context.Context,
	queries Queries,
	contracts []contract.Contract,
) error {
	payments := collectUniqueContractPayments(contracts)
	rows := make([]paymentJSONRow, 0, len(payments))
	for _, payment := range payments {
		rows = append(rows, paymentJSONRow{
			ID: payment.id, ContractID: payment.contractID, ActID: payment.actID,
			CreateDate: contract.NormalizeOWSTime(payment.createDate), PayDate: payment.payDate,
			PaySum: payment.paySum, Currency: payment.currency, Rate: payment.rate,
		})
	}

	payload, err := json.Marshal(rows)
	if err != nil {
		return fmt.Errorf("marshal payments: %w", err)
	}
	if err = queries.DeleteContractPaymentsByContractIDs(ctx, contractIDs(contracts)); err != nil {
		return err
	}
	return queries.InsertContractPaymentsFromJSON(ctx, string(payload))
}

func reconcileContractPlansJSON(
	ctx context.Context,
	queries Queries,
	contracts []contract.Contract,
) error {
	rows := make([]planJSONRow, 0)
	for _, c := range contracts {
		if c.Deleted != 0 {
			continue
		}
		for _, unit := range c.ContractUnits {
			if unit.Plans == nil {
				continue
			}
			plan := *unit.Plans
			plan.Sanitize()
			rows = append(rows, planJSONRow{
				ID:                       plan.ID,
				ContractID:               c.ID,
				RootrecordID:             plan.RootrecordID,
				RefTradeMethodsID:        plan.RefTradeMethodsID,
				RefUnitsCode:             plan.RefUnitsCode,
				CodeGu:                   plan.CodeGu,
				Count:                    plan.Count,
				Price:                    plan.Price,
				Amount:                   plan.Amount,
				RefMonthsID:              plan.RefMonthsID,
				RefPlnPointStatusID:      plan.RefPlnPointStatusID,
				RefSubjectTypeID:         plan.RefSubjectTypeID,
				RefEnstruCode:            plan.RefEnstruCode,
				RefEnstruID:              plan.RefEnstruID,
				DateCreate:               plan.DateCreate,
				Timestamp:                plan.Timestamp,
				RefPointTypeID:           plan.RefPointTypeID,
				DescRu:                   plan.DescRu,
				ExtraDescRu:              plan.ExtraDescRu,
				DescKk:                   plan.DescKk,
				ExtraDescKk:              plan.ExtraDescKk,
				Sum1:                     plan.Sum1,
				SupplyDateRu:             plan.SupplyDateRu,
				Prepayment:               plan.Prepayment,
				RefJustificationID:       plan.RefJustificationID,
				RefAmendmentAgreemTypeID: plan.RefAmendmentAgreemTypeID,
				CreatedinActID:           plan.CreatedinActID,
				IsActive:                 plan.IsActive,
				ActiveActID:              plan.ActiveActID,
				IsDeleted:                plan.IsDeleted,
				PlnPointYear:             plan.PlnPointYear,
				RefAmendmAgreemJustifID:  plan.RefAmendmAgreemJustifID,
			})
		}
	}
	payload, err := json.Marshal(rows)
	if err != nil {
		return fmt.Errorf("marshal plans: %w", err)
	}
	args := db.DeleteStaleContractPlansFromJSONParams{
		ContractIds: contractIDs(contracts), Plans: string(payload),
	}
	if err = queries.DeleteStaleContractPlansFromJSON(ctx, args); err != nil {
		return err
	}
	return queries.UpsertContractPlansFromJSON(ctx, string(payload))
}

func contractIDs(contracts []contract.Contract) []int64 {
	ids := make([]int64, len(contracts))
	for i := range contracts {
		ids[i] = contracts[i].ID
	}
	return ids
}

func uniqueCompaniesByPID(companies []company.Company) []company.Company {
	if len(companies) == 0 {
		return nil
	}

	unique := make(map[int64]company.Company, len(companies))
	for _, c := range companies {
		if c.PID == 0 {
			continue
		}
		unique[c.PID] = c
	}
	if len(unique) == 0 {
		return nil
	}

	pids := make([]int64, 0, len(unique))
	for pid := range unique {
		pids = append(pids, pid)
	}
	slices.Sort(pids)

	result := make([]company.Company, 0, len(unique))
	for _, pid := range pids {
		result = append(result, unique[pid])
	}
	return result
}

type contractPaymentRow struct {
	id         int64
	contractID int64
	actID      int64
	createDate string
	payDate    string
	paySum     float64
	currency   string
	rate       float64
}

type contractPaymentKey struct {
	contractID int64
	id         int64
	payDate    string
}

func collectUniqueContractPayments(contracts []contract.Contract) []contractPaymentRow {
	payments := make([]contractPaymentRow, 0)
	indexByKey := make(map[contractPaymentKey]int)

	for _, contractEl := range contracts {
		if contractEl.Deleted != 0 {
			continue
		}
		for _, payment := range contractEl.ContractPayments {
			payDate := contract.NormalizeOWSTime(payment.PayDate)
			if payDate == "" || payment.PaySum == 0 {
				continue
			}

			key := contractPaymentKey{
				contractID: contractEl.ID,
				id:         payment.ID,
			}
			if payment.ID == 0 {
				key.payDate = normalizedPaymentDateKey(payDate)
			}
			row := contractPaymentRow{
				id:         payment.ID,
				contractID: contractEl.ID,
				actID:      payment.ActID,
				createDate: payment.CreateDate,
				payDate:    payDate,
				paySum:     payment.PaySum,
				currency:   payment.Currency,
				rate:       payment.Rate,
			}
			if index, ok := indexByKey[key]; ok {
				payments[index] = row
				continue
			}

			indexByKey[key] = len(payments)
			payments = append(payments, row)
		}
	}

	if len(payments) == 0 {
		return nil
	}
	return payments
}

func normalizedPaymentDateKey(payDate string) string {
	parsedAt, ok := contract.ParseOWSTime(payDate)
	if !ok {
		return ""
	}
	return parsedAt.Format("2006-01-02 15:04:05")
}

// newestContractSnapshots keeps the newest whole snapshot per ID before batching.
// Valid source dates outrank missing/invalid dates; equal versions use the last
// response so nested evidence can refresh without a parent timestamp change.
func newestContractSnapshots(contracts []contract.Contract) []contract.Contract {
	unique := make(map[int64]contract.Contract, len(contracts))
	for _, c := range contracts {
		previous, exists := unique[c.ID]
		previousTime, previousValid := contract.ParseOWSTime(previous.LastUpdateDate)
		incomingTime, incomingValid := contract.ParseOWSTime(c.LastUpdateDate)
		if !exists || !previousValid || (incomingValid && !incomingTime.Before(previousTime)) {
			unique[c.ID] = c
		}
	}
	ids := make([]int64, 0, len(unique))
	for id := range unique {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	result := make([]contract.Contract, 0, len(unique))
	for _, id := range ids {
		result = append(result, unique[id])
	}
	return result
}

// markIngestion records that analysis inputs changed. Every write is bracketed
// by two marks, each committed on its own. The mark after the write is the one
// a nightly step relies on: a step that fingerprinted its inputs while the
// write was still open sees a different generation the next night. The mark
// before the write covers a process that dies between the write and that mark.
func (r *Repository) markIngestion(ctx context.Context) error {
	if err := r.queries.BumpIngestionGeneration(ctx); err != nil {
		return fmt.Errorf("mark ingestion: %w", err)
	}
	return nil
}
