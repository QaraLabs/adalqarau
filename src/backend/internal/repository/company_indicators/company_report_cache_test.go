package companyindicators

import (
	"context"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type userReportsQueries struct {
	Queries
}

func (userReportsQueries) ListUserCompanyReports(context.Context, string) ([]db.ListUserCompanyReportsRow, error) {
	return []db.ListUserCompanyReportsRow{{RegionsScope: "1,2"}}, nil
}

func TestListUserReportsPreservesAuthorizationScope(t *testing.T) {
	t.Parallel()
	repository := NewCompanyIndicatorsRepository(userReportsQueries{})
	reports, err := repository.ListUserReports(t.Context(), "report-user")
	require.NoError(t, err)
	require.Len(t, reports, 1)
	assert.Equal(t, "1,2", reports[0].RegionsScope)
}
