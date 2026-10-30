package home

import (
	"context"
	"testing"

	homemodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/home"
	"github.com/stretchr/testify/require"
)

type protectedRepositoryStub struct {
	Repository
	result []homemodel.IndicatorYearData
}

func (r protectedRepositoryStub) GetProtectedIndicatorsByYear(
	context.Context,
	int32,
	int32,
	[]string,
) ([]homemodel.IndicatorYearData, error) {
	return r.result, nil
}

func TestGetProtectedIndicatorsByYearUsesRequiredRepositoryPort(t *testing.T) {
	t.Parallel()

	repositoryResult := []homemodel.IndicatorYearData{{
		Indicator: "indicator",
		Years:     []homemodel.YearCount{{Year: 2025, Count: 7}},
	}}
	want := []IndicatorYearData{{
		Indicator: "indicator",
		Years:     []YearCount{{Year: 2025, Count: 7}},
	}}
	repo := protectedRepositoryStub{result: repositoryResult}

	got, err := NewService(repo, nil, nil).GetProtectedIndicatorsByYear(t.Context(), 2024, 2025, []string{"indicator"})
	require.NoError(t, err)
	require.Equal(t, want, got)
}
