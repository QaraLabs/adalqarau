package unloadexcel_test

import (
	"context"
	"fmt"
	"hash/fnv"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awss3 "github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/stretchr/testify/require"
	"golang.org/x/sync/errgroup"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	shared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/unload_excel/v1"
)

const (
	e2eVolumeEnv   = "ADALQARAU_EXPORT_E2E_VOLUME_CONTRACTS"
	e2eFetchAllEnv = "ADALQARAU_EXPORT_E2E_FETCH_ALL_ROWS"
	// Production holds about 18M payments on 15.8M contracts.
	paymentsPerContract = 18.0 / 15.8
	productionContracts = 15_800_000
	productionPayments  = 18_000_000
	// excelDataRows is what a sheet holds under its header.
	excelDataRows = 1_048_575
)

// TestExportFetchAllPastAMillionRows exports more rows of one indicator than the
// 1,000,000 such an export used to stop at, without saying so, and counts them
// across the sheets they spill over.
func TestExportFetchAllPastAMillionRows(t *testing.T) {
	requested := os.Getenv(e2eFetchAllEnv)
	if requested == "" {
		t.Skip(e2eFetchAllEnv + " is not set")
	}
	count, err := strconv.Atoi(requested)
	require.NoError(t, err)
	require.Greater(t, count, 1_000_000)

	rig := newE2ERig(t)
	rig.cfg.Exports.AllIndicatorsSnapshotDeadline = time.Hour.String()
	rig.worker = rig.buildWorker("e2e-fetch-all-worker")
	rig.ingestDumped(count)
	rig.publishBuild("fetchall")

	id := rig.requestUnload(everyone, pb.Indicator_INDICATOR_SUPER_DUMPING, fetchAll(nil))
	started := time.Now()
	rig.process()
	row := rig.row(id)
	require.Equal(t, export.UnloadStatusCompleted, row.Status, row.LastError)
	t.Logf("exported %d rows in %s", count, time.Since(started).Round(time.Second))

	file := rig.download(everyone, id)
	total := 0
	for _, name := range file.GetSheetList() {
		rows, rowsErr := file.Rows(name)
		require.NoError(t, rowsErr)
		for rows.Next() {
			total++
		}
		require.NoError(t, rows.Close())
		total-- // the header
	}
	t.Logf("%d sheets", len(file.GetSheetList()))
	require.Greater(t, len(file.GetSheetList()), 1)
	require.Equal(t, count, total)
}

// ingestDumped sends contracts that are all super-dumping rows.
func (r *e2eRig) ingestDumped(count int) {
	r.t.Helper()
	const batch = 1000
	group, ctx := errgroup.WithContext(r.ctx)
	group.SetLimit(4)
	for start := 0; start < count; start += batch {
		group.Go(func() error {
			contracts := make([]contract.Contract, 0, batch)
			for i := start; i < min(start+batch, count); i++ {
				id := int64(i + 1)
				signed := day(fixtureYear, time.March, 3)
				c := contract.Contract{
					ID: id, RootID: id, ContractNumberSys: fmt.Sprintf("N-%d", id), FinYear: fixtureYear, RegionID: regionA,
					CustomerBIN: "100000000001", SupplierBIN: "200000000001", ContractSum: plannedTenM,
					FaktTradeName: methodAuction, LastUpdateDate: signed, CrDate: signed, RefContractYearTypeID: 2,
				}
				plan := contract.Plan{ID: id, ContractID: id, Amount: 2 * plannedTenM, IsActive: 1}
				c.ContractUnits = []contract.Unit{{Plans: &plan}}
				contracts = append(contracts, c)
			}
			return r.analytics.IngestContracts(ctx, contracts)
		})
	}
	require.NoError(r.t, group.Wait())
}

// TestExportVolume measures a country-wide all-indicators export on as many
// contracts as the environment asks for. It reports numbers rather than
// asserting them: they belong to the machine that ran it.
func TestExportVolume(t *testing.T) {
	requested := os.Getenv(e2eVolumeEnv)
	if requested == "" {
		t.Skip(e2eVolumeEnv + " is not set")
	}
	count, err := strconv.Atoi(requested)
	require.NoError(t, err)

	rig := newE2ERig(t)
	rig.cfg.Exports.AllIndicatorsSnapshotDeadline = time.Hour.String()
	rig.cfg.Exports.Spool.PerExportMaxBytes = strconv.FormatInt(40<<30, 10)
	rig.cfg.Exports.Spool.GlobalMaxBytes = strconv.FormatInt(45<<30, 10)
	rig.worker = rig.buildWorker("e2e-volume-worker")

	started := time.Now()
	rig.ingestVolume(count)
	t.Logf("ingested %d contracts in %s", count, time.Since(started).Round(time.Second))
	started = time.Now()
	rig.publishBuild("volume")
	t.Logf("built in %s", time.Since(started).Round(time.Second))

	peakHeap, peakSpool, stopSampling := rig.sampleResources()
	id := rig.requestUnload(nil, pb.Indicator_INDICATOR_ALL, &pb.Request{
		Pagination: &shared.PaginationRequest{Page: 1, Limit: 100},
	})
	started = time.Now()
	rig.process()
	elapsed := time.Since(started)
	stopSampling()

	row := rig.row(id)
	require.Equal(t, export.UnloadStatusCompleted, row.Status, row.LastError)
	head, err := rig.rawS3.HeadObject(rig.ctx, &awss3.HeadObjectInput{Bucket: aws.String(rig.bucket), Key: aws.String(row.OutputKey)})
	require.NoError(t, err)

	payments := int(float64(count) * paymentsPerContract)
	rows := count + payments
	perSecond := float64(rows) / elapsed.Seconds()
	workbookBytes := aws.ToInt64(head.ContentLength)
	spoolBytes := peakSpool.Load()
	t.Logf("exported %d contract and %d payment rows in %s: %.0f rows/s", count, payments, elapsed.Round(time.Millisecond), perSecond)
	t.Logf("peak process heap %d MiB, peak spool %d MiB, workbook %d MiB", peakHeap.Load()>>20, spoolBytes>>20, workbookBytes>>20)
	if count > excelDataRows {
		rig.requireContractsSpillIntoSheets(id, count)
	}
	scale := float64(productionContracts+productionPayments) / float64(rows)
	t.Logf("at production scale (%.1fx): %s, spool %.1f GiB, workbook %.1f GiB",
		scale, (time.Duration(float64(elapsed) * scale)).Round(time.Second),
		float64(spoolBytes)*scale/(1<<30), float64(workbookBytes)*scale/(1<<30))
}

// requireContractsSpillIntoSheets opens a workbook past Excel's limit of
// 1,048,576 rows a sheet and counts every contract on its sheets.
func (r *e2eRig) requireContractsSpillIntoSheets(id int64, count int) {
	r.t.Helper()
	file := r.download(everyone, id)
	total := 0
	for index := 1; ; index++ {
		name := fmt.Sprintf("Договоры_%d", index)
		if !slices.Contains(file.GetSheetList(), name) {
			require.Greater(r.t, index, 2, "the contracts did not fit one sheet")
			break
		}
		rows, err := file.Rows(name)
		require.NoError(r.t, err)
		sheetRows := 0
		for rows.Next() {
			sheetRows++
		}
		require.NoError(r.t, rows.Close())
		require.LessOrEqual(r.t, sheetRows, excelDataRows+1)
		total += sheetRows - 1
	}
	require.Equal(r.t, count, total)
	r.t.Logf("contracts spill over %s", strings.Join(file.GetSheetList(), ", "))
}

// volumeAddress is a company's address: repeated with the company, as in
// production, and otherwise about as varied as real ones.
func volumeAddress(company int) string {
	cities := []string{"г. Астана", "г. Алматы", "г. Шымкент", "г. Караганда", "г. Актобе", "г. Тараз", "г. Павлодар", "г. Усть-Каменогорск"}
	streets := []string{"Абая", "Достык", "Кабанбай батыра", "Сарыарка", "Тауелсиздик", "Жибек жолы", "Назарбаева", "Сейфуллина", "Толе би", "Гоголя", "Рыскулова", "Момышулы"}
	hash := fnv.New32a()
	_, _ = fmt.Fprint(hash, company)
	sum := int(hash.Sum32())
	return fmt.Sprintf("Республика Казахстан, %s, район %d, улица %s, дом %d, корпус %d, офис %d",
		cities[sum%len(cities)], sum%37, streets[(sum>>8)%len(streets)], (sum>>12)%900, (sum>>20)%9, (sum>>4)%300)
}

// ingestVolume sends contracts shaped like production's: addresses and method
// names of a realistic length, about one payment each.
func (r *e2eRig) ingestVolume(count int) {
	r.t.Helper()
	const batch = 1000
	methods := []string{methodAuction, methodTender, methodContest, methodPrices, methodDirect}
	group, ctx := errgroup.WithContext(r.ctx)
	group.SetLimit(4)
	for start := 0; start < count; start += batch {
		group.Go(func() error {
			contracts := make([]contract.Contract, 0, batch)
			for i := start; i < min(start+batch, count); i++ {
				id := int64(i + 1)
				customer, supplier := fmt.Sprintf("%012d", 100_000_000_000+i%20_000), fmt.Sprintf("%012d", 200_000_000_000+i%200_000)
				signed := day(2016+i%10, time.Month(1+i%12), 1+i%28)
				c := contract.Contract{
					ID: id, RootID: id, ContractNumberSys: fmt.Sprintf("%d-ГЗ-%d", 2016+i%10, id),
					FinYear: 2016 + i%10, RegionID: int32(1 + i%20), CustomerBIN: customer, SupplierBIN: supplier,
					ContractSum: 100_000 + float64(id*7919%10_000_000)/100, FaktSum: 90_000 + float64(id*104_729%10_000_000)/100,
					FaktTradeName: methods[i%len(methods)], LastUpdateDate: signed, CrDate: signed,
					RefContractStatusID: 390, RefContractYearTypeID: 2, RefContractTypeID: 1,
					CustomerLegalAddress: volumeAddress(i % 20_000), SupplierLegalAddress: volumeAddress(1_000_000 + i%200_000),
				}
				for payment := 0; float64(payment) < paymentsPerContract*float64(1+i%7)/4; payment++ {
					c.ContractPayments = append(c.ContractPayments, contract.Payment{
						ID: id*10 + int64(payment), ContractID: id, PayDate: day(2016+i%10, time.Month(1+payment%12), 1+i%28), PaySum: 10_000, Currency: "KZT", Rate: 1,
					})
				}
				contracts = append(contracts, c)
			}
			return r.analytics.IngestContracts(ctx, contracts)
		})
	}
	require.NoError(r.t, group.Wait())
}

// sampleResources records the peak Go heap of this process, which also runs the
// analytics service, and the peak size of the spool directory.
func (r *e2eRig) sampleResources() (*atomic.Int64, *atomic.Int64, func()) {
	var heap, spool atomic.Int64
	ctx, cancel := context.WithCancel(r.ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(200 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				var stats runtime.MemStats
				runtime.ReadMemStats(&stats)
				if current := int64(stats.HeapAlloc); current > heap.Load() {
					heap.Store(current)
				}
				var total int64
				_ = filepath.Walk(r.spoolDir, func(_ string, info os.FileInfo, err error) error {
					if err == nil && !info.IsDir() {
						total += info.Size()
					}
					return nil
				})
				if total > spool.Load() {
					spool.Store(total)
				}
			}
		}
	}()
	return &heap, &spool, func() {
		cancel()
		<-done
	}
}
