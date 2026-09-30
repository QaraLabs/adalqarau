package suspiciouscontracts

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/jackc/pgx/v5"
)

func TestExecutionDetailsDatesAreRFC3339(t *testing.T) {
	databaseURL := os.Getenv("ADALQARAU_SCORE_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set ADALQARAU_SCORE_TEST_DATABASE_URL for PostgreSQL integration")
	}

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(ctx)

	tx, err := conn.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	const rootID, childID, actID = int64(999900001), int64(999900002), int64(999900003)
	_, err = tx.Exec(ctx, `
		INSERT INTO contracts (
			id, root_id, parent_id, customer_bin, supplier_bin, fin_year, trd_buy_id,
			ref_contract_status_id, crdate, deleted, fakt_trade_name, sign_date,
			ec_end_date, plan_exec_date, fakt_exec_date, contract_end_date, last_update_date
		) VALUES
			($1, $1, 0, 'customer', 'supplier', 2026, 999900010, 190, NOW(), 0,
			 'test', '2026-09-20 08:01:02+00', '2026-09-21 08:01:02+00',
			 '2026-09-22 08:01:02+00', '2026-09-23 08:01:02+00',
			 '2026-09-24 08:01:02+00', '2026-09-25 08:01:02+00'),
			($2, $1, $1, 'customer', 'supplier', 2026, 999900010, 190, NOW(), 0,
			 'test', '2026-09-26 08:01:02+00', NULL, NULL, NULL, NULL,
			 '2026-09-27 08:01:02+00');
	`, rootID, childID)
	if err != nil {
		t.Fatal(err)
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO contract_payments (contract_id, pay_date, pay_sum)
		VALUES ($1, '2026-09-28 08:01:02+00', 1)
	`, childID)
	if err != nil {
		t.Fatal(err)
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO acts (contract_id, type_act, id, akt_date)
		VALUES ($1, 'test', $2, '2026-09-29 08:01:02+00')
	`, childID, actID)
	if err != nil {
		t.Fatal(err)
	}

	queries := db.New(tx)
	root, err := queries.GetContractExecutionDetails(ctx, db.GetContractExecutionDetailsParams{
		ContractID: rootID,
	})
	if err != nil {
		t.Fatal(err)
	}
	assertRFC3339 := func(label, value string) {
		t.Helper()
		if _, parseErr := time.Parse(time.RFC3339, value); parseErr != nil {
			t.Errorf("%s = %q is not RFC3339: %v", label, value, parseErr)
		}
	}
	for label, value := range map[string]string{
		"signed_at":            root.SignedAt,
		"electronic_end_at":    root.ElectronicEndAt,
		"planned_execution_at": root.PlannedExecutionAt,
		"actual_execution_at":  root.ActualExecutionAt,
		"ended_at":             root.EndedAt,
	} {
		assertRFC3339(label, value)
	}

	amendments, err := queries.ListContractExecutionAmendments(ctx, db.ListContractExecutionAmendmentsParams{
		ChainRootID: rootID,
	})
	if err != nil {
		t.Fatal(err)
	}
	foundChild := false
	for _, amendment := range amendments {
		if amendment.ID == childID {
			foundChild = true
			assertRFC3339("amendment.signed_at", amendment.SignedAt)
			assertRFC3339("amendment.updated_at", amendment.UpdatedAt)
		}
	}
	if !foundChild {
		t.Fatal("child amendment not returned")
	}

	events, err := queries.ListContractExecutionEvents(ctx, db.ListContractExecutionEventsParams{
		ChainRootID: rootID,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 2 {
		t.Fatalf("got %d events, want payment and act", len(events))
	}
	for _, event := range events {
		assertRFC3339("event.date", event.EventDate)
	}
}
