package companyindicators

import (
	"fmt"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
)

func testCompanyRoadmapBINLookup(t *testing.T, pool *pgxpool.Pool) {
	ctx := t.Context()
	_, err := pool.Exec(ctx, `
INSERT INTO contracts(id, root_id, parent_id, customer_bin, supplier_bin) VALUES
 (910001, 910001, 0, '810000000001', '810000000002'),
 (910002, 910002, 0, '810000000001', '810000000003'),
 (910003, 910003, 0, '810000000004', '810000000005'),
 (910004, 910001, 910001, '810000000001', '810000000009');
`)
	require.NoError(t, err)
	for _, indicator := range []string{repeatedNeedKey, multiSupplierFragmentationKey} {
		_, err = pool.Exec(ctx, fmt.Sprintf(`
INSERT INTO indicators.%s(id, evidence_key, customer_bin, contract_ids, year, region_id, hidden) VALUES
 (910001, 'bin-lookup-1', '810000000001', ARRAY[910001,910001,910002,910004], 2026, 1, false),
 (910002, 'bin-lookup-2', '810000000001', ARRAY[910001], 2025, 2, false),
 (910003, 'bin-lookup-3', '810000000004', ARRAY[910003], 2026, 1, false),
 (910004, 'bin-lookup-4', '810000000001', ARRAY[910001], 2026, 1, true),
 (910005, 'bin-lookup-5', '810000000001', '{}', 2024, 1, false);
`, indicator))
		require.NoError(t, err)
	}
	q := db.New(pool)
	require.NoError(t, q.RefreshRegionalCompanySignals(ctx))
	for _, indicator := range []string{repeatedNeedKey, multiSupplierFragmentationKey} {
		for _, test := range []struct {
			name, bin string
			year      int32
			regions   []int32
			ids       []int64
		}{
			{"customer all years", "810000000001", 0, nil, []int64{910001, 910002, 910005}},
			{"supplier all years", "810000000002", 0, nil, []int64{910001, 910002}},
			{"second supplier", "810000000003", 2026, nil, []int64{910001}},
			{"customer year", "810000000001", 2026, nil, []int64{910001}},
			{"customer single supplier", "810000000001", 2025, nil, []int64{910002}},
			{"customer without contracts", "810000000001", 2024, nil, []int64{910005}},
			{"customer region", "810000000001", 2026, []int32{1}, []int64{910001}},
			{"supplier region", "810000000002", 0, []int32{2}, []int64{910002}},
			{"year outside region", "810000000002", 2025, []int32{1}, nil},
			{"unknown bin", "810000000000", 0, nil, nil},
			{"amendment supplier excluded", "810000000009", 0, nil, nil},
		} {
			t.Run(indicator+"/"+test.name, func(t *testing.T) {
				rows, queryErr := q.ListRoadmapCompanyAppearances(ctx, db.ListRoadmapCompanyAppearancesParams{
					Bin: test.bin, Indicator: indicator, Year: test.year,
					HasAllRegions: test.regions == nil, RegionIds: test.regions,
				})
				require.NoError(t, queryErr)
				var ids []int64
				var suppliers []string
				for _, row := range rows {
					ids = append(ids, row.ID)
					if row.ID == 910001 {
						suppliers = append(suppliers, row.SupplierBin)
					}
				}
				require.Equal(t, test.ids, ids)
				for _, row := range rows {
					if test.bin == "810000000002" || row.ID == 910002 {
						require.Equal(t, "810000000002", row.SupplierBin)
					}
					if row.ID == 910005 {
						require.Empty(t, row.SupplierBin)
					}
				}

				if test.bin == "810000000001" && len(suppliers) > 0 {
					// Multiple suppliers must not become duplicate appearances or an
					// arbitrary single counterparty. Details expose every participant.
					require.Equal(t, []string{""}, suppliers)
				}
			})
		}
		t.Run(indicator+"/distinct signal pagination", func(t *testing.T) {
			var count int64
			require.NoError(t, pool.QueryRow(ctx, `SELECT COUNT(DISTINCT signal_id)
				FROM analytics_company_regional_signals WHERE bin = $1 AND indicator = $2`,
				"810000000001", indicator).Scan(&count))
			require.EqualValues(t, 3, count)
			var ids []int64
			for offset := int64(0); offset <= count; offset++ {
				rows, queryErr := q.ListRoadmapCompanyAppearances(ctx, db.ListRoadmapCompanyAppearancesParams{
					Bin: "810000000001", Indicator: indicator, HasAllRegions: true,
					LimitCount: 1, OffsetCount: offset,
				})
				require.NoError(t, queryErr)
				if offset == count {
					require.Empty(t, rows)
				} else {
					require.Len(t, rows, 1)
					ids = append(ids, rows[0].ID)
				}
			}
			require.Equal(t, []int64{910001, 910002, 910005}, ids)
		})
	}
}
