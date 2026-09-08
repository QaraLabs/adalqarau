package companyindicators

import (
	"context"
	"os"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"
)

func TestMergeActiveStandaloneYearlyCounts(t *testing.T) {
	active := companyIndicatorCountsRow{
		Year: 2026, SeasonalYearEndSpike: 1, DuplicatePlanCosts: 2,
		UnitQuantityAnomalies: 3, DirectAwardConcentration: 4, RepeatedNeed: 5,
		MultiSupplierFragmentation: 6, PaymentWithoutAct: 7,
		SharedSupplierContacts: 8, AnomalousPrepayment: 9, TotalCount: 45,
	}
	for _, existing := range []bool{false, true} {
		var yearly []companyIndicatorCountsRow
		want := active
		if existing {
			yearly = []companyIndicatorCountsRow{{Year: 2026, SuperDumping: 10, TotalCount: 10}}
			want.SuperDumping = 10
			want.TotalCount += 10
		}
		contacts := companyIndicatorCountsRow{SharedSupplierContacts: 1, TotalCount: 1}
		rows := mergeActiveStandaloneYearlyCounts(yearly, map[int32]companyIndicatorCountsRow{
			2026: active, 0: contacts,
		})
		require.Equal(t, []companyIndicatorCountsRow{want, contacts}, rows)
	}
}

func TestCompanyStandaloneYearlyCountsPostgres(t *testing.T) {
	dsn := os.Getenv("ANALYTICS_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("ANALYTICS_TEST_DATABASE_URL is not set")
	}
	ctx := t.Context()
	conn, err := pgx.Connect(ctx, dsn)
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close(context.Background()) })
	// Shadow the projection for this connection only; exercise its duplicated
	// region/year dimensions without changing a published database snapshot.
	_, err = conn.Exec(ctx, `
CREATE TEMP TABLE analytics_company_regional_signals (
 bin text, indicator text, signal_id bigint, year int, region_id int
);
INSERT INTO analytics_company_regional_signals
SELECT '111111111111', indicator, 1, 2026, region_id
FROM unnest(ARRAY['seasonal_year_end_spike', 'duplicate_plan_costs',
 'unit_quantity_anomalies', 'direct_award_concentration', 'repeated_need',
 'multi_supplier_fragmentation', 'payment_without_act',
 'shared_supplier_contacts', 'anomalous_prepayment']) indicator
CROSS JOIN generate_series(1, 2) region_id;
INSERT INTO analytics_company_regional_signals VALUES
 ('111111111111', 'shared_supplier_contacts', 1, 2025, 1),
 ('111111111111', 'shared_supplier_contacts', 2, 2025, 1),
 ('111111111111', 'repeated_need', 2, 2025, 1),
 ('111111111111', 'super_dumping', 1, 2026, 1),
 ('222222222222', 'repeated_need', 3, 2026, 1);
`)
	require.NoError(t, err)
	repository := NewCompanyIndicatorsRepository(db.New(conn))
	aggregate, yearly, err := repository.getActiveStandaloneIndicatorCounts(ctx, "111111111111")
	require.NoError(t, err)
	require.Equal(t, companyIndicatorCountsRow{
		SeasonalYearEndSpike: 1, DuplicatePlanCosts: 1, UnitQuantityAnomalies: 1,
		DirectAwardConcentration: 1, RepeatedNeed: 2, MultiSupplierFragmentation: 1,
		PaymentWithoutAct: 1, SharedSupplierContacts: 2, AnomalousPrepayment: 1, TotalCount: 11,
	}, aggregate)
	require.Len(t, yearly, 3)
	require.Equal(t, companyIndicatorCountsRow{SharedSupplierContacts: 2, TotalCount: 2}, yearly[0])
	require.Equal(t, companyIndicatorCountsRow{Year: 2025, RepeatedNeed: 1, TotalCount: 1}, yearly[2025])
	require.Equal(t, int32(8), yearly[2026].TotalCount)
	require.Zero(t, yearly[2026].SharedSupplierContacts)
}
