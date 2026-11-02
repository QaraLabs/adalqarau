package analytics

import (
	"context"
	"time"

	suspiciouscontracts "github.com/QaraLabs/adalqarau/src/backend/internal/model/suspicious_contracts"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

const scoreHistoryTable = "suspicious_contract_score_history"

// Bounds of one history read, as the PostgreSQL repository applies them.
const (
	scoreHistoryDefaultLimit = 30
	scoreHistoryMaxLimit     = 500
)

// GetScoreHistory returns a contract's scores across builds, newest first,
// within [fromDate, toDate) when those are set. The region of a row is the
// contract's region when it was scored.
func (r *SuspiciousContractReads) GetScoreHistory(
	ctx context.Context,
	contractID int64,
	fromDate, toDate *time.Time,
	limit int,
	allowedRegionIDs []int64,
) ([]suspiciouscontracts.ScoreHistoryPoint, error) {
	if limit <= 0 {
		limit = scoreHistoryDefaultLimit
	}
	limit = min(limit, scoreHistoryMaxLimit)
	scope, matchable := suspiciousContractsScope(allowedRegionIDs)
	if !matchable {
		return []suspiciouscontracts.ScoreHistoryPoint{}, nil
	}

	where := []*analyticsv1.Clause{
		anyOf(condition("contract_id", analyticsv1.Operator_OPERATOR_IN, integerValues([]int64{contractID})...)),
	}
	if fromDate != nil {
		where = append(where, anyOf(condition("calculated_at", analyticsv1.Operator_OPERATOR_GREATER_OR_EQUAL, timeValue(*fromDate))))
	}
	if toDate != nil {
		where = append(where, anyOf(condition("calculated_at", analyticsv1.Operator_OPERATOR_LESS, timeValue(*toDate))))
	}
	rows, err := r.client.queryRows(ctx, &analyticsv1.QueryRequest{
		Table:   scoreHistoryTable,
		Scope:   scope,
		Where:   where,
		OrderBy: []*analyticsv1.Order{order("calculated_at", true)},
		Page:    &analyticsv1.Page{Limit: uint32(limit)},
	})
	if err != nil {
		return nil, err
	}
	points := make([]suspiciouscontracts.ScoreHistoryPoint, 0, len(rows))
	for _, row := range rows {
		point := suspiciouscontracts.ScoreHistoryPoint{
			Score:            int(row.integer("score")),
			RiskLevel:        row.text("risk_level"),
			AlgorithmVersion: int(row.integer("algorithm_version")),
		}
		if at := row.time("calculated_at"); at != nil {
			point.CalculatedAt = *at
		}
		points = append(points, point)
	}
	return points, nil
}
