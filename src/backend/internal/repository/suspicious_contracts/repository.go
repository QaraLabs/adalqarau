package suspiciouscontracts

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	suspicious_contracts "github.com/QaraLabs/adalqarau/src/backend/internal/model/suspicious_contracts"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/samber/lo"
)

const (
	defaultPageSize              = 50
	maxPageSize                  = 100
	defaultHistoryLimit          = 30
	maxHistoryLimit              = 500
	lowRiskLevel                 = "low"
	mediumRiskLevel              = "medium"
	highRiskLevel                = "high"
	scoreMin                     = 0
	scoreMax                     = 100
	topReasonsLimit              = 3
	deviationClampMax            = 100.0
	roundScale                   = 100.0
	singleParticipantThreshold   = 1
	twoParticipantsThreshold     = 2
	threeParticipantsThreshold   = 3
	fiveContractsThreshold       = 5
	highConcentrationThreshold   = 80.0
	mediumConcentrationThreshold = 60.0
	lowConcentrationThreshold    = 40.0
	largeScoreChangeThreshold    = 10
	cleanupHistoryDefaultDays    = 90
	contributionHighScoreValue   = 100
	contributionMediumScoreValue = 70
	contributionLowScoreValue    = 40
	recalculationLookbackDays    = 30
	recalculationBatchLimit      = 10000
)

func normalizeContractVerdict(raw string) suspicious_contracts.ContractVerdict {
	switch strings.ToUpper(strings.TrimSpace(raw)) {
	case "", "PENDING", string(suspicious_contracts.ContractVerdictInReview):
		return suspicious_contracts.ContractVerdictInReview
	case string(suspicious_contracts.ContractVerdictInProgress):
		return suspicious_contracts.ContractVerdictInProgress
	case "RESOLVED", string(suspicious_contracts.ContractVerdictDone):
		return suspicious_contracts.ContractVerdictDone
	case "DISMISSED", string(suspicious_contracts.ContractVerdictCancelled):
		return suspicious_contracts.ContractVerdictCancelled
	default:
		return suspicious_contracts.ContractVerdictInReview
	}
}

type Repository struct {
	pool                 *pgxpool.Pool
	indicatorWeightsMu   sync.RWMutex
	indicatorWeightsDone bool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) hasPartnershipIntensityTable(ctx context.Context) (bool, error) {
	var regclass *string
	err := r.pool.QueryRow(ctx, `SELECT to_regclass('partnerships.partnership_intensity_years')::text`).
		Scan(&regclass)
	if err != nil {
		return false, err
	}
	return regclass != nil && *regclass != "", nil
}

func (r *Repository) RecalculateScores(
	ctx context.Context,
	cfg config.ConfigSuspiciousContracts,
) error {
	const op = "suspicious_contracts.Repository.RecalculateScores"

	finalStatusIDs := lo.Map(cfg.FinalStatusIds, func(id int, _ int) int64 { return int64(id) })
	preventiveStatusIDs := lo.Map(
		cfg.PreventiveStatusIds,
		func(id int, _ int) int64 { return int64(id) },
	)

	statusFilterClause := "c.ref_contract_status_id <> ALL($1::bigint[])"
	statusFilterValues := finalStatusIDs
	if len(preventiveStatusIDs) > 0 {
		statusFilterClause = "c.ref_contract_status_id = ANY($1::bigint[])"
		statusFilterValues = preventiveStatusIDs
	}
	contractScopedIndicators := []int32{
		int32(pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE),
		int32(pbshared.SortIndicator_SORT_INDICATOR_ACCELERATED_PAYMENTS),
		int32(pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING),
		int32(pbshared.SortIndicator_SORT_INDICATOR_MINIMAL_DUMPING),
		int32(pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PRICES),
		int32(pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_FRAGMENTATION),
	}

	hasPartnershipIntensity, err := r.hasPartnershipIntensityTable(ctx)
	if err != nil {
		return fmt.Errorf("%s: detect partnership_intensity_years table: %w", op, err)
	}

	weightRecords, err := r.loadIndicatorWeights(ctx, cfg)
	if err != nil {
		return fmt.Errorf("%s: failed to load indicator weights: %w", op, err)
	}

	concentrationSelect := "0::float8"
	customerSupplierJoin := ""
	if hasPartnershipIntensity {
		concentrationSelect = "COALESCE(GREATEST(csp.customer_percentage, csp.supplier_percentage), 0)::float8"
		customerSupplierJoin = `
		LEFT JOIN partnerships.partnership_intensity_years csp
			ON csp.customer_bin = cc.customer_bin
			AND csp.supplier_bin = cc.supplier_bin
			AND csp.year = cc.fin_year
		`
	} else {
		logger.Warn(ctx,
			"partnership_intensity_years table is missing; link concentration factor will be zero",
			"op", op,
		)
	}

	query := fmt.Sprintf(`
		WITH candidate_contracts AS (
			SELECT
				c.id,
				COALESCE(c.contract_number_sys, '') AS contract_number,
				COALESCE(c.trd_buy_id, 0) AS trd_buy_id,
				COALESCE(c.customer_bin, '') AS customer_bin,
				COALESCE(c.supplier_bin, '') AS supplier_bin,
				COALESCE(c.contract_sum, 0)::float8 AS contract_sum,
				COALESCE(c.fakt_sum, 0)::float8 AS fakt_sum,
				COALESCE(c.ref_contract_status_id, 0) AS status_id,
				COALESCE(c.last_update_date, c.crdate, NOW()) AS last_update_date,
				c.fin_year
			FROM contracts c
			WHERE c.id = c.root_id
				AND %s
				AND COALESCE(c.last_update_date, c.crdate, NOW()) >= NOW() - INTERVAL '%d days'
			ORDER BY COALESCE(c.last_update_date, c.crdate, NOW()) DESC
			LIMIT %d
		),
		participants AS (
			SELECT tp.trd_buy_id, COUNT(*)::int AS participant_count
			FROM tender_participants tp
			INNER JOIN (
				SELECT DISTINCT trd_buy_id
				FROM candidate_contracts
				WHERE trd_buy_id <> 0
			) cc ON cc.trd_buy_id = tp.trd_buy_id
			GROUP BY tp.trd_buy_id
		),
		siblings AS (
			SELECT
				c.customer_bin,
				c.supplier_bin,
				c.fin_year,
				GREATEST(COUNT(*) - 1, 0)::int AS siblings_count
			FROM contracts c
			INNER JOIN (
				SELECT DISTINCT customer_bin, supplier_bin, fin_year
				FROM candidate_contracts
			) cc ON cc.customer_bin = c.customer_bin
				AND cc.supplier_bin = c.supplier_bin
				AND cc.fin_year = c.fin_year
			GROUP BY c.customer_bin, c.supplier_bin, c.fin_year
		),
		indicator_counts AS (
			SELECT indicator_id::bigint AS contract_id, COUNT(*)::int AS events_count
			FROM indicator_events
			WHERE indicator = ANY($2::int[])
				AND indicator_id::bigint IN (SELECT id FROM candidate_contracts)
			GROUP BY indicator_id
		)
		SELECT
			cc.id,
			cc.contract_number,
			cc.trd_buy_id,
			cc.customer_bin,
			cc.supplier_bin,
			cc.contract_sum,
			cc.fakt_sum,
			cc.status_id,
			cc.last_update_date,
			COALESCE(tp.participant_count, 0),
			COALESCE(ps.siblings_count, 0),
			%s,
			COALESCE(ie.events_count, 0)
		FROM candidate_contracts cc
		LEFT JOIN participants tp ON tp.trd_buy_id = cc.trd_buy_id
		LEFT JOIN siblings ps ON ps.customer_bin = cc.customer_bin
			AND ps.supplier_bin = cc.supplier_bin
			AND ps.fin_year = cc.fin_year
		%s
		LEFT JOIN indicator_counts ie ON ie.contract_id = cc.id
		ORDER BY cc.last_update_date DESC
	`, statusFilterClause, recalculationLookbackDays, recalculationBatchLimit, concentrationSelect, customerSupplierJoin)

	rows, err := r.pool.Query(ctx, query, statusFilterValues, contractScopedIndicators)
	if err != nil {
		return fmt.Errorf("%s: failed to load candidate contracts: %w", op, err)
	}
	defer rows.Close()

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("%s: failed to open transaction: %w", op, err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	updated := 0
	for rows.Next() {
		var (
			contractID     int64
			contractNumber string
			trdBuyID       int64
			customerBIN    string
			supplierBIN    string
			contractSum    float64
			faktSum        float64
			statusID       int64
			lastUpdateDate time.Time
			participants   int
			siblingsCount  int
			concentration  float64
			eventsCount    int
		)

		if scanErr := rows.Scan(
			&contractID,
			&contractNumber,
			&trdBuyID,
			&customerBIN,
			&supplierBIN,
			&contractSum,
			&faktSum,
			&statusID,
			&lastUpdateDate,
			&participants,
			&siblingsCount,
			&concentration,
			&eventsCount,
		); scanErr != nil {
			return fmt.Errorf("%s: failed to scan candidate contract: %w", op, scanErr)
		}

		score, riskLevel, breakdown, topReasons := calculateScore(
			cfg,
			weightRecords,
			contractSum,
			faktSum,
			trdBuyID,
			participants,
			siblingsCount,
			concentration,
			eventsCount,
		)

		breakdownJSON, marshalErr := json.Marshal(breakdown)
		if marshalErr != nil {
			return fmt.Errorf("%s: failed to marshal factor breakdown: %w", op, marshalErr)
		}
		reasonsJSON, marshalErr := json.Marshal(topReasons)
		if marshalErr != nil {
			return fmt.Errorf("%s: failed to marshal top reasons: %w", op, marshalErr)
		}

		var prevScore int
		var prevRisk string
		_ = tx.QueryRow(ctx,
			`SELECT score, risk_level FROM suspicious_contract_scores WHERE contract_id = $1`,
			contractID,
		).Scan(&prevScore, &prevRisk)

		if _, execErr := tx.Exec(ctx, `
			INSERT INTO suspicious_contract_scores (
				contract_id,
				score,
				risk_level,
				factor_breakdown,
				top_reasons,
				calculated_at
			)
			VALUES ($1, $2, $3, $4::jsonb, $5::jsonb, NOW())
			ON CONFLICT (contract_id) DO UPDATE SET
				score = EXCLUDED.score,
				risk_level = EXCLUDED.risk_level,
				factor_breakdown = EXCLUDED.factor_breakdown,
				top_reasons = EXCLUDED.top_reasons,
				calculated_at = EXCLUDED.calculated_at
		`, contractID, score, riskLevel, string(breakdownJSON), string(reasonsJSON)); execErr != nil {
			return fmt.Errorf("%s: failed to upsert suspicious score: %w", op, execErr)
		}

		if _, execErr := tx.Exec(ctx, `
			INSERT INTO suspicious_contract_score_history (
				contract_id,
				score,
				risk_level,
				calculated_at
			) VALUES ($1, $2, $3, NOW())
		`, contractID, score, riskLevel); execErr != nil {
			return fmt.Errorf("%s: failed to insert score history: %w", op, execErr)
		}

		if math.Abs(float64(score-prevScore)) >= largeScoreChangeThreshold ||
			(prevRisk != "" && prevRisk != riskLevel) {
			logger.Info(ctx,
				"Suspicious score changed significantly",
				"op", op,
				"contract_id", contractID,
				"contract_number", contractNumber,
				"status_id", statusID,
				"previous_score", prevScore,
				"new_score", score,
				"previous_risk", prevRisk,
				"new_risk", riskLevel,
				"last_update_date", lastUpdateDate.UTC().Format(time.RFC3339),
			)
		}

		updated++
	}

	if err = rows.Err(); err != nil {
		return fmt.Errorf("%s: failed iterating candidate contracts: %w", op, err)
	}

	if len(preventiveStatusIDs) > 0 {
		if _, err = tx.Exec(ctx, `
			DELETE FROM suspicious_contract_scores
			WHERE contract_id IN (
				SELECT id
				FROM contracts
				WHERE ref_contract_status_id <> ALL($1::bigint[])
			)
		`, preventiveStatusIDs); err != nil {
			return fmt.Errorf("%s: failed cleaning non-preventive rows: %w", op, err)
		}
	} else {
		if _, err = tx.Exec(ctx, `
			DELETE FROM suspicious_contract_scores
			WHERE contract_id IN (
				SELECT id
				FROM contracts
				WHERE ref_contract_status_id = ANY($1::bigint[])
			)
		`, finalStatusIDs); err != nil {
			return fmt.Errorf("%s: failed cleaning finalized rows: %w", op, err)
		}
	}

	if _, err = tx.Exec(ctx, `
		INSERT INTO cron_info(entity_type, last_processed_id)
		VALUES ('suspicious_contracts', 1)
		ON CONFLICT (entity_type) DO UPDATE SET last_processed_id = EXCLUDED.last_processed_id
	`); err != nil {
		return fmt.Errorf("%s: failed updating cron_info: %w", op, err)
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("%s: failed to commit suspicious scores transaction: %w", op, err)
	}

	logger.Info(ctx,
		"Suspicious score recalculation completed",
		"op", op,
		"updated_contracts", updated,
		"preventive_statuses", len(preventiveStatusIDs),
		"excluded_final_statuses", len(finalStatusIDs),
	)

	if updated == 0 && len(finalStatusIDs) > 0 {
		logger.Warn(ctx,
			"Suspicious recalculation produced no rows; retrying without final status filter",
			"op", op,
			"excluded_final_statuses", len(finalStatusIDs),
		)

		cfgWithoutFinalStatuses := cfg
		cfgWithoutFinalStatuses.FinalStatusIds = nil
		return r.RecalculateScores(ctx, cfgWithoutFinalStatuses)
	}

	return nil
}

func (r *Repository) CleanupHistory(ctx context.Context, keepDays int) error {
	const op = "suspicious_contracts.Repository.CleanupHistory"

	if keepDays <= 0 {
		keepDays = cleanupHistoryDefaultDays
	}
	_, err := r.pool.Exec(ctx, `
		DELETE FROM suspicious_contract_score_history
		WHERE calculated_at < NOW() - make_interval(days => $1)
	`, keepDays)
	if err != nil {
		return fmt.Errorf("%s: failed to cleanup score history: %w", op, err)
	}
	return nil
}

func (r *Repository) ListContracts(
	ctx context.Context,
	filter suspicious_contracts.ListFilter,
	preventiveStatusIDs []int64,
	finalStatusIDs []int64,
) ([]suspicious_contracts.Contract, int64, *time.Time, error) {
	const op = "suspicious_contracts.Repository.ListContracts"

	page := filter.Page
	if page <= 0 {
		page = 1
	}
	pageSize := filter.PageSize
	if pageSize <= 0 {
		pageSize = defaultPageSize
	}
	if pageSize > maxPageSize {
		pageSize = maxPageSize
	}
	offset := (page - 1) * pageSize

	base := `
		FROM contracts c
		INNER JOIN suspicious_contract_scores scs ON scs.contract_id = c.id
		WHERE 1 = 1
	`

	var args []any
	argPos := 1

	if len(preventiveStatusIDs) > 0 {
		base += fmt.Sprintf(" AND c.ref_contract_status_id = ANY($%d::bigint[])", argPos)
		args = append(args, preventiveStatusIDs)
		argPos++
	} else {
		base += fmt.Sprintf(" AND c.ref_contract_status_id <> ALL($%d::bigint[])", argPos)
		args = append(args, finalStatusIDs)
		argPos++
	}

	if len(filter.StatusIDs) > 0 {
		base += fmt.Sprintf(" AND c.ref_contract_status_id = ANY($%d::bigint[])", argPos)
		args = append(args, filter.StatusIDs)
		argPos++
	}

	if len(filter.AllowedRegionIDs) > 0 {
		base += fmt.Sprintf(" AND c.region_id = ANY($%d::bigint[])", argPos)
		args = append(args, filter.AllowedRegionIDs)
		argPos++
	}
	if filter.ContractID != nil {
		base += fmt.Sprintf(" AND c.id = $%d", argPos)
		args = append(args, *filter.ContractID)
		argPos++
	}
	if filter.RegionID != nil {
		// Admin or user with no region restriction (empty allowed list = all access).
		base += fmt.Sprintf(" AND c.region_id = $%d", argPos)
		args = append(args, *filter.RegionID)
		argPos++
	}
	if filter.FromDate != nil {
		base += fmt.Sprintf(" AND COALESCE(c.last_update_date, c.crdate) >= $%d", argPos)
		args = append(args, *filter.FromDate)
		argPos++
	}
	if filter.ToDate != nil {
		base += fmt.Sprintf(" AND COALESCE(c.last_update_date, c.crdate) <= $%d", argPos)
		args = append(args, *filter.ToDate)
		argPos++
	}
	if filter.MinScore != nil {
		base += fmt.Sprintf(" AND scs.score >= $%d", argPos)
		args = append(args, *filter.MinScore)
		argPos++
	}
	if filter.RiskLevel != "" {
		base += fmt.Sprintf(" AND scs.risk_level = $%d", argPos)
		args = append(args, strings.ToLower(filter.RiskLevel))
		argPos++
	}
	if filter.CustomerBIN != "" {
		base += fmt.Sprintf(" AND c.customer_bin = $%d", argPos)
		args = append(args, filter.CustomerBIN)
		argPos++
	}
	if filter.SupplierBIN != "" {
		base += fmt.Sprintf(" AND c.supplier_bin = $%d", argPos)
		args = append(args, filter.SupplierBIN)
		argPos++
	}
	if filter.FaktTradeMethod != "" {
		base += fmt.Sprintf(" AND COALESCE(c.fakt_trade_name, '') = $%d", argPos)
		args = append(args, filter.FaktTradeMethod)
		argPos++
	}

	sortField := "scs.score"
	switch filter.SortBy {
	case "lastUpdateDate":
		sortField = "COALESCE(c.last_update_date, c.crdate)"
	case "contractSum":
		sortField = "c.contract_sum"
	}
	sortOrder := "DESC"
	if strings.EqualFold(filter.SortOrder, "asc") {
		sortOrder = "ASC"
	}

	limit := pageSize + 1
	args = append(args, limit, offset)
	query := `
		SELECT
			c.id,
			COALESCE(c.contract_number_sys, ''),
			COALESCE(c.trd_buy_id, 0),
			COALESCE(c.customer_bin, ''),
			COALESCE(
				(
					SELECT customer_company.name_ru
					FROM company customer_company
					WHERE customer_company.bin = c.customer_bin
					ORDER BY customer_company.year DESC NULLS LAST, customer_company.pid DESC
					LIMIT 1
				),
				''
			),
			COALESCE(
				(
					SELECT customer_company.pid
					FROM company customer_company
					WHERE customer_company.bin = c.customer_bin
					ORDER BY customer_company.year DESC NULLS LAST, customer_company.pid DESC
					LIMIT 1
				),
				0
			)::bigint,
			COALESCE(c.supplier_bin, ''),
			COALESCE(
				(
					SELECT supplier_company.name_ru
					FROM company supplier_company
					WHERE supplier_company.bin = c.supplier_bin
					ORDER BY supplier_company.year DESC NULLS LAST, supplier_company.pid DESC
					LIMIT 1
				),
				''
			),
			COALESCE(
				(
					SELECT supplier_company.pid
					FROM company supplier_company
					WHERE supplier_company.bin = c.supplier_bin
					ORDER BY supplier_company.year DESC NULLS LAST, supplier_company.pid DESC
					LIMIT 1
				),
				0
			)::bigint,
			COALESCE(
				(
					SELECT jsonb_agg(
						jsonb_build_object(
							'supplierBin', participants.supplier_bin,
							'supplierName', participants.supplier_name,
							'supplierPid', participants.supplier_pid
						)
						ORDER BY participants.supplier_name, participants.supplier_bin
					)
					FROM (
						SELECT
							tp.supplier_bin,
							COALESCE(NULLIF(MAX(tp.supplier_name), ''), MAX(tp.supplier_bin)) AS supplier_name,
							COALESCE(
								(
									SELECT company_participant.pid
									FROM company company_participant
									WHERE company_participant.bin = tp.supplier_bin
									ORDER BY company_participant.year DESC NULLS LAST, company_participant.pid DESC
									LIMIT 1
								),
								0
							)::bigint AS supplier_pid
						FROM tender_participants tp
						WHERE tp.trd_buy_id = c.trd_buy_id
						GROUP BY tp.supplier_bin
					) participants
				),
				'[]'::jsonb
			),
			COALESCE(c.contract_sum, 0)::float8,
			COALESCE(c.ref_contract_status_id, 0),
			COALESCE(c.last_update_date, c.crdate, NOW()),
			scs.score,
			scs.risk_level,
			scs.top_reasons,
			scs.factor_breakdown,
			COALESCE((SELECT contract_verdict FROM suspicious_contract_verdicts scv WHERE scv.contract_id = c.id), 'IN_REVIEW'),
			COALESCE((SELECT comment FROM suspicious_contract_verdicts scv WHERE scv.contract_id = c.id), ''),
			(SELECT updated_at FROM suspicious_contract_verdicts scv WHERE scv.contract_id = c.id),
			COALESCE((SELECT updated_by FROM suspicious_contract_verdicts scv WHERE scv.contract_id = c.id), 0)::bigint,
			COALESCE((
				SELECT COALESCE(NULLIF(u.name, ''), u.username)
				FROM suspicious_contract_verdicts scv
				INNER JOIN users u ON u.id = scv.updated_by
				WHERE scv.contract_id = c.id
			), ''),
			COALESCE((
				SELECT jsonb_agg(
					jsonb_build_object(
						'verdict', h.contract_verdict,
						'comment', h.comment,
						'createdAt', h.created_at,
						'createdBy', h.created_by,
						'createdByName', COALESCE(NULLIF(u.name, ''), u.username)
					)
					ORDER BY h.created_at DESC, h.id DESC
				)
				FROM suspicious_contract_verdict_history h
				INNER JOIN users u ON u.id = h.created_by
				WHERE h.contract_id = c.id
			), '[]'::jsonb),
			COALESCE((
				SELECT jsonb_agg(
					jsonb_build_object(
						'indicatorId', latest.indicator_id,
						'verdict', latest.indicator_verdict,
						'precision', COALESCE(iw.precision, 0)
					)
					ORDER BY latest.indicator_id
				)
				FROM (
					SELECT DISTINCT ON (f.indicator_id)
						f.indicator_id,
						COALESCE(f.indicator_verdict, '') AS indicator_verdict
					FROM indicator_feedback f
					WHERE f.contract_id = c.id
					ORDER BY f.indicator_id, f.created_at DESC, f.id DESC
				) latest
				LEFT JOIN indicator_weights iw ON iw.indicator_id = latest.indicator_id
			), '[]'::jsonb)
	` + base +
		fmt.Sprintf(
			" ORDER BY %s %s, COALESCE(c.last_update_date, c.crdate) DESC LIMIT $%d OFFSET $%d",
			sortField,
			sortOrder,
			argPos,
			argPos+1,
		)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, nil, fmt.Errorf("%s: failed listing suspicious contracts: %w", op, err)
	}
	defer rows.Close()

	items := make([]suspicious_contracts.Contract, 0, pageSize)
	for rows.Next() {
		var item suspicious_contracts.Contract
		var reasonsRaw []byte
		var breakdownRaw []byte
		var participantsRaw []byte
		var verdictHistoryRaw []byte
		var indicatorFeedbackRaw []byte
		var verdictUpdatedAt *time.Time
		var verdictRaw string
		if scanErr := rows.Scan(
			&item.ContractID,
			&item.ContractNumber,
			&item.TrdBuyID,
			&item.CustomerBIN,
			&item.CustomerName,
			&item.CustomerPID,
			&item.SupplierBIN,
			&item.SupplierName,
			&item.SupplierPID,
			&participantsRaw,
			&item.ContractSum,
			&item.StatusID,
			&item.LastUpdateDate,
			&item.Score,
			&item.RiskLevel,
			&reasonsRaw,
			&breakdownRaw,
			&verdictRaw,
			&item.VerdictComment,
			&verdictUpdatedAt,
			&item.VerdictUpdatedBy,
			&item.VerdictUpdatedByName,
			&verdictHistoryRaw,
			&indicatorFeedbackRaw,
		); scanErr != nil {
			return nil, 0, nil, fmt.Errorf(
				"%s: failed scanning suspicious contract: %w",
				op,
				scanErr,
			)
		}
		if err = json.Unmarshal(reasonsRaw, &item.TopReasons); err != nil {
			return nil, 0, nil, fmt.Errorf("%s: failed decoding top_reasons: %w", op, err)
		}
		if err = json.Unmarshal(breakdownRaw, &item.FactorBreakdown); err != nil {
			return nil, 0, nil, fmt.Errorf("%s: failed decoding factor_breakdown: %w", op, err)
		}
		if err = json.Unmarshal(participantsRaw, &item.Participants); err != nil {
			return nil, 0, nil, fmt.Errorf("%s: failed decoding participants: %w", op, err)
		}
		if err = json.Unmarshal(verdictHistoryRaw, &item.VerdictHistory); err != nil {
			return nil, 0, nil, fmt.Errorf("%s: failed decoding verdict history: %w", op, err)
		}
		if err = json.Unmarshal(indicatorFeedbackRaw, &item.IndicatorFeedback); err != nil {
			return nil, 0, nil, fmt.Errorf("%s: failed decoding indicator feedback: %w", op, err)
		}
		item.ContractVerdict = normalizeContractVerdict(verdictRaw)
		item.VerdictUpdatedAt = verdictUpdatedAt
		if len(items) < pageSize {
			items = append(items, item)
		}
	}
	if err = rows.Err(); err != nil {
		return nil, 0, nil, fmt.Errorf(
			"%s: failed iterating suspicious contracts rows: %w",
			op,
			err,
		)
	}

	var freshness *time.Time
	var ts time.Time
	if err = r.pool.QueryRow(ctx, "SELECT MAX(calculated_at) FROM suspicious_contract_scores").
		Scan(&ts); err == nil {
		freshness = &ts
	}

	total := int64(offset + len(items))
	if len(items) == pageSize {
		total++
	}

	return items, total, freshness, nil
}

func (r *Repository) GetScoreHistory(
	ctx context.Context,
	contractID int64,
	fromDate *time.Time,
	toDate *time.Time,
	limit int,
	allowedRegionIDs []int64,
) ([]suspicious_contracts.ScoreHistoryPoint, error) {
	const op = "suspicious_contracts.Repository.GetScoreHistory"

	if limit <= 0 {
		limit = defaultHistoryLimit
	}
	if limit > maxHistoryLimit {
		limit = maxHistoryLimit
	}

	query := `
		SELECT sch.score, sch.risk_level, sch.calculated_at
		FROM suspicious_contract_score_history sch
		INNER JOIN contracts c ON c.id = sch.contract_id
		WHERE sch.contract_id = $1
	`
	args := []any{contractID}
	argPos := 2

	if len(allowedRegionIDs) > 0 {
		query += fmt.Sprintf(" AND c.region_id = ANY($%d::bigint[])", argPos)
		args = append(args, allowedRegionIDs)
		argPos++
	}

	if fromDate != nil {
		query += fmt.Sprintf(" AND calculated_at >= $%d", argPos)
		args = append(args, *fromDate)
		argPos++
	}
	if toDate != nil {
		query += fmt.Sprintf(" AND calculated_at <= $%d", argPos)
		args = append(args, *toDate)
		argPos++
	}
	query += fmt.Sprintf(" ORDER BY calculated_at DESC LIMIT $%d", argPos)
	args = append(args, limit)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: failed loading score history: %w", op, err)
	}
	defer rows.Close()

	items := make([]suspicious_contracts.ScoreHistoryPoint, 0)
	for rows.Next() {
		var item suspicious_contracts.ScoreHistoryPoint
		if scanErr := rows.Scan(&item.Score, &item.RiskLevel, &item.CalculatedAt); scanErr != nil {
			return nil, fmt.Errorf("%s: failed scanning score history row: %w", op, scanErr)
		}
		items = append(items, item)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: failed iterating score history rows: %w", op, err)
	}

	return items, nil
}

type scoreFactor struct {
	name         string
	value        int
	available    bool
	reason       string
	contribution float64
}

func calculateScore(
	cfg config.ConfigSuspiciousContracts,
	weightRecords map[string]indicatorWeightRecord,
	contractSum float64,
	faktSum float64,
	trdBuyID int64,
	participants int,
	siblingsCount int,
	concentration float64,
	eventsCount int,
) (int, string, []suspicious_contracts.FactorBreakdown, []string) {
	weights := map[string]float64{}
	precisions := map[string]float64{}
	for indicatorID, record := range weightRecords {
		weights[indicatorID] = record.LearnedWeight
		precisions[indicatorID] = record.Precision
	}

	factors := []scoreFactor{
		{
			name:      "low_competition",
			value:     lowCompetitionValue(participants),
			available: trdBuyID > 0,
			reason:    lowCompetitionReason(participants),
		},
		{
			name:      "price_deviation",
			value:     priceDeviationValue(contractSum, faktSum),
			available: contractSum > 0 && faktSum > 0,
			reason:    priceDeviationReason(contractSum, faktSum),
		},
		{
			name:      "fragmentation_risk",
			value:     fragmentationValue(siblingsCount),
			available: siblingsCount >= 0,
			reason:    fragmentationReason(siblingsCount),
		},
		{
			name:      "link_concentration",
			value:     concentrationValue(concentration),
			available: concentration > 0,
			reason:    concentrationReason(concentration),
		},
		{
			name:      "historical_issues",
			value:     historicalValue(eventsCount),
			available: eventsCount >= 0,
			reason:    historicalReason(eventsCount),
		},
	}

	availableWeight := 0.0
	for _, f := range factors {
		if f.available {
			availableWeight += weights[f.name]
		}
	}
	if availableWeight <= 0 {
		availableWeight = 1
	}

	breakdown := make([]suspicious_contracts.FactorBreakdown, 0, len(factors))
	total := 0.0
	for i := range factors {
		w := weights[factors[i].name]
		if !factors[i].available {
			w = 0
		}
		normalized := 0.0
		if w > 0 {
			normalized = w / availableWeight
		}
		factors[i].contribution = normalized * float64(factors[i].value)
		total += factors[i].contribution
		breakdown = append(breakdown, suspicious_contracts.FactorBreakdown{
			Factor:       factors[i].name,
			Weight:       round2(normalized),
			Value:        factors[i].value,
			Contribution: round2(factors[i].contribution),
			Precision:    round2(precisions[factors[i].name]),
		})
	}

	score := int(math.Round(total))
	if score < scoreMin {
		score = scoreMin
	}
	if score > scoreMax {
		score = scoreMax
	}

	risk := lowRiskLevel
	if score >= cfg.Score.Thresholds.High {
		risk = highRiskLevel
	} else if score >= cfg.Score.Thresholds.Medium {
		risk = mediumRiskLevel
	}

	sortByContribution(factors)
	top := make([]string, 0, topReasonsLimit)
	for _, f := range factors {
		if !f.available || f.contribution <= 0 {
			continue
		}
		top = append(top, f.reason)
		if len(top) == topReasonsLimit {
			break
		}
	}
	if len(top) == 0 {
		top = append(top, "Явные риск-факторы не выявлены")
	}

	return score, risk, breakdown, top
}

func sortByContribution(factors []scoreFactor) {
	slices.SortFunc(factors, func(a, b scoreFactor) int {
		if a.contribution == b.contribution {
			return 0
		}
		if a.contribution > b.contribution {
			return -1
		}
		return 1
	})
}

func lowCompetitionValue(participants int) int {
	switch {
	case participants <= singleParticipantThreshold:
		return contributionHighScoreValue
	case participants == twoParticipantsThreshold:
		return contributionMediumScoreValue
	case participants == threeParticipantsThreshold:
		return contributionLowScoreValue
	default:
		return scoreMin
	}
}

func lowCompetitionReason(participants int) string {
	if participants <= singleParticipantThreshold {
		return "Единственный участник закупки"
	}
	if participants == twoParticipantsThreshold {
		return "Очень низкая конкуренция: 2 участника"
	}
	return "Сниженная конкуренция среди участников"
}

func priceDeviationValue(contractSum, faktSum float64) int {
	deviation, ok := calculatePriceDeviationPercent(contractSum, faktSum)
	if !ok {
		return scoreMin
	}
	if deviation > deviationClampMax {
		deviation = deviationClampMax
	}
	return int(math.Round(deviation))
}

func priceDeviationReason(contractSum, faktSum float64) string {
	deviation, ok := calculatePriceDeviationPercent(contractSum, faktSum)
	if !ok {
		return "Недостаточно данных для оценки отклонения цены"
	}
	if deviation > deviationClampMax {
		deviation = deviationClampMax
	}
	return fmt.Sprintf("Отклонение цены от базовой суммы: %.1f%%", deviation)
}

func calculatePriceDeviationPercent(contractSum, faktSum float64) (float64, bool) {
	if contractSum <= 0 || faktSum <= 0 {
		return 0, false
	}
	return math.Abs(contractSum-faktSum) / faktSum * roundScale, true
}

func fragmentationValue(siblingsCount int) int {
	switch {
	case siblingsCount >= fiveContractsThreshold:
		return contributionHighScoreValue
	case siblingsCount >= threeParticipantsThreshold:
		return contributionMediumScoreValue
	case siblingsCount >= twoParticipantsThreshold:
		return contributionLowScoreValue
	default:
		return scoreMin
	}
}

func fragmentationReason(siblingsCount int) string {
	totalContracts := siblingsCount + 1
	if totalContracts <= twoParticipantsThreshold {
		return "Признаков дробления закупки не обнаружено"
	}
	return fmt.Sprintf("Риск дробления: %d связанных контрактов", totalContracts)
}

func concentrationValue(concentration float64) int {
	if concentration >= highConcentrationThreshold {
		return contributionHighScoreValue
	}
	if concentration >= mediumConcentrationThreshold {
		return contributionMediumScoreValue
	}
	if concentration >= lowConcentrationThreshold {
		return contributionLowScoreValue
	}
	return scoreMin
}

func concentrationReason(concentration float64) string {
	if concentration <= 0 {
		return "Высокая концентрация связей не выявлена"
	}
	return fmt.Sprintf("Высокая концентрация связки заказчик-поставщик: %.1f%%", concentration)
}

func historicalValue(eventsCount int) int {
	switch {
	case eventsCount >= fiveContractsThreshold:
		return contributionHighScoreValue
	case eventsCount >= threeParticipantsThreshold:
		return contributionMediumScoreValue
	case eventsCount >= singleParticipantThreshold:
		return contributionLowScoreValue
	default:
		return scoreMin
	}
}

func historicalReason(eventsCount int) string {
	if eventsCount <= 0 {
		return "Исторических инцидентов не обнаружено"
	}
	return fmt.Sprintf("Историческая проблемность: %d событий", eventsCount)
}

func round2(v float64) float64 {
	return math.Round(v*roundScale) / roundScale
}

func (r *Repository) RefreshCompanyRiskView(ctx context.Context) error {
	const op = "suspicious_contracts.Repository.RefreshCompanyRiskView"

	if _, err := r.pool.Exec(
		ctx,
		"REFRESH MATERIALIZED VIEW CONCURRENTLY mv_company_risk",
	); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if _, err := r.pool.Exec(
		ctx,
		"REFRESH MATERIALIZED VIEW CONCURRENTLY mv_company_risk_trend",
	); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
