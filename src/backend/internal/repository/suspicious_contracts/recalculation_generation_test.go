package suspiciouscontracts

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	model "github.com/QaraLabs/adalqarau/src/backend/internal/model/suspicious_contracts"
)

type generationTx struct {
	pgx.Tx
	calls *[]string
}

func (tx *generationTx) Commit(context.Context) error {
	*tx.calls = append(*tx.calls, "commit")
	return nil
}

func (tx *generationTx) Rollback(context.Context) error {
	return nil
}

type generationTxSource struct {
	tx pgx.Tx
}

func (source generationTxSource) Begin(context.Context) (pgx.Tx, error) {
	return source.tx, nil
}

type generationQueries struct {
	Queries
	calls *[]string
}

func (queries *generationQueries) UpsertSuspiciousContractVerdict(
	context.Context,
	db.UpsertSuspiciousContractVerdictParams,
) error {
	*queries.calls = append(*queries.calls, "upsert-verdict")
	return nil
}

func (queries *generationQueries) InsertSuspiciousContractVerdictHistory(
	context.Context,
	db.InsertSuspiciousContractVerdictHistoryParams,
) error {
	*queries.calls = append(*queries.calls, "verdict-history")
	return nil
}

func (queries *generationQueries) RequestSuspiciousRecalculation(context.Context) error {
	*queries.calls = append(*queries.calls, "request-generation")
	return nil
}

func (queries *generationQueries) ListSuspiciousIndicatorWeights(
	context.Context,
) ([]db.IndicatorWeight, error) {
	updatedAt := pgtype.Timestamptz{
		Time:  time.Date(2026, time.July, 15, 12, 0, 0, 0, time.UTC),
		Valid: true,
	}
	indicatorIDs := []string{
		"fragmentation_risk",
		"historical_issues",
		"link_concentration",
		"low_competition",
		"price_deviation",
	}
	rows := make([]db.IndicatorWeight, 0, len(indicatorIDs))
	for _, indicatorID := range indicatorIDs {
		rows = append(rows, db.IndicatorWeight{
			IndicatorID:           indicatorID,
			BaseWeight:            0.5,
			LearnedWeight:         0.7,
			PreviousLearnedWeight: 0.6,
			Phase:                 string(model.IndicatorLearningPhasePrecision),
			UpdatedAt:             updatedAt,
		})
	}
	return rows, nil
}

func (queries *generationQueries) UpdateSuspiciousIndicatorWeight(
	context.Context,
	db.UpdateSuspiciousIndicatorWeightParams,
) error {
	*queries.calls = append(*queries.calls, "reset-weight")
	return nil
}

func (queries *generationQueries) InsertSuspiciousIndicatorWeightHistory(
	context.Context,
	db.InsertSuspiciousIndicatorWeightHistoryParams,
) error {
	*queries.calls = append(*queries.calls, "weight-history")
	return nil
}

func TestSetContractVerdictRequestsGenerationInsideTransaction(t *testing.T) {
	calls := []string{}
	tx := &generationTx{calls: &calls}
	txQueries := &generationQueries{calls: &calls}
	repo := NewRepository(
		generationTxSource{tx: tx},
		txQueries,
		func(pgx.Tx) Queries { return txQueries },
	)

	err := repo.SetContractVerdict(t.Context(), model.ContractVerdictUpdate{
		ContractID: 42,
		Verdict:    model.ContractVerdictDone,
		CreatedBy:  7,
	})
	if err != nil {
		t.Fatalf("set verdict: %v", err)
	}

	want := []string{"upsert-verdict", "verdict-history", "request-generation", "commit"}
	assertCallOrder(t, calls, want)
}

func TestResetIndicatorWeightRequestsGenerationInsideTransaction(t *testing.T) {
	calls := []string{}
	tx := &generationTx{calls: &calls}
	txQueries := &generationQueries{calls: &calls}
	repo := NewRepository(
		generationTxSource{tx: tx},
		txQueries,
		func(pgx.Tx) Queries { return txQueries },
	)
	repo.indicatorWeightsDone = true

	_, err := repo.ResetIndicatorWeight(
		t.Context(),
		"price_deviation",
		config.ConfigSuspiciousContracts{},
	)
	if err != nil {
		t.Fatalf("reset indicator weight: %v", err)
	}

	want := []string{"reset-weight", "weight-history", "request-generation", "commit"}
	assertCallOrder(t, calls, want)
}

func TestRecalculationGenerationQueriesPreserveConcurrentRequests(t *testing.T) {
	query, err := os.ReadFile("../../../queries/suspicious_contracts.sql")
	if err != nil {
		t.Fatalf("read suspicious contracts queries: %v", err)
	}
	text := string(query)
	for _, required := range []string{
		"requested_generation = suspicious_recalculation_state.requested_generation + 1",
		"processed_generation = GREATEST(processed_generation, sqlc.arg('generation')::bigint)",
		"requested_generation >= sqlc.arg('generation')::bigint",
	} {
		if !strings.Contains(text, required) {
			t.Fatalf("generation query is missing %q", required)
		}
	}
}

func assertCallOrder(t *testing.T, got, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("calls = %v, want %v", got, want)
	}
	for idx := range want {
		if got[idx] != want[idx] {
			t.Fatalf("calls = %v, want %v", got, want)
		}
	}
}
