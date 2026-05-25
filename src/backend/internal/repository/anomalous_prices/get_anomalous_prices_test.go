package anomalous_prices

import (
	"strings"
	"testing"

	sq "github.com/Masterminds/squirrel"
)

func TestApplySearchFilter_IDMatchesIndicatorAndContractID(t *testing.T) {
	t.Parallel()

	repo := &Repository{}
	search := "2605463"
	variant := "ID"

	query := repo.applySearchFilter(
		sq.Select("ap.id").From("indicators.anomalous_prices ap"),
		&search,
		&variant,
	)

	sql, args, err := query.PlaceholderFormat(sq.Dollar).ToSql()
	if err != nil {
		t.Fatalf("ToSql() error = %v", err)
	}

	if !strings.Contains(sql, "ap.id =") {
		t.Fatalf("expected indicator id search in SQL, got %q", sql)
	}

	if !strings.Contains(sql, "ap.contract_id =") {
		t.Fatalf("expected contract id search in SQL, got %q", sql)
	}

	if len(args) != 2 {
		t.Fatalf("expected 2 args, got %d (%v)", len(args), args)
	}

	for i, arg := range args {
		if arg != int64(2605463) {
			t.Fatalf("arg %d = %v, want 2605463", i, arg)
		}
	}
}

func TestApplySearchFilter_IDFallsBackToTextSearch(t *testing.T) {
	t.Parallel()

	repo := &Repository{}
	search := "260A"
	variant := "ID"

	query := repo.applySearchFilter(
		sq.Select("ap.id").From("indicators.anomalous_prices ap"),
		&search,
		&variant,
	)

	sql, args, err := query.PlaceholderFormat(sq.Dollar).ToSql()
	if err != nil {
		t.Fatalf("ToSql() error = %v", err)
	}

	if !strings.Contains(sql, "CAST(ap.id AS TEXT) ILIKE") {
		t.Fatalf("expected indicator id text search in SQL, got %q", sql)
	}

	if !strings.Contains(sql, "CAST(ap.contract_id AS TEXT) ILIKE") {
		t.Fatalf("expected contract id text search in SQL, got %q", sql)
	}

	for i, arg := range args {
		if arg != "%260A%" {
			t.Fatalf("arg %d = %v, want %%260A%%", i, arg)
		}
	}
}

func TestApplyDeviationTypeFilterUsesDisplayedMedian(t *testing.T) {
	t.Parallel()

	repo := &Repository{}
	deviationType := 2

	query := repo.applyDeviationTypeFilter(
		sq.Select("ap.id").From("indicators.anomalous_prices ap"),
		&deviationType,
	)

	sql, _, err := query.PlaceholderFormat(sq.Dollar).ToSql()
	if err != nil {
		t.Fatalf("ToSql() error = %v", err)
	}

	want := "ap.actual_price < COALESCE(ap.goszakup_median_price, ap.enstru_median_price)"
	if !strings.Contains(sql, want) {
		t.Fatalf("expected displayed median filter %q in SQL, got %q", want, sql)
	}
}

func TestApplySortingDefaultUsesDisplayedDeviation(t *testing.T) {
	t.Parallel()

	repo := &Repository{}

	query := repo.applySorting(
		sq.Select("ap.id").From("indicators.anomalous_prices ap"),
		GetParams{},
	)

	sql, _, err := query.PlaceholderFormat(sq.Dollar).ToSql()
	if err != nil {
		t.Fatalf("ToSql() error = %v", err)
	}

	if strings.Contains(sql, "GREATEST") {
		t.Fatalf("expected displayed deviation sort, got %q", sql)
	}

	if !strings.Contains(sql, "ap.goszakup_median_price IS NOT NULL") {
		t.Fatalf("expected goszakup-first sort expression, got %q", sql)
	}
}
