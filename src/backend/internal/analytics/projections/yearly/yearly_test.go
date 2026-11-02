package yearly_test

import (
	"errors"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/module"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/projections/yearly"
)

func TestRejectsAYearRangeThatIsNotOneOfWholeYearsInOrder(t *testing.T) {
	for name, params := range map[string]map[string]float64{
		"a fraction":         {"min_year": 2016.5, "max_year": 2026},
		"reversed":           {"min_year": 2026, "max_year": 2016},
		"no year":            {"min_year": 0, "max_year": 2026},
		"beyond four digits": {"min_year": 2016, "max_year": 10000},
	} {
		if _, err := yearly.New(nil, "t", params); !errors.Is(err, module.ErrInvalid) {
			t.Errorf("%s: want an invalid request, got %v", name, err)
		}
	}
	if _, err := yearly.New(nil, "t", map[string]float64{"min_year": 2016, "max_year": 2016}); err != nil {
		t.Errorf("a one-year range: %v", err)
	}
}
