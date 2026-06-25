package contract

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	postgresretry "github.com/QaraLabs/adalqarau/src/backend/internal/tools/retry/postgres"
	"github.com/jackc/pgx/v5"
)

func (s *Service) SaveContracts(
	ctx context.Context,
	cfg config.Config,
	contracts []contract.Contract,
) error {
	const op = "contract.Service.SaveContracts"

	businessCfg, err := s.configRepo.GetBusinessConfig(ctx)
	if err != nil {
		businessCfg = serviceconfig.DefaultBusinessConfig()
	}

	filteredContracts := s.filterContracts(contracts)
	enrichedContracts := s.enrichRegionData(ctx, filteredContracts)
	updatedContracts := s.updateBins(enrichedContracts)

	if saveErr := s.saveContractsBatches(
		ctx,
		updatedContracts,
		businessCfg.SaveContractsBatchSize,
	); saveErr != nil {
		return fmt.Errorf("%s: %w", op, saveErr)
	}

	return nil
}

func (s *Service) filterContracts(contracts []contract.Contract) []contract.Contract {
	var filteredContracts []contract.Contract
	for _, c := range contracts {
		if s.shouldIncludeContract(c) {
			filteredContracts = append(filteredContracts, c)
		}
	}
	return filteredContracts
}

func (s *Service) shouldIncludeContract(contract contract.Contract) bool {
	// Only filter by valid supplier (not national company, not qvazi, not organizer).
	// Sum threshold is now applied at indicator level, not at collection level.
	return contract.Supplier.MarkNationalCompany == 0 &&
		contract.Supplier.Qvazi == 0 &&
		contract.Supplier.Organizer == 0
}

func (s *Service) saveContractsBatches(
	ctx context.Context,
	contracts []contract.Contract,
	batchSize int,
) error {
	totalContracts := len(contracts)

	for start := 0; start < totalContracts; start += batchSize {
		end := start + batchSize
		if end > totalContracts {
			end = totalContracts
		}

		if err := s.saveContractBatch(ctx, contracts[start:end]); err != nil {
			return err
		}
	}

	return nil
}

func (s *Service) saveContractBatch(ctx context.Context, contractBatch []contract.Contract) error {
	if s.pool == nil || s.queries == nil {
		return fmt.Errorf("contract service database is not configured")
	}

	return postgresretry.RetryTransaction(ctx, s.pool, func(tx pgx.Tx) error {
		queries := s.queries.WithTx(tx)
		if err := upsertContractsJSON(ctx, queries, contractBatch); err != nil {
			return fmt.Errorf("insert contracts batch: %w", err)
		}

		if err := s.saveContractDetailsBatchTx(ctx, queries, contractBatch); err != nil {
			return err
		}

		companies := make([]company.Company, 0, len(contractBatch)*2)
		for _, contractEl := range contractBatch {
			companies = append(companies, contractEl.Customer, contractEl.Supplier)
		}

		if err := upsertCompaniesJSON(ctx, queries, companies); err != nil {
			return fmt.Errorf("insert companies: %w", err)
		}

		if err := enqueueIndicatorRecomputeTasks(ctx, queries, contractBatch); err != nil {
			return fmt.Errorf("enqueue indicator recompute tasks: %w", err)
		}

		return nil
	})
}

func (s *Service) saveContractDetailsBatchTx(
	ctx context.Context,
	queries *db.Queries,
	contracts []contract.Contract,
) error {
	if hasContractActs(contracts) {
		if err := upsertActsJSON(ctx, queries, contracts); err != nil {
			return fmt.Errorf("insert acts: %w", err)
		}
	}

	if hasContractPayments(contracts) {
		if err := upsertContractPaymentsJSON(ctx, queries, contracts); err != nil {
			return fmt.Errorf("insert payments: %w", err)
		}
	}

	if hasContractPlans(contracts) {
		if err := upsertContractPlansJSON(ctx, queries, contracts); err != nil {
			return fmt.Errorf("insert plans: %w", err)
		}
	}

	return nil
}

func hasContractActs(contracts []contract.Contract) bool {
	for _, contractEl := range contracts {
		if len(contractEl.Acts) > 0 {
			return true
		}
	}
	return false
}

func hasContractPayments(contracts []contract.Contract) bool {
	for _, contractEl := range contracts {
		if len(contractEl.ContractPayments) > 0 {
			return true
		}
	}
	return false
}

func hasContractPlans(contracts []contract.Contract) bool {
	for _, contractEl := range contracts {
		for _, unit := range contractEl.ContractUnits {
			if unit.Plans != nil {
				return true
			}
		}
	}
	return false
}

func (s *Service) enrichRegionData(
	ctx context.Context,
	contracts []contract.Contract,
) []contract.Contract {
	regionMap := s.buildRegionMap(ctx)
	if regionMap == nil {
		return contracts
	}

	for i, c := range contracts {
		contracts[i].RegionID = s.determineRegionID(c.CustomerLegalAddress, regionMap)
	}

	return contracts
}

func (s *Service) buildRegionMap(ctx context.Context) map[string]int32 {
	if s.queries == nil {
		return nil
	}

	rows, err := s.queries.ListRegions(ctx)
	if err != nil {
		logger.Warn(ctx, "Failed to fetch regions", logger.WithError(err))
		return nil
	}

	regions := make([]common.Region, 0, len(rows))
	for _, row := range rows {
		regions = append(regions, common.Region{
			RegionID: row.RegionID,
			Values:   row.Values,
		})
	}

	return s.buildSaveContractRegionMap(regions)
}

func (s *Service) determineRegionID(address string, regionMap map[string]int32) int32 {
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

func (s *Service) updateBins(contracts []contract.Contract) []contract.Contract {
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
	ID                    int64   `json:"id"`
	ContractSum           float64 `json:"contract_sum"`
	FaktSum               float64 `json:"fakt_sum"`
	RootID                int64   `json:"root_id"`
	ParentID              int64   `json:"parent_id"`
	CustomerBIN           string  `json:"customer_bin"`
	SupplierBIN           string  `json:"supplier_bin"`
	CrDate                string  `json:"crdate"`
	LastUpdateDate        string  `json:"last_update_date"`
	FinYear               int     `json:"fin_year"`
	RefContractYearTypeID int64   `json:"ref_contract_year_type_id"`
	RefContractStatusID   int64   `json:"ref_contract_status_id"`
	RefSubjectTypeID      int64   `json:"ref_subject_type_id"`
	RefContractTypeID     int64   `json:"ref_contract_type_id"`
	Organizer             bool    `json:"organizer"`
	ContractNumberSys     string  `json:"contract_number_sys"`
	SupplierLegalAddress  string  `json:"supplier_legal_address"`
	CustomerLegalAddress  string  `json:"customer_legal_address"`
	RegionID              int32   `json:"region_id"`
	FaktTradeName         string  `json:"fakt_trade_name"`
	FaktTradeNameKk       string  `json:"fakt_trade_name_kk"`
	TrdBuyID              int64   `json:"trd_buy_id"`
	TrdBuyNumberAnno      string  `json:"trd_buy_number_anno"`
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
	ContractID int64  `json:"contract_id"`
	TypeAct    string `json:"type_act"`
}

type paymentJSONRow struct {
	ContractID int64   `json:"contract_id"`
	PayDate    string  `json:"pay_date"`
	PaySum     float64 `json:"pay_sum"`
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
	queries *db.Queries,
	contracts []contract.Contract,
) error {
	rows := make([]contractJSONRow, 0, len(contracts))
	for _, c := range contracts {
		rows = append(rows, contractJSONRow{
			ID:                    c.ID,
			ContractSum:           c.ContractSum,
			FaktSum:               c.FaktSum,
			RootID:                c.RootID,
			ParentID:              c.ParentID,
			CustomerBIN:           c.CustomerBIN,
			SupplierBIN:           c.SupplierBIN,
			CrDate:                c.CrDate,
			LastUpdateDate:        c.LastUpdateDate,
			FinYear:               c.FinYear,
			RefContractYearTypeID: c.RefContractYearTypeID,
			RefContractStatusID:   c.RefContractStatusID,
			RefSubjectTypeID:      c.RefSubjectTypeID,
			RefContractTypeID:     c.RefContractTypeID,
			Organizer:             c.Supplier.Organizer == 1,
			ContractNumberSys:     c.ContractNumberSys,
			SupplierLegalAddress:  c.SupplierLegalAddress,
			CustomerLegalAddress:  c.CustomerLegalAddress,
			RegionID:              c.RegionID,
			FaktTradeName:         c.FaktTradeName,
			FaktTradeNameKk:       c.FaktTradeNameKk,
			TrdBuyID:              c.TrdBuyID,
			TrdBuyNumberAnno:      c.TrdBuyNumberAnno,
		})
	}

	payload, err := json.Marshal(rows)
	if err != nil {
		return fmt.Errorf("marshal contracts: %w", err)
	}
	return queries.UpsertContractsFromJSON(ctx, string(payload))
}

func upsertCompaniesJSON(
	ctx context.Context,
	queries *db.Queries,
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

func upsertActsJSON(
	ctx context.Context,
	queries *db.Queries,
	contracts []contract.Contract,
) error {
	var rows []actJSONRow
	for _, c := range contracts {
		for _, act := range c.Acts {
			rows = append(rows, actJSONRow{
				ContractID: c.ID,
				TypeAct:    strconv.Itoa(int(act.TypeAct)),
			})
		}
	}
	if len(rows) == 0 {
		return nil
	}

	payload, err := json.Marshal(rows)
	if err != nil {
		return fmt.Errorf("marshal acts: %w", err)
	}
	return queries.UpsertActsFromJSON(ctx, string(payload))
}

func upsertContractPaymentsJSON(
	ctx context.Context,
	queries *db.Queries,
	contracts []contract.Contract,
) error {
	payments := collectUniqueContractPayments(contracts)
	if len(payments) == 0 {
		return nil
	}

	rows := make([]paymentJSONRow, 0, len(payments))
	for _, payment := range payments {
		rows = append(rows, paymentJSONRow{
			ContractID: payment.contractID,
			PayDate:    payment.payDate,
			PaySum:     payment.paySum,
		})
	}

	payload, err := json.Marshal(rows)
	if err != nil {
		return fmt.Errorf("marshal payments: %w", err)
	}
	return queries.UpsertContractPaymentsFromJSON(ctx, string(payload))
}

func upsertContractPlansJSON(
	ctx context.Context,
	queries *db.Queries,
	contracts []contract.Contract,
) error {
	var rows []planJSONRow
	for _, c := range contracts {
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
	if len(rows) == 0 {
		return nil
	}

	payload, err := json.Marshal(rows)
	if err != nil {
		return fmt.Errorf("marshal plans: %w", err)
	}
	return queries.UpsertContractPlansFromJSON(ctx, string(payload))
}

func enqueueIndicatorRecomputeTasks(
	ctx context.Context,
	queries *db.Queries,
	contracts []contract.Contract,
) error {
	contractIDs, rootContractIDs := collectAffectedContractIDs(contracts)
	if len(contractIDs) == 0 {
		return nil
	}

	return queries.EnqueueIndicatorRecomputeTasks(ctx, db.EnqueueIndicatorRecomputeTasksParams{
		RootContractIds: rootContractIDs,
		ContractIds:     contractIDs,
		PendingStatus:   syncStatusPending,
	})
}

func collectAffectedContractIDs(contracts []contract.Contract) ([]int64, []int64) {
	if len(contracts) == 0 {
		return nil, nil
	}

	type affectedContract struct {
		contractID int64
		rootID     int64
	}

	seen := make(map[affectedContract]struct{}, len(contracts))
	affected := make([]affectedContract, 0, len(contracts))
	for _, contractEl := range contracts {
		if contractEl.ID <= 0 {
			continue
		}
		rootID := contractEl.RootID
		if rootID <= 0 {
			rootID = contractEl.ID
		}
		item := affectedContract{
			contractID: contractEl.ID,
			rootID:     rootID,
		}
		if _, ok := seen[item]; ok {
			continue
		}

		seen[item] = struct{}{}
		affected = append(affected, item)
	}
	if len(affected) == 0 {
		return nil, nil
	}

	sort.Slice(affected, func(i, j int) bool {
		if affected[i].rootID == affected[j].rootID {
			return affected[i].contractID < affected[j].contractID
		}
		return affected[i].rootID < affected[j].rootID
	})

	contractIDs := make([]int64, 0, len(affected))
	rootContractIDs := make([]int64, 0, len(affected))
	for _, item := range affected {
		contractIDs = append(contractIDs, item.contractID)
		rootContractIDs = append(rootContractIDs, item.rootID)
	}
	return contractIDs, rootContractIDs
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
	sort.Slice(pids, func(i, j int) bool {
		return pids[i] < pids[j]
	})

	result := make([]company.Company, 0, len(unique))
	for _, pid := range pids {
		result = append(result, unique[pid])
	}
	return result
}

type contractPaymentRow struct {
	contractID int64
	payDate    string
	paySum     float64
}

type contractPaymentKey struct {
	contractID int64
	payDate    string
}

func collectUniqueContractPayments(contracts []contract.Contract) []contractPaymentRow {
	payments := make([]contractPaymentRow, 0)
	indexByKey := make(map[contractPaymentKey]int)

	for _, contractEl := range contracts {
		for _, payment := range contractEl.ContractPayments {
			payDate := strings.TrimSpace(payment.PayDate)
			if payDate == "" || payment.PaySum == 0 {
				continue
			}

			key := contractPaymentKey{
				contractID: contractEl.ID,
				payDate:    normalizedPaymentDateKey(payDate),
			}
			row := contractPaymentRow{
				contractID: contractEl.ID,
				payDate:    payDate,
				paySum:     payment.PaySum,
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
	for _, layout := range []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
		"2006-01-02",
	} {
		parsedAt, err := time.Parse(layout, payDate)
		if err == nil {
			return parsedAt.Format("2006-01-02 15:04:05")
		}
	}

	return payDate
}
