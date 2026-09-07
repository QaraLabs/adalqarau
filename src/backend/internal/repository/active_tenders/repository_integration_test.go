package activetenders

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	model "github.com/QaraLabs/adalqarau/src/backend/internal/model/active_tenders"
	"github.com/jackc/pgx/v5"
)

func TestReplaceWindowPreservesPlanAndLotIdentities(t *testing.T) {
	dsn := os.Getenv("ANALYTICS_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("ANALYTICS_TEST_DATABASE_URL is not set")
	}
	conn, err := pgx.Connect(t.Context(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close(context.Background()) })
	schema := pgx.Identifier{fmt.Sprintf("active_tender_identity_%d", time.Now().UnixNano())}.Sanitize()
	if _, err = conn.Exec(t.Context(), "CREATE SCHEMA "+schema+"; SET search_path TO "+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = conn.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE") })
	initial, err := os.ReadFile("../../../migrations/20260904180000_add_active_tenders.sql")
	if err != nil {
		t.Fatal(err)
	}
	// Use the released table DDL; role/config seeds are unrelated to item identity.
	if _, err = conn.Exec(t.Context(), strings.SplitN(string(initial), "INSERT INTO user_roles", 2)[0]); err != nil {
		t.Fatal(err)
	}
	if _, err = conn.Exec(t.Context(), `
		INSERT INTO active_tenders (id,number,published_at,application_deadline,status_id)
		VALUES (1,'1',now(),now()+interval '1 day',210);
		INSERT INTO active_tender_items (id,tender_id,name_ru) VALUES (99,1,'Existing plan');`); err != nil {
		t.Fatal(err)
	}
	migration, err := os.ReadFile("../../../migrations/20260907190000_preserve_active_tender_lots.sql")
	if err != nil {
		t.Fatal(err)
	}
	// Execute the NO TRANSACTION migration as separate statements, as Goose does.
	for statement := range strings.SplitSeq(string(migration), ";") {
		if strings.TrimSpace(statement) == "" {
			continue
		}
		if _, err = conn.Exec(t.Context(), statement); err != nil {
			t.Fatal(err)
		}
	}
	var lotID int64
	if err = conn.QueryRow(t.Context(), "SELECT lot_id FROM active_tender_items WHERE id=99").Scan(&lotID); err != nil || lotID != 0 {
		t.Fatalf("migration changed existing plan identity: lotID=%d, err=%v", lotID, err)
	}
	tx, err := conn.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tx.Rollback(context.Background()) })
	repo := NewRepository(tx, db.New(tx), func(tx pgx.Tx) Queries { return db.New(tx) })
	now := time.Now()
	tenders := []model.Tender{
		{ID: 1, Number: "1", PublishedAt: now, Deadline: now.Add(time.Hour), StatusID: 210, Items: []model.Item{
			{ID: 99, TenderID: 1, NameRu: "Plan", Quantity: 2, Amount: 30},
			{ID: 99, LotID: 99, TenderID: 1, NameRu: "Lot", Quantity: 3, Amount: 45},
		}},
		{ID: 2, Number: "2", PublishedAt: now, Deadline: now.Add(time.Hour), StatusID: 210, Items: []model.Item{
			{ID: 99, TenderID: 2, NameRu: "Reused plan"},
		}},
	}
	if err = repo.ReplaceWindow(t.Context(), now.Add(-time.Hour), tenders); err != nil {
		t.Fatal(err)
	}
	var count int
	if err = tx.QueryRow(t.Context(), "SELECT count(*) FROM active_tender_items WHERE id=99").Scan(&count); err != nil || count != 3 {
		t.Fatalf("plan/lot or cross-tender identity collision: count=%d, err=%v", count, err)
	}
	// An invalid replacement must roll back both item deletion and partial inserts.
	tenders[0].Items = append(tenders[0].Items, tenders[0].Items[0])
	if err = repo.ReplaceWindow(t.Context(), now.Add(-time.Hour), tenders); err == nil {
		t.Fatal("duplicate identity accepted")
	}
	if err = tx.QueryRow(t.Context(), "SELECT count(*) FROM active_tender_items WHERE id=99").Scan(&count); err != nil || count != 3 {
		t.Fatalf("failed replacement changed the snapshot: count=%d, err=%v", count, err)
	}
}
