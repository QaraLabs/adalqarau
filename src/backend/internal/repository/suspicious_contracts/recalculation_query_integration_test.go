package suspiciouscontracts

import (
	"context"
	"os"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	"github.com/jackc/pgx/v5"
)

func TestRecalculationQueryCountsDistinctBiddersAndRootContracts(t *testing.T) {
	url := os.Getenv("ADALQARAU_SCORE_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("set ADALQARAU_SCORE_TEST_DATABASE_URL for PostgreSQL integration")
	}
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(ctx)
	tx, err := conn.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	_, err = tx.Exec(ctx, `
		INSERT INTO contracts (id, root_id, parent_id, customer_bin, supplier_bin, fin_year,
			trd_buy_id, ref_contract_status_id, crdate, deleted, fakt_trade_name) VALUES
			(900001, 900001, 0, 'customer', 'supplier', 2026, 810001, 190, NOW(), 0, 'Открытый конкурс'),
			(900002, 900002, 0, 'customer', 'supplier', 2026, 810002, 190, NOW(), 0, 'Из одного источника путем прямого заключения договора'),
			(900003, 900001, 900001, 'customer', 'supplier', 2026, 810001, 190, NOW(), 0, 'Открытый конкурс');
		INSERT INTO tender_participants (id, trd_buy_id, supplier_id, supplier_bin) VALUES
			(910001, 810001, 1, 'supplier'),
			(910002, 810001, 1, 'supplier'),
			(910003, 810001, 2, 'other');
		INSERT INTO tender_participant_sync_queue (trd_buy_id, status) VALUES
			(810001, 'completed'), (810002, 'completed');
	`)
	if err != nil {
		t.Fatal(err)
	}
	q := db.New(tx)
	params := db.ListSuspiciousRecalcCandidatesWithPartnershipParams{
		UsePreventive: true, PreventiveStatusIds: []int64{190}, LimitCount: 10,
		CompetitiveTradeMethods: indicator.CompetitiveTradeMethods(),
	}
	withPartnership, err := q.ListSuspiciousRecalcCandidatesWithPartnership(ctx, params)
	if err != nil {
		t.Fatal(err)
	}
	withoutPartnership, err := q.ListSuspiciousRecalcCandidatesWithoutPartnership(
		ctx, db.ListSuspiciousRecalcCandidatesWithoutPartnershipParams(params),
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(withPartnership) != 2 || len(withoutPartnership) != 2 {
		t.Fatalf("expected two root contracts, got %d and %d", len(withPartnership), len(withoutPartnership))
	}
	for _, row := range withPartnership {
		if row.ID == 900001 && (row.ParticipantCount != 2 || row.SiblingsCount != 1) {
			t.Fatalf("competitive root: %+v", row)
		}
		if row.ID == 900002 && row.ParticipantCount != 0 {
			t.Fatalf("direct award has competition data: %+v", row)
		}
	}
	for _, row := range withoutPartnership {
		if row.ID == 900001 && (row.ParticipantCount != 2 || row.SiblingsCount != 1) {
			t.Fatalf("competitive root without partnership: %+v", row)
		}
		if row.ID == 900002 && row.ParticipantCount != 0 {
			t.Fatalf("direct award without partnership has competition data: %+v", row)
		}
	}

	_, err = tx.Exec(ctx, `INSERT INTO suspicious_contract_scores
		(contract_id, score, risk_level, algorithm_version) VALUES (900001, 31, 'low', 1)`)
	if err != nil {
		t.Fatal(err)
	}
	batch := []byte(`[{"contract_id":900001,"score":31,"risk_level":"low","factor_breakdown":[{"factor":"low_competition","weight":0.31,"value":100,"contribution":31,"available":true}],"top_reasons":["Единственный участник закупки"]}]`)
	for range 2 {
		if err = q.UpsertSuspiciousContractScoresBatch(ctx, batch); err != nil {
			t.Fatal(err)
		}
	}
	var version, historyCount int
	if err = tx.QueryRow(ctx, `SELECT algorithm_version FROM suspicious_contract_scores WHERE contract_id = 900001`).Scan(&version); err != nil {
		t.Fatal(err)
	}
	if err = tx.QueryRow(ctx, `SELECT COUNT(*) FROM suspicious_contract_score_history WHERE contract_id = 900001`).Scan(&historyCount); err != nil {
		t.Fatal(err)
	}
	if version != 2 || historyCount != 1 {
		t.Fatalf("version=%d history=%d, want version2 and one transition event", version, historyCount)
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO suspicious_contract_scores (contract_id, score, risk_level, algorithm_version)
		VALUES (900002, 42, 'low', 2);
		INSERT INTO suspicious_contract_score_history (contract_id, score, risk_level, algorithm_version, calculated_at)
		VALUES (900002, 42, 'low', 2, DATE_TRUNC('month', NOW()) - INTERVAL '1 day');
	`)
	if err != nil {
		t.Fatal(err)
	}
	monthlyBatch := []byte(`[{"contract_id":900002,"score":42,"risk_level":"low","factor_breakdown":[],"top_reasons":[]}]`)
	for range 2 {
		if err = q.UpsertSuspiciousContractScoresBatch(ctx, monthlyBatch); err != nil {
			t.Fatal(err)
		}
	}
	if err = tx.QueryRow(ctx, `SELECT COUNT(*) FROM suspicious_contract_score_history WHERE contract_id = 900002`).Scan(&historyCount); err != nil {
		t.Fatal(err)
	}
	if historyCount != 2 {
		t.Fatalf("stable score should have one monthly observation: got %d total", historyCount)
	}
	if _, err = tx.Exec(ctx, `UPDATE contracts SET deleted = 1 WHERE id = 900001`); err != nil {
		t.Fatal(err)
	}
	if err = q.DeleteSuspiciousScoresOutsidePreventiveStatuses(ctx, []int64{190}); err != nil {
		t.Fatal(err)
	}
	var scoreCount int
	if err = tx.QueryRow(ctx, `SELECT COUNT(*) FROM suspicious_contract_scores WHERE contract_id = 900001`).Scan(&scoreCount); err != nil {
		t.Fatal(err)
	}
	if scoreCount != 0 {
		t.Fatalf("deleted root retained score: %d", scoreCount)
	}
}
