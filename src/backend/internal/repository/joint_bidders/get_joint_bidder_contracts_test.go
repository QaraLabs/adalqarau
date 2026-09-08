package jointbidders

import (
	"os"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"
)

func TestJointBidderContractsPeriod(t *testing.T) {
	dsn := os.Getenv("ANALYTICS_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("ANALYTICS_TEST_DATABASE_URL is not set")
	}
	ctx := t.Context()
	conn, err := pgx.Connect(ctx, dsn)
	require.NoError(t, err)
	defer conn.Close(ctx)
	tx, err := conn.Begin(ctx)
	require.NoError(t, err)
	defer func() { _ = tx.Rollback(ctx) }()
	_, err = tx.Exec(ctx, `
 CREATE TEMP TABLE contracts (
 id bigint, contract_sum double precision, fakt_sum double precision,
 root_id bigint, parent_id bigint, customer_bin text, supplier_bin text,
 crdate timestamp, last_update_date timestamp, fin_year integer,
 fakt_trade_name text, region_id integer, trd_buy_id bigint
 ) ON COMMIT DROP;
 CREATE TEMP TABLE tender_participants (trd_buy_id bigint, supplier_bin text) ON COMMIT DROP;
 INSERT INTO tender_participants VALUES (10,'a'),(10,'b'),(20,'a');
 INSERT INTO contracts VALUES
 (1,100,100,1,0,'customer','winner','2024-06-01',NULL,2024,'method',1,10),
 (2,100,100,1,1,'customer','winner','2024-12-01',NULL,2024,'method',1,10),
 (3,100,100,3,0,'customer','winner',NULL,NULL,2024,'method',1,10),
 (4,100,100,4,0,'customer','winner','2024-06-01',NULL,2024,'method',2,10),
 (5,100,100,5,0,'customer','winner','2024-06-01',NULL,2024,'method',1,20),
 (6,100,100,6,0,'customer','winner','2025-06-01',NULL,2025,'method',1,10);
 `)
	require.NoError(t, err)
	repo := NewRepository(db.New(tx))
	for _, tc := range []struct {
		name  string
		month *int32
		ids   []int64
	}{
		{"annual legacy", nil, []int64{2, 1, 3}},
		{"June", new(int32(6)), []int64{1}},
		{"unknown date", new(int32(0)), []int64{3}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			contracts, total, queryErr := repo.GetJointBidderContracts(ctx, []string{"a", "b"}, 2024, tc.month, []int32{1}, 20, 0)
			require.NoError(t, queryErr)
			require.Equal(t, int64(len(tc.ids)), total)
			var ids []int64
			for _, item := range contracts {
				ids = append(ids, item.ID)
			}
			require.Equal(t, tc.ids, ids)
		})
	}
}

func TestJointBidderYearsUsePublishedCounts(t *testing.T) {
	dsn := os.Getenv("ANALYTICS_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("ANALYTICS_TEST_DATABASE_URL is not set")
	}
	ctx := t.Context()
	conn, err := pgx.Connect(ctx, dsn)
	require.NoError(t, err)
	defer conn.Close(ctx)
	tx, err := conn.Begin(ctx)
	require.NoError(t, err)
	defer func() { _ = tx.Rollback(ctx) }()
	_, err = tx.Exec(ctx, `
 CREATE TEMP TABLE analytics_indicators_by_year (indicator text, fin_year integer, pending_count bigint) ON COMMIT DROP;
 INSERT INTO analytics_indicators_by_year VALUES
 ('JOINT_BIDDERS',2024,3),('JOINT_BIDDERS',2023,2),
 ('JOINT_BIDDERS',2025,0),('ANOMALOUS_PRICES',2026,4);
 `)
	require.NoError(t, err)
	years, err := db.New(tx).ListJointBiddersYears(ctx)
	require.NoError(t, err)
	require.Equal(t, []int32{2024, 2023}, years)
}
