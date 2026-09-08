package contractfragmentation

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
)

func TestFragmentationExactIDAndLegacyPrefixPostgres(t *testing.T) {
	dsn := os.Getenv("ANALYTICS_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("ANALYTICS_TEST_DATABASE_URL is not set")
	}
	ctx := t.Context()
	admin, err := pgxpool.New(ctx, dsn)
	require.NoError(t, err)
	name := fmt.Sprintf("fragmentation_search_%d", time.Now().UnixNano())
	_, err = admin.Exec(ctx, "CREATE DATABASE "+pgx.Identifier{name}.Sanitize())
	require.NoError(t, err)
	cfg, err := pgxpool.ParseConfig(dsn)
	require.NoError(t, err)
	cfg.ConnConfig.Database = name
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	require.NoError(t, err)
	t.Cleanup(func() {
		pool.Close()
		_, _ = admin.Exec(context.Background(), "DROP DATABASE "+pgx.Identifier{name}.Sanitize()+" WITH (FORCE)")
		admin.Close()
	})
	migrationDB := stdlib.OpenDB(*cfg.ConnConfig)
	provider, err := goose.NewProvider(goose.DialectPostgres, migrationDB, os.DirFS("../../../migrations"))
	require.NoError(t, err)
	_, err = provider.Up(ctx)
	require.NoError(t, err)
	require.NoError(t, migrationDB.Close())
	_, err = pool.Exec(ctx, `INSERT INTO indicators.contract_fragmentation(id,ref_enstru_code,year,region_id,contracts) VALUES
 (4479,'4479',2022,1,'[]'),(44790,'44790',2022,1,'[]'),(9000,'9000',2022,1,'[{"id":44799}]'),(44791,'44791',2022,1,'[]');
 UPDATE indicators.contract_fragmentation SET hidden=true WHERE id=44791;`)
	require.NoError(t, err)
	repo := NewRepository(db.New(pool))
	for _, tc := range []struct {
		name    string
		exact   *int64
		regions region.Regions
		years   []int32
		ids     []int64
	}{
		{"legacy prefix includes contract IDs", nil, nil, []int32{2022}, []int64{4479, 9000, 44790}},
		{"exact deep link", new(int64(4479)), nil, []int32{2022}, []int64{4479}},
		{"exact enforces region", new(int64(4479)), region.Regions{region.Almaty}, []int32{2022}, nil},
		{"exact enforces year", new(int64(4479)), nil, []int32{2023}, nil},
		{"hidden exact", new(int64(44791)), nil, []int32{2022}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			filter := export.GetIndicatorFilter{ExactID: tc.exact, SearchText: export.SortOption{ID: "4479"}, Years: tc.years, Regions: tc.regions, Limit: 20, SortCriteria: []string{"cf.id ASC"}}
			items, queryErr := repo.List(ctx, filter)
			require.NoError(t, queryErr)
			var ids []int64
			for _, item := range items {
				ids = append(ids, item.ID)
			}
			require.Equal(t, tc.ids, ids)
			count, queryErr := repo.Count(ctx, filter)
			require.NoError(t, queryErr)
			require.EqualValues(t, len(tc.ids), count)
			batch, queryErr := repo.ListExportBatch(ctx, filter, 0, 20)
			require.NoError(t, queryErr)
			var exported []int64
			for _, item := range batch {
				exported = append(exported, item.ID)
			}
			require.Equal(t, tc.ids, exported)
			filter.IsFetchAll = true
			all, queryErr := repo.List(ctx, filter)
			require.NoError(t, queryErr)
			require.Len(t, all, len(tc.ids))
		})
	}
}
