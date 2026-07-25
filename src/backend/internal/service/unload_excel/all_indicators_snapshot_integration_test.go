package unloadexcel

import (
	"context"
	"fmt"
	"io"
	"os"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/adapter/excel"
	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	modelcontract "github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	acceleratedpaymentsrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/accelerated_payments"
	contractrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/contract"
	contractdiffrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/contract_sum_increase"
	minimaldumpingrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/minimal_dumping"
	partnershiprepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/partnership_intensity"
	superdumpingrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/super_dumping"
	unloadexcelrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/unload_excel"
	serviceproblematic "github.com/QaraLabs/adalqarau/src/backend/internal/service/accelerated_payments"
	servicecontract "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract"
	servicecontractdiff "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract_sum_increase"
	serviceminimaldumping "github.com/QaraLabs/adalqarau/src/backend/internal/service/minimal_dumping"
	servicepair "github.com/QaraLabs/adalqarau/src/backend/internal/service/partnership_intensity"
	servicedumping "github.com/QaraLabs/adalqarau/src/backend/internal/service/super_dumping"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const allIndicatorsIntegrationRows = 4005

func TestAllIndicatorsSnapshotSurvivesConcurrentMutationWithoutMissingOrDuplicateRows(t *testing.T) {
	databaseURL := os.Getenv("ALL_INDICATORS_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("ALL_INDICATORS_TEST_DATABASE_URL is not set")
	}

	pool := createAllIndicatorsIntegrationDatabase(t, databaseURL)
	createAllIndicatorsIntegrationFixture(t, pool)
	queries := db.New(pool)
	service := &Service{
		contractDiff: servicecontractdiff.NewContractDiffService(contractdiffrepo.NewRepository(queries), nil, nil, nil, nil),
		customerSupplierPair: servicepair.NewCustomerSupplierPairService(
			partnershiprepo.NewRepository(queries), nil, nil, nil, nil,
		),
		problematicContracts: serviceproblematic.NewProblematicContractService(
			acceleratedpaymentsrepo.NewRepository(queries), nil, nil, nil, nil,
		),
		dumpingContracts: servicedumping.NewDumpingContractsService(superdumpingrepo.NewRepository(queries), nil, nil, nil, nil),
		minimalDumpingContracts: serviceminimaldumping.NewMinimalDumpingContractsService(
			minimaldumpingrepo.NewRepository(queries), nil, nil, nil, nil,
		),
		contract: servicecontract.NewContractService(
			contractrepo.NewRepository(queries, pool, func(tx pgx.Tx) contractrepo.Queries { return db.New(tx) }),
			nil,
		),
	}
	spoolBudget := newAllIndicatorsIntegrationSpoolBudget(t)
	service.WithAllIndicatorsSnapshot(
		newAllIndicatorsSnapshotOpener(pool),
		spoolBudget,
	)

	requests := planAllIndicatorsRequests(export.GetIndicatorFilter{
		Year: 2024, Regions: region.Regions{region.Region(1)},
	})
	sources, closeSnapshot, err := service.openAllIndicatorsSources(t.Context(), requests)
	require.NoError(t, err)
	defer func() { require.NoError(t, closeSnapshot()) }()

	mutated := false
	contractDiffIDs := collectIntegrationIDs(t, t.Context(), sources.ContractDiffs, func(batch []analysis.ContractDiff) {
		if mutated {
			return
		}
		mutated = true
		mutateAllIndicatorsIntegrationFixture(t, pool)
	})
	require.True(t, mutated)
	pairIDs := collectIntegrationIDs(t, t.Context(), sources.CustomerSupplierPairs, nil)
	problematicIDs := collectIntegrationIDs(t, t.Context(), sources.ProblematicContracts, nil)
	dumpingIDs := collectIntegrationIDs(t, t.Context(), sources.DumpingContracts, nil)
	minimalDumpingIDs := collectIntegrationIDs(t, t.Context(), sources.MinimalDumpingContracts, nil)
	contractIDs := collectIntegrationIDs(t, t.Context(), sources.Contracts, nil)
	paymentContractIDs := collectIntegrationIDs(t, t.Context(), sources.ContractPayments, nil)

	for name, ids := range map[string][]int64{
		"contract diffs":            contractDiffIDs,
		"partnerships":              pairIDs,
		"problematic contracts":     problematicIDs,
		"dumping contracts":         dumpingIDs,
		"minimal dumping contracts": minimalDumpingIDs,
		"contracts":                 contractIDs,
		"payments":                  paymentContractIDs,
	} {
		t.Run(name, func(t *testing.T) {
			assertCompleteIntegrationIDs(t, ids)
		})
	}
	assert.Equal(t, contractIDs, paymentContractIDs)
	require.NoError(t, closeSnapshot())
	require.Eventually(t, func() bool { return pool.Stat().AcquiredConns() == 0 }, time.Second, 10*time.Millisecond)

	cancelCtx, cancel := context.WithCancel(t.Context())
	cancelSources := excel.AllIndicatorsSources{SpoolBudget: spoolBudget, Open: func(ctx context.Context) (excel.AllIndicatorsSources, func() error, error) {
		opened, closeOpened, openErr := service.openAllIndicatorsSources(ctx, requests)
		if openErr != nil {
			return excel.AllIndicatorsSources{}, nil, openErr
		}
		original := opened.ContractDiffs
		opened.ContractDiffs = func(ctx context.Context, yield func([]analysis.ContractDiff) error) error {
			return original(ctx, func(batch []analysis.ContractDiff) error {
				cancel()
				return yield(batch)
			})
		}
		return opened, closeOpened, nil
	}}
	reader, err := excel.GenerateAllIndicatorsExcelStream(cancelCtx, cancelSources)
	require.NoError(t, err)
	_, err = io.ReadAll(reader)
	require.ErrorIs(t, err, context.Canceled)
	require.Eventually(t, func() bool { return pool.Stat().AcquiredConns() == 0 }, time.Second, 10*time.Millisecond)
}

func TestAllIndicatorsSnapshotDeadlineRollsBackAndAllowsRetry(t *testing.T) {
	databaseURL := os.Getenv("ALL_INDICATORS_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("ALL_INDICATORS_TEST_DATABASE_URL is not set")
	}
	pool := createAllIndicatorsIntegrationDatabase(t, databaseURL)
	createAllIndicatorsIntegrationFixture(t, pool)
	queries := db.New(pool)
	service := &Service{
		contractDiff:            servicecontractdiff.NewContractDiffService(contractdiffrepo.NewRepository(queries), nil, nil, nil, nil),
		customerSupplierPair:    servicepair.NewCustomerSupplierPairService(partnershiprepo.NewRepository(queries), nil, nil, nil, nil),
		problematicContracts:    serviceproblematic.NewProblematicContractService(acceleratedpaymentsrepo.NewRepository(queries), nil, nil, nil, nil),
		dumpingContracts:        servicedumping.NewDumpingContractsService(superdumpingrepo.NewRepository(queries), nil, nil, nil, nil),
		minimalDumpingContracts: serviceminimaldumping.NewMinimalDumpingContractsService(minimaldumpingrepo.NewRepository(queries), nil, nil, nil, nil),
		contract:                servicecontract.NewContractService(contractrepo.NewRepository(queries, pool, func(tx pgx.Tx) contractrepo.Queries { return db.New(tx) }), nil),
	}
	service.WithAllIndicatorsSnapshot(
		newAllIndicatorsSnapshotOpener(pool),
		newAllIndicatorsIntegrationSpoolBudget(t),
		50*time.Millisecond,
	)
	requests := planAllIndicatorsRequests(export.GetIndicatorFilter{Year: 2024, Regions: region.Regions{region.Region(1)}})
	sources, closeSnapshot, err := service.openAllIndicatorsSources(t.Context(), requests)
	require.NoError(t, err)
	time.Sleep(100 * time.Millisecond)
	err = sources.ContractDiffs(t.Context(), func([]analysis.ContractDiff) error { return nil })
	require.ErrorIs(t, err, context.DeadlineExceeded)
	require.NoError(t, closeSnapshot())
	require.Eventually(t, func() bool { return pool.Stat().AcquiredConns() == 0 }, time.Second, 10*time.Millisecond)

	service.WithAllIndicatorsSnapshot(newAllIndicatorsSnapshotOpener(pool), nil, time.Second)
	retrySources, closeRetry, err := service.openAllIndicatorsSources(t.Context(), requests)
	require.NoError(t, err)
	var retried int
	err = retrySources.ContractDiffs(t.Context(), func(batch []analysis.ContractDiff) error {
		retried += len(batch)
		return errExportRowLimitReached
	})
	require.NoError(t, err)
	require.Positive(t, retried)
	require.NoError(t, closeRetry())
}

func newAllIndicatorsSnapshotOpener(pool *pgxpool.Pool) func(context.Context, time.Duration) (AllIndicatorsSnapshot, error) {
	repository := unloadexcelrepo.NewAllIndicatorsSnapshotRepository(
		pool,
		func(tx pgx.Tx) unloadexcelrepo.AllIndicatorsQueries { return db.New(tx) },
	)
	return func(ctx context.Context, deadline time.Duration) (AllIndicatorsSnapshot, error) {
		return repository.Open(ctx, deadline)
	}
}

func newAllIndicatorsIntegrationSpoolBudget(t *testing.T) *excel.SpoolBudget {
	t.Helper()
	budget, err := excel.NewSpoolBudget(excel.SpoolBudgetConfig{
		Directory:         t.TempDir(),
		PerExportMaxBytes: 512 << 20,
		GlobalMaxBytes:    512 << 20,
		MaxConcurrent:     1,
	})
	require.NoError(t, err)
	return budget
}

func collectIntegrationIDs[T any](
	t *testing.T,
	ctx context.Context,
	source func(context.Context, func([]T) error) error,
	afterFirst func([]T),
) []int64 {
	t.Helper()
	ids := make([]int64, 0, allIndicatorsIntegrationRows)
	first := true
	err := source(ctx, func(batch []T) error {
		if first && afterFirst != nil {
			afterFirst(batch)
		}
		first = false
		for _, item := range batch {
			switch value := any(item).(type) {
			case analysis.ContractDiff:
				ids = append(ids, value.ID)
			case analysis.CustomerSupplierPair:
				ids = append(ids, value.ID)
			case analysis.ProblematicContract:
				ids = append(ids, value.ID)
			case analysis.DumpingContract:
				ids = append(ids, value.ID)
			case analysis.MinimalDumpingContract:
				ids = append(ids, value.ID)
			case modelcontract.Contract:
				ids = append(ids, value.ID)
			case modelcontract.Payment:
				ids = append(ids, value.ContractID)
			default:
				t.Fatalf("unsupported integration row type %T", item)
			}
		}
		return nil
	})
	require.NoError(t, err)
	return ids
}

func assertCompleteIntegrationIDs(t *testing.T, ids []int64) {
	t.Helper()
	require.Len(t, ids, allIndicatorsIntegrationRows)
	for index, id := range ids {
		assert.Equal(t, int64(index+1), id)
	}
}

func createAllIndicatorsIntegrationDatabase(t *testing.T, databaseURL string) *pgxpool.Pool {
	t.Helper()
	ctx := t.Context()
	adminConfig, err := pgxpool.ParseConfig(databaseURL)
	require.NoError(t, err)
	admin, err := pgxpool.NewWithConfig(ctx, adminConfig)
	require.NoError(t, err)
	databaseName := fmt.Sprintf("all_indicators_export_%d", time.Now().UnixNano())
	_, err = admin.Exec(ctx, "CREATE DATABASE "+pgx.Identifier{databaseName}.Sanitize())
	require.NoError(t, err)

	testConfig := adminConfig.Copy()
	testConfig.ConnConfig.Database = databaseName
	pool, err := pgxpool.NewWithConfig(ctx, testConfig)
	require.NoError(t, err)
	t.Cleanup(func() {
		pool.Close()
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_, _ = admin.Exec(cleanupCtx, "DROP DATABASE "+pgx.Identifier{databaseName}.Sanitize()+" WITH (FORCE)")
		admin.Close()
	})
	return pool
}

func createAllIndicatorsIntegrationFixture(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	const schema = `
CREATE SCHEMA indicators;
CREATE SCHEMA partnerships;
CREATE TABLE users (username text PRIMARY KEY, name text);
CREATE TABLE ref_trade_methods (id int PRIMARY KEY, name text);
CREATE TABLE company (bin text PRIMARY KEY, name_ru text);
CREATE TABLE contracts (
 id bigint PRIMARY KEY, contract_number_sys text, crdate timestamptz, last_update_date timestamptz,
 contract_sum numeric, fakt_sum numeric, root_id bigint, parent_id bigint, fin_year int,
 customer_bin text, supplier_bin text, customer_legal_address text, supplier_legal_address text,
 region_id int, fakt_trade_name text, fakt_trade_name_kk text, trade_method_id int
);
CREATE TABLE contract_payments (contract_id bigint, pay_date timestamptz, pay_sum numeric, PRIMARY KEY (contract_id, pay_date));
CREATE TABLE indicators.contract_sum_increase (
 id bigint PRIMARY KEY, last_id bigint, first_id bigint, contract_sum_diff_percent numeric,
 fakt_trade_name text, customer_bin text, supplier_bin text, contract_count int,
 first_contract_sum numeric, last_contract_sum numeric, status int, reason text,
 assigned_to text, last_contract_date timestamptz, hidden bool, year int, region_id int, trade_method_id int
);
CREATE TABLE indicators.accelerated_payments (
 id bigint PRIMARY KEY, contract_number_sys text, crdate timestamptz, pay_date timestamptz,
 pay_sum double precision, act_types text[], customer_bin text, supplier_bin text,
 fakt_trade_name text, status int, reason text, assigned_to text, hidden bool,
 year int, region_id int, trade_method_id int
);
CREATE TABLE indicators.super_dumping (
 id bigint PRIMARY KEY, dumping_percentage double precision, total_planned_sum double precision,
 total_contract_sum double precision, fakt_trade_name text, customer_bin text, supplier_bin text,
 region_id int, year int, status int, reason text, assigned_to text, last_contract_date timestamptz,
 hidden bool, trade_method_id int
);
CREATE TABLE indicators.minimal_dumping (
 id bigint PRIMARY KEY, dumping_percentage double precision, total_planned_sum double precision,
 total_contract_sum double precision, fakt_trade_name text, customer_bin text, supplier_bin text,
 region_id int, year int, status int, reason text, assigned_to text, created_at timestamptz,
 last_contract_date timestamptz, hidden bool, trade_method_id int
);
CREATE TABLE partnerships.partnership_intensity_years (
 id bigint PRIMARY KEY, customer_bin text, supplier_bin text, count int,
 customer_percentage double precision, supplier_percentage double precision, status int,
 reason text, assigned_to text, hidden bool, year int, region_id int
);
INSERT INTO company VALUES ('customer', 'Customer'), ('supplier', 'Supplier');
INSERT INTO contracts
SELECT id, id::text, now(), now(), id, id, id, 0, 2024, 'customer', 'supplier', '', '', 1, 'method', 'method', NULL
FROM generate_series(1, 4005) id;
INSERT INTO contract_payments SELECT id, '2024-01-01'::timestamptz, id FROM generate_series(1, 4005) id;
INSERT INTO indicators.contract_sum_increase
SELECT id, id, id, 1, 'method', 'customer', 'supplier', 2, 1, 2, 1, NULL, NULL, now(), false, 2024, 1, NULL
FROM generate_series(1, 4005) id;
INSERT INTO indicators.accelerated_payments
SELECT id, id::text, now(), now(), id, ARRAY['act'], 'customer', 'supplier', 'method', 1, NULL, NULL, false, 2024, 1, NULL
FROM generate_series(1, 4005) id;
INSERT INTO indicators.super_dumping
SELECT id, 1, 2, 1, 'method', 'customer', 'supplier', 1, 2024, 1, NULL, NULL, now(), false, NULL
FROM generate_series(1, 4005) id;
INSERT INTO indicators.minimal_dumping
SELECT id, 1, 2, 1, 'method', 'customer', 'supplier', 1, 2024, 1, NULL, NULL, now(), now(), false, NULL
FROM generate_series(1, 4005) id;
INSERT INTO partnerships.partnership_intensity_years
SELECT id, 'customer', 'supplier', 5, 0.8, 0.9, 1, NULL, NULL, false, 2024, 1
FROM generate_series(1, 4005) id;
`
	_, err := pool.Exec(t.Context(), schema)
	require.NoError(t, err)
}

func mutateAllIndicatorsIntegrationFixture(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	const mutation = `
DELETE FROM indicators.contract_sum_increase WHERE id = 4005;
DELETE FROM partnerships.partnership_intensity_years WHERE id = 4005;
DELETE FROM indicators.accelerated_payments WHERE id = 4005;
DELETE FROM indicators.super_dumping WHERE id = 4005;
DELETE FROM indicators.minimal_dumping WHERE id = 4005;
DELETE FROM contract_payments WHERE contract_id = 4005;
DELETE FROM contracts WHERE id = 4005;
INSERT INTO contracts VALUES (5000, '5000', now(), now(), 5000, 5000, 5000, 0, 2024, 'customer', 'supplier', '', '', 1, 'method', 'method', NULL);
INSERT INTO contract_payments VALUES (5000, '2024-01-01', 5000);
INSERT INTO indicators.contract_sum_increase VALUES (5000, 5000, 5000, 1, 'method', 'customer', 'supplier', 2, 1, 2, 1, NULL, NULL, now(), false, 2024, 1, NULL);
INSERT INTO indicators.accelerated_payments VALUES (5000, '5000', now(), now(), 5000, ARRAY['act'], 'customer', 'supplier', 'method', 1, NULL, NULL, false, 2024, 1, NULL);
INSERT INTO indicators.super_dumping VALUES (5000, 1, 2, 1, 'method', 'customer', 'supplier', 1, 2024, 1, NULL, NULL, now(), false, NULL);
INSERT INTO indicators.minimal_dumping VALUES (5000, 1, 2, 1, 'method', 'customer', 'supplier', 1, 2024, 1, NULL, NULL, now(), now(), false, NULL);
INSERT INTO partnerships.partnership_intensity_years VALUES (5000, 'customer', 'supplier', 5, 0.8, 0.9, 1, NULL, NULL, false, 2024, 1);
`
	_, err := pool.Exec(t.Context(), mutation)
	require.NoError(t, err)
}
