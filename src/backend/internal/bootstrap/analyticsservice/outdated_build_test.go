package analyticsservice_test

import (
	"context"
	"errors"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/adapter/analytics"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/chdb"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	suspiciouscontracts "github.com/QaraLabs/adalqarau/src/backend/internal/model/suspicious_contracts"
)

// columnsAfter307 are the columns of today's builds that a build computed by
// backend 3.0.7 does not have.
var columnsAfter307 = map[string][]string{
	"anomalous_prices": {
		"goszakup_lower_quartile", "goszakup_upper_quartile", "goszakup_boundary_price",
		"signed_version", "median_signed_version",
	},
	"suspicious_contracts":               {"reason_details"},
	"shared_supplier_contact_dimensions": {"supplier_present"},
}

// After a deploy the published build is still the one of the previous release.
// What it can answer it answers; a read that needs more says that a new build
// is needed, and works once there is one.
func TestReadsOfABuildOfThePreviousRelease(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	c := startAnalytics(t, 3)
	c.ingestContracts(t, rootContract(1, 200_000))
	c.publish(t, "previous")

	db, err := chdb.Open(ctx, c.database)
	if err != nil {
		t.Fatalf("open clickhouse: %v", err)
	}
	defer func() { _ = db.Close() }()
	for table, columns := range columnsAfter307 {
		for _, column := range columns {
			statement := db.Render("ALTER TABLE ${build}."+table+" DROP COLUMN "+column, "previous")
			if err = db.Exec(ctx, statement); err != nil {
				t.Fatalf("remove %s.%s: %v", table, column, err)
			}
		}
	}

	api, err := analytics.NewClient(c.baseURL, testToken)
	if err != nil {
		t.Fatalf("new client: %v", err)
	}
	page := export.GetIndicatorFilter{Limit: 10}
	twoRegions := region.Regions{region.FromInt32(1), region.FromInt32(2)}
	needNewLayout := map[string]func() error{
		"price list": func() error {
			_, _, listErr := api.AnomalousPricesReads().List(ctx, export.AnomalousPriceCriteria{})
			return listErr
		},
		"price export": func() error {
			return api.AnomalousPricesReads().StreamForExport(ctx, export.AnomalousPriceCriteria{}, 10,
				func([]export.AnomalousPrice) error { return nil })
		},
		"suspicious contracts": func() error {
			_, _, _, listErr := api.SuspiciousContractReads().ListContracts(ctx, suspiciouscontracts.ListFilter{}, nil, nil)
			return listErr
		},
		"overview of two regions": func() error {
			_, summaryErr := api.HomeReads().GetIndicatorsSummary(ctx, twoRegions, 2025)
			return summaryErr
		},
	}

	outdated, err := api.PublishedBuildOutdated(ctx)
	if err != nil || !outdated {
		t.Fatalf("outdated = %t, %v; want true", outdated, err)
	}
	for name, read := range needNewLayout {
		if err = read(); !errors.Is(err, apperror.ErrAnalyticsOutdated) {
			t.Errorf("%s of the old build: got %v, want ErrAnalyticsOutdated", name, err)
		}
	}
	found, err := api.SuperDumpingReads().List(ctx, page)
	if err != nil || len(found) != 1 {
		t.Errorf("a list the old build can answer: %d rows, %v; want 1", len(found), err)
	}

	c.publish(t, "current")
	outdated, err = api.PublishedBuildOutdated(ctx)
	if err != nil || outdated {
		t.Errorf("outdated = %t, %v after a build of this release; want false", outdated, err)
	}
	for name, read := range needNewLayout {
		if err = read(); err != nil {
			t.Errorf("%s of the new build: %v", name, err)
		}
	}
}
