package activetenders

import (
	"context"
	"os"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHistoricalPricesPreserveScopeAndMissingCodes(t *testing.T) {
	dsn := os.Getenv("ANALYTICS_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("ANALYTICS_TEST_DATABASE_URL is not set")
	}
	conn, err := pgx.Connect(t.Context(), dsn)
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close(context.Background()) })
	_, err = conn.Exec(t.Context(), `
 CREATE TEMP TABLE active_tender_items (
  id bigint, tender_id bigint, lot_id bigint DEFAULT 0,
  name_ru text DEFAULT '', name_kk text DEFAULT '', enstru_code text, unit_code text,
  quantity double precision DEFAULT 0, amount numeric DEFAULT 0,
  PRIMARY KEY(tender_id,id,lot_id));
 CREATE TEMP TABLE contracts (id bigint PRIMARY KEY, region_id int, deleted int);
 CREATE TEMP TABLE contract_plans (
  contract_id bigint, ref_enstru_code text, ref_units_code text, price numeric,
  is_active int DEFAULT 1, is_deleted int DEFAULT 0, date_create timestamptz DEFAULT now());
 INSERT INTO active_tender_items(id,tender_id,enstru_code,unit_code) VALUES
 (1,1,'code','unit'), (2,1,'code','unit'), (3,1,'',''), (4,1,'missing','unit');
 INSERT INTO contracts VALUES (1,1,0),(2,2,0),(3,1,1);
 INSERT INTO contract_plans(contract_id,ref_enstru_code,ref_units_code,price) VALUES
 (1,'code','unit',10), (2,'code','unit',30), (3,'code','unit',100),
 (999,'code','unit',100), (1,'code','unit',0), (1,'','',999);
 INSERT INTO contract_plans(contract_id,ref_enstru_code,ref_units_code,price,is_active,is_deleted,date_create) VALUES
 (1,'code','unit',100,0,0,now()), (1,'code','unit',100,1,1,now()),
 (1,'code','unit',100,1,0,now()-interval '400 days');`)
	require.NoError(t, err)
	for _, test := range []struct {
		name    string
		all     bool
		regions []int32
		average float64
		found   bool
	}{
		{name: "national", all: true, average: 20, found: true},
		{name: "region one", regions: []int32{1}, average: 10, found: true},
		{name: "region two", regions: []int32{2}, average: 30, found: true},
		{name: "unassigned", regions: []int32{3}},
		{name: "missing scope"},
	} {
		t.Run(test.name, func(t *testing.T) {
			rows, listErr := db.New(conn).ListActiveTenderItems(t.Context(), db.ListActiveTenderItemsParams{
				TenderIds: []int64{1}, HistoryDays: 365, AllRegions: test.all, RegionIds: test.regions,
			})
			require.NoError(t, listErr)
			require.Len(t, rows, 4)
			for _, row := range rows[:2] {
				assert.Equal(t, test.average, row.HistoricalAveragePrice)
				assert.Equal(t, test.found, row.HasHistoricalAveragePrice)
			}
			for _, row := range rows[2:] {
				assert.Zero(t, row.HistoricalAveragePrice)
				assert.False(t, row.HasHistoricalAveragePrice)
			}
		})
	}
}
