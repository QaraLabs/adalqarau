package riskindicators

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"connectrpc.com/connect"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

type unexpectedRiskIndicatorDB struct {
	calls int
}

func (d *unexpectedRiskIndicatorDB) Exec(
	context.Context,
	string,
	...interface{},
) (pgconn.CommandTag, error) {
	d.calls++
	return pgconn.CommandTag{}, errors.New("unexpected Exec")
}

func (d *unexpectedRiskIndicatorDB) Query(
	context.Context,
	string,
	...interface{},
) (pgx.Rows, error) {
	d.calls++
	return nil, errors.New("unexpected Query")
}

func (d *unexpectedRiskIndicatorDB) QueryRow(
	context.Context,
	string,
	...interface{},
) pgx.Row {
	d.calls++
	return unexpectedRiskIndicatorRow{}
}

type unexpectedRiskIndicatorRow struct{}

func (unexpectedRiskIndicatorRow) Scan(...any) error {
	return errors.New("unexpected Scan")
}

func TestSelectListSortRejectsUnsupportedFields(t *testing.T) {
	t.Parallel()

	field, asc := selectListSort(ListFilter{
		SortField: "DROP TABLE",
		SortAsc:   true,
		HasSort:   true,
	}, map[string]string{"ID": "ID"})

	assert.Nil(t, field)
	assert.Nil(t, asc)
}

func TestSelectListSortReturnsSupportedField(t *testing.T) {
	t.Parallel()

	field, asc := selectListSort(ListFilter{
		SortField: "UNIT_PRICE",
		SortAsc:   false,
		HasSort:   true,
	}, map[string]string{"UNIT_PRICE": "UNIT_PRICE"})

	require.NotNil(t, field)
	require.NotNil(t, asc)
	assert.Equal(t, "UNIT_PRICE", *field)
	assert.False(t, *asc)
}

func TestAdminGatedRiskIndicatorPathsRejectNonAdminsBeforeFeatureFlags(t *testing.T) {
	t.Parallel()

	paths := []struct {
		name string
		call func(context.Context, *Service) error
	}{
		{name: "seasonal list", call: func(ctx context.Context, service *Service) error {
			_, _, _, err := service.ListSeasonalYearEndSpikes(ctx, ListFilter{})
			return err
		}},
		{name: "seasonal years", call: func(ctx context.Context, service *Service) error {
			_, err := service.ListSeasonalYearEndSpikeYears(ctx)
			return err
		}},
		{name: "seasonal process", call: func(ctx context.Context, service *Service) error {
			_, _, err := service.ProcessSeasonalYearEndSpikes(ctx)
			return err
		}},
		{name: "seasonal update", call: func(ctx context.Context, service *Service) error {
			return service.UpdateSeasonalYearEndSpike(ctx, UpdateRequest{})
		}},
		{name: "duplicate list", call: func(ctx context.Context, service *Service) error {
			_, _, _, err := service.ListDuplicatePlanCosts(ctx, ListFilter{})
			return err
		}},
		{name: "duplicate years", call: func(ctx context.Context, service *Service) error {
			_, err := service.ListDuplicatePlanCostYears(ctx)
			return err
		}},
		{name: "duplicate process", call: func(ctx context.Context, service *Service) error {
			_, _, err := service.ProcessDuplicatePlanCosts(ctx)
			return err
		}},
		{name: "duplicate update", call: func(ctx context.Context, service *Service) error {
			return service.UpdateDuplicatePlanCost(ctx, UpdateRequest{})
		}},
		{name: "unit quantity list", call: func(ctx context.Context, service *Service) error {
			_, _, _, err := service.ListUnitQuantityAnomalies(ctx, ListFilter{})
			return err
		}},
		{name: "unit quantity years", call: func(ctx context.Context, service *Service) error {
			_, err := service.ListUnitQuantityAnomalyYears(ctx)
			return err
		}},
		{name: "unit quantity process", call: func(ctx context.Context, service *Service) error {
			_, _, err := service.ProcessUnitQuantityAnomalies(ctx)
			return err
		}},
		{name: "unit quantity update", call: func(ctx context.Context, service *Service) error {
			return service.UpdateUnitQuantityAnomaly(ctx, UpdateRequest{})
		}},
	}
	roleCases := []struct {
		name string
		role auth.UserRole
	}{
		{name: "enabled explicitly for user", role: auth.UserRoleUser},
		{name: "enabled with empty roles for user", role: auth.UserRoleUser},
		{name: "enabled explicitly for viewer", role: auth.UserRoleViewer},
		{name: "enabled with empty roles for viewer", role: auth.UserRoleViewer},
	}

	for _, roleCase := range roleCases {
		for _, path := range paths {
			t.Run(roleCase.name+"/"+path.name, func(t *testing.T) {
				t.Parallel()

				database := &unexpectedRiskIndicatorDB{}
				service := NewService(db.New(database), nil)
				ctx := context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
					UserID: 1, Username: "non-admin", Roles: auth.UserRoles{roleCase.role},
				})

				err := path.call(ctx, service)

				require.Error(t, err)
				var humanErr *human_error.HumanError
				require.ErrorAs(t, err, &humanErr)
				assert.Equal(t, connect.CodePermissionDenied, humanErr.ConnectCode())
				assert.Equal(t, human_error.MsgAccessDeniedAdminRequired, humanErr.Description())
				assert.Zero(t, database.calls, "feature flag query must not run for non-admin")
			})
		}
	}
}

func TestRiskIndicatorProcessingSQLContracts(t *testing.T) {
	t.Parallel()

	query, err := os.ReadFile("../../../queries/risk_indicators.sql")
	require.NoError(t, err)
	sql := string(query)

	assert.Contains(t, sql, "p.pay_date AT TIME ZONE 'Asia/Almaty'")
	assert.Contains(t, sql, "p.pay_date >= DATE '2000-01-01'")
	assert.Contains(t, sql, "p.pay_date < CURRENT_DATE + INTERVAL '1 day'")
	assert.Contains(t, sql, "COALESCE(cp.is_deleted, 0) = 0")
	assert.Contains(t, sql, "COALESCE(cp.is_active, 1) <> 0")
	assert.Contains(t, sql, "SUM(plan_sum) AS duplicate_sum")
	assert.NotContains(
		t,
		sql,
		"WHERE c.ref_contract_year_type_id = 1\n        AND c.ref_contract_type_id = 1\n        AND c.contract_sum > 0\n        AND c.crdate IS NOT NULL\n    ORDER BY c.root_id",
	)
	assert.Equal(
		t,
		3,
		strings.Count(sql, "(SELECT COUNT(*) FROM valid)::bigint AS processed_count"),
	)
}

func TestEvidenceListParsesProcessingEvidenceArrays(t *testing.T) {
	t.Parallel()

	raw := []byte(
		`[{"contract_id":42,"contract_plan_id":7,"ref_enstru_code":"123","ref_enstru_name":"Cable","ref_units_code":"M","plan_quantity":1000,"plan_price":25,"plan_sum":25000,"prepayment":5000,"plan_created_at":"2026-01-02"}]`,
	)

	items := evidenceList(raw)

	require.Len(t, items, 1)
	item := items[0]
	assert.Equal(t, int64(42), item.GetContractId())
	assert.Equal(t, int64(7), item.GetContractPlanId())
	assert.Equal(t, "123", item.GetRefEnstruCode())
	assert.Equal(t, "Cable", item.GetRefEnstruName())
	assert.Equal(t, "M", item.GetRefUnitsCode())
	assert.Equal(t, 1000.0, item.GetPlanQuantity())
	assert.Equal(t, 25.0, item.GetPlanPrice())
	assert.Equal(t, 25000.0, item.GetPlanSum())
	assert.Equal(t, 5000.0, item.GetPrepayment())
}

func TestDuplicatePriceUsesTotalDuplicateCost(t *testing.T) {
	t.Parallel()

	assert.Equal(t, 12500.0, duplicatePrice(25000, 2))
	assert.Zero(t, duplicatePrice(25000, 0))
}
