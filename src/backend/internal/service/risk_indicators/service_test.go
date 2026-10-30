package riskindicators

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	indicatormodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
)

// fakeAccess grants or denies every admin-only indicator.
type fakeAccess struct {
	allowed bool
	calls   int
}

func (a *fakeAccess) CanAccess(context.Context, []int32, string) (bool, error) {
	a.calls++
	return a.allowed, nil
}

func (a *fakeAccess) CheckAccessFlags(context.Context, []int32) ([]indicatormodel.AccessFlag, error) {
	a.calls++
	return nil, nil
}

// fakeReads records which reads were made.
type fakeReads struct {
	Repository
	roadmapCalls  int
	comparisonErr error
}

func (r *fakeReads) ListRoadmapSignals(context.Context, string, indicatormodel.RiskListFilter) ([]indicatormodel.RoadmapSignal, int64, error) {
	r.roadmapCalls++
	return nil, 0, nil
}

func (r *fakeReads) GetUnitQuantityComparison(
	context.Context, int64, int32, int32, []int32,
) (indicatormodel.UnitQuantityAnomaly, []indicatormodel.UnitQuantityComparisonPosition, int64, error) {
	return indicatormodel.UnitQuantityAnomaly{}, nil, 0, r.comparisonErr
}

func (*fakeReads) LastUpdated(context.Context, string) (*time.Time, error) { return nil, nil }

func contextWithRoles(t *testing.T, roles auth.UserRoles) context.Context {
	t.Helper()
	return context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
		UserID: 1, Username: "viewer", Roles: roles,
		Regions: region.Regions{region.Unspecified},
	})
}

func TestUnitQuantityComparisonMapsMissingAnomalyToNotFound(t *testing.T) {
	t.Parallel()

	service := NewService(&fakeAccess{allowed: true}, &fakeReads{comparisonErr: indicatormodel.ErrRiskIndicatorNotFound})

	_, _, _, err := service.GetUnitQuantityAnomalyComparison(
		contextWithRoles(t, auth.UserRoles{auth.UserRoleAdmin}), 1, 1, 50, []int32{1},
	)

	require.Error(t, err)
	var applicationError *apperror.Error
	require.ErrorAs(t, err, &applicationError)
	assert.Equal(t, apperror.CategoryNotFound, applicationError.Category())
	assert.Equal(t, apperror.ReasonAnomalyNotFound, applicationError.Reason())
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

func TestRoadmapIndicatorWhitelist(t *testing.T) {
	t.Parallel()

	for _, indicator := range []string{
		indicatormodel.KeyDirectAwardConcentration,
		indicatormodel.KeyRepeatedNeed,
		indicatormodel.KeyMultiSupplierFragmentation,
		indicatormodel.KeyPaymentWithoutAct,
		indicatormodel.KeySharedSupplierContacts,
		indicatormodel.KeyAnomalousPrepayment,
	} {
		assert.True(t, isRoadmapIndicator(indicator))
	}
	assert.False(t, isRoadmapIndicator("seasonal_year_end_spike"))
}

func TestListRoadmapSignalsIsAvailableWithoutFeatureFlag(t *testing.T) {
	t.Parallel()

	for _, roles := range []auth.UserRoles{
		{auth.UserRoleUser},
		{auth.UserRoleAdmin},
	} {
		reads := &fakeReads{}
		service := NewService(&fakeAccess{}, reads)

		_, _, err := service.ListRoadmapSignals(
			contextWithRoles(t, roles),
			indicatormodel.KeyDirectAwardConcentration,
			ListFilter{Page: 1, Limit: 20},
		)

		require.NoError(t, err)
		assert.Equal(t, 1, reads.roadmapCalls)
	}
}

func TestPublicRiskIndicatorsDoNotRequireFeatureFlags(t *testing.T) {
	t.Parallel()

	access := &fakeAccess{}
	service := NewService(access, &fakeReads{})
	for _, definition := range indicatormodel.Catalog() {
		if definition.Access != indicatormodel.AccessPublic || definition.JobName == "" {
			continue
		}
		require.NoError(t, service.ensureIndicatorAccess(t.Context(), definition.JobName))
	}
	assert.Zero(t, access.calls)
}
