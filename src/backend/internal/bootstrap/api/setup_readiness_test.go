package api

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
)

type readinessQueries struct {
	Queries
	notificationIndexReady          bool
	notificationIndexWaitForContext bool
	views                           []db.ListCompanyRiskMaterializedViewStatusRow
	weights                         []db.ListSuspiciousIndicatorWeightsRow
}

func (queries *readinessQueries) IsUnloadCreationNotificationQueueIndexReady(
	ctx context.Context,
) (bool, error) {
	if queries.notificationIndexWaitForContext {
		<-ctx.Done()
		return false, ctx.Err()
	}
	return queries.notificationIndexReady, nil
}

func (queries *readinessQueries) ListCompanyRiskMaterializedViewStatus(
	context.Context,
	db.ListCompanyRiskMaterializedViewStatusParams,
) ([]db.ListCompanyRiskMaterializedViewStatusRow, error) {
	return queries.views, nil
}

func (queries *readinessQueries) ListSuspiciousIndicatorWeights(
	context.Context,
) ([]db.ListSuspiciousIndicatorWeightsRow, error) {
	return queries.weights, nil
}

func TestUnloadCreationNotificationQueueReadinessRequiresExactIndex(t *testing.T) {
	if err := ensureUnloadCreationNotificationQueueReady(
		t.Context(),
		&readinessQueries{notificationIndexReady: true},
	); err != nil {
		t.Fatalf("ready notification queue index: %v", err)
	}

	err := ensureUnloadCreationNotificationQueueReady(t.Context(), &readinessQueries{})
	if err == nil || !strings.Contains(err.Error(), "exact ready, valid partial index") {
		t.Fatalf("invalid notification queue index error = %v", err)
	}
}

func TestDatabaseReadinessHasStartupDeadline(t *testing.T) {
	startedAt := time.Now()
	err := ensureDatabaseReadiness(
		t.Context(),
		&readinessQueries{notificationIndexWaitForContext: true},
		config.ConfigSuspiciousContracts{},
		10*time.Millisecond,
	)
	if err == nil || !strings.Contains(err.Error(), context.DeadlineExceeded.Error()) {
		t.Fatalf("readiness deadline error = %v", err)
	}
	if elapsed := time.Since(startedAt); elapsed > time.Second {
		t.Fatalf("readiness deadline took %s", elapsed)
	}
}

func TestCompanyRiskReadinessRequiresPopulatedViewsAndReadyIndexes(t *testing.T) {
	ready := []db.ListCompanyRiskMaterializedViewStatusRow{
		{
			Matviewname:              "mv_company_risk",
			Indexname:                "idx_mv_company_risk_bin",
			IsMaterializedView:       true,
			Ispopulated:              true,
			HasExactReadyUniqueIndex: true,
		},
		{
			Matviewname:              "mv_company_risk_trend",
			Indexname:                "idx_mv_company_risk_trend_company_period",
			IsMaterializedView:       true,
			Ispopulated:              true,
			HasExactReadyUniqueIndex: true,
		},
	}
	if err := ensureCompanyRiskViewsReady(t.Context(), &readinessQueries{views: ready}); err != nil {
		t.Fatalf("ready views: %v", err)
	}

	tests := []struct {
		name        string
		mutate      func([]db.ListCompanyRiskMaterializedViewStatusRow)
		wantErrPart string
	}{
		{
			name: "wrong relation kind",
			mutate: func(rows []db.ListCompanyRiskMaterializedViewStatusRow) {
				rows[0].IsMaterializedView = false
			},
			wantErrPart: "not a materialized view",
		},
		{
			name: "unpopulated",
			mutate: func(rows []db.ListCompanyRiskMaterializedViewStatusRow) {
				rows[0].Ispopulated = false
			},
			wantErrPart: "unpopulated",
		},
		{
			name: "inexact index definition",
			mutate: func(rows []db.ListCompanyRiskMaterializedViewStatusRow) {
				rows[0].HasExactReadyUniqueIndex = false
			},
			wantErrPart: "exact public btree ready, valid, non-partial unique index",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			rows := append([]db.ListCompanyRiskMaterializedViewStatusRow(nil), ready...)
			test.mutate(rows)
			err := ensureCompanyRiskViewsReady(t.Context(), &readinessQueries{views: rows})
			if err == nil || !strings.Contains(err.Error(), test.wantErrPart) {
				t.Fatalf("error = %v, want substring %q", err, test.wantErrPart)
			}
		})
	}
}

func TestSuspiciousIndicatorWeightReadinessRequiresEveryTimestampedRow(t *testing.T) {
	updatedAt := pgtype.Timestamptz{
		Time:  time.Date(2026, time.July, 15, 12, 0, 0, 0, time.UTC),
		Valid: true,
	}
	indicatorIDs := []string{
		"fragmentation_risk",
		"dumping_early_sum_increase",
		"link_concentration",
		"low_competition",
		"price_deviation",
	}
	weights := make([]db.ListSuspiciousIndicatorWeightsRow, 0, len(indicatorIDs))
	for _, indicatorID := range indicatorIDs {
		weights = append(weights, db.ListSuspiciousIndicatorWeightsRow{
			IndicatorID: indicatorID,
			UpdatedAt:   updatedAt,
		})
	}

	if err := ensureSuspiciousIndicatorWeightsReady(
		t.Context(),
		&readinessQueries{weights: weights},
		config.ConfigSuspiciousContracts{},
	); err != nil {
		t.Fatalf("ready weights: %v", err)
	}

	err := ensureSuspiciousIndicatorWeightsReady(
		t.Context(),
		&readinessQueries{weights: weights[:len(weights)-1]},
		config.ConfigSuspiciousContracts{},
	)
	if err == nil || !strings.Contains(err.Error(), "price_deviation") {
		t.Fatalf("missing weight error = %v", err)
	}

	weights[0].UpdatedAt = pgtype.Timestamptz{}
	err = ensureSuspiciousIndicatorWeightsReady(
		t.Context(),
		&readinessQueries{weights: weights},
		config.ConfigSuspiciousContracts{},
	)
	if err == nil || !strings.Contains(err.Error(), "no valid update timestamp") {
		t.Fatalf("invalid timestamp error = %v", err)
	}
}
