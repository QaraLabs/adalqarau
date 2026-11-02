package indicator

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/cache"
)

// lookups records what the registry was asked.
type lookups struct {
	companies
	asked [][]string
	err   error
}

func (l *lookups) GetCompaniesByBINs(ctx context.Context, bins []string) (map[string]*company.Company, error) {
	l.asked = append(l.asked, bins)
	if l.err != nil {
		return nil, l.err
	}
	return l.companies.GetCompaniesByBINs(ctx, bins)
}

func TestAttachCompaniesAsksOnceForDistinctBINs(t *testing.T) {
	t.Parallel()
	registry := &lookups{companies: companies{"1": {BIN: "1", NameRu: "One"}}}
	attach := attachCompanies(registry, binOnly, func(row *analysis.ProblematicContract) []party {
		return []party{{row.CustomerBIN, &row.Customer}, {row.SupplierBIN, &row.Supplier}}
	})

	rows, err := attach(t.Context(), []analysis.ProblematicContract{
		{CustomerBIN: "2", SupplierBIN: "1"},
		{CustomerBIN: "1", SupplierBIN: ""},
	})

	require.NoError(t, err)
	assert.Equal(t, [][]string{{"1", "2"}}, registry.asked)
	assert.Equal(t, company.Company{BIN: "2"}, rows[0].Customer, "an unregistered company shows its BIN")
	assert.Equal(t, "One", rows[0].Supplier.NameRu)
	assert.Equal(t, company.Company{}, rows[1].Supplier, "no BIN, no company")
}

func TestAttachCompaniesWithoutBINsAsksNothing(t *testing.T) {
	t.Parallel()
	for _, rows := range [][]analysis.ProblematicContract{{}, nil, {{ID: 1}}} {
		// A nil registry proves nothing is asked.
		attach := attachCompanies[analysis.ProblematicContract](nil, binOnly, func(row *analysis.ProblematicContract) []party {
			return []party{{row.CustomerBIN, &row.Customer}, {row.SupplierBIN, &row.Supplier}}
		})
		result, err := attach(t.Context(), rows)
		require.NoError(t, err)
		assert.Len(t, result, len(rows))
	}
}

// Minimal dumping shows the names stored with the indicator for a company the
// registry does not know; super dumping has none to show.
func TestDumpingKeepsTheRowForAnUnregisteredCompany(t *testing.T) {
	t.Parallel()
	stored := company.Company{BIN: "7", NameRu: "Stored"}
	row := analysis.MinimalDumpingContract{}
	row.CustomerBIN, row.Customer = "7", stored
	row.SupplierBIN = "8"
	minimal := NewMinimalDumping(
		&fakeRepository[analysis.MinimalDumpingContract]{rows: []analysis.MinimalDumpingContract{row}, total: 1},
		companies{"8": {BIN: "8", NameRu: "Registered"}}, nil,
	)
	rows, total, err := minimal.List(t.Context(), export.GetIndicatorFilter{})
	require.NoError(t, err)
	assert.Equal(t, int64(1), total)
	assert.Equal(t, stored, rows[0].Customer)
	assert.Equal(t, "Registered", rows[0].Supplier.NameRu)

	dumping := analysis.DumpingContract{}
	dumping.CustomerBIN = "7"
	super := NewSuperDumping(&fakeRepository[analysis.DumpingContract]{rows: []analysis.DumpingContract{dumping}}, companies{}, nil)
	superRows, _, err := super.List(t.Context(), export.GetIndicatorFilter{})
	require.NoError(t, err)
	assert.Equal(t, company.Company{}, superRows[0].Customer)
}

func TestPartnershipPercentagesAreScaledOncePerPage(t *testing.T) {
	t.Parallel()
	repository := partnershipIntensityRepository{&fakeRepository[analysis.CustomerSupplierPair]{
		rows:  []analysis.CustomerSupplierPair{{CustomerBIN: "1", CustomerPercentage: 0.5, SupplierPercentage: 0.25}},
		total: 1,
	}}
	service := NewPartnershipIntensity(repository, companies{}, cache.New(slog.New(slog.DiscardHandler), memoryStore{}))

	for range 2 {
		rows, _, err := service.List(t.Context(), export.GetIndicatorFilter{})
		require.NoError(t, err)
		assert.InDelta(t, 50, rows[0].CustomerPercentage, 0)
		assert.InDelta(t, 25, rows[0].SupplierPercentage, 0)
		assert.Equal(t, company.Company{BIN: "1"}, rows[0].Customer)
	}
	assert.Equal(t, 1, repository.calls["list"])
}

func TestJointBiddersFillParticipantsOfTheirGroupSizeOnly(t *testing.T) {
	t.Parallel()
	third := "3"
	blank := ""
	repository := &fakeRepository[analysis.FrequentCobidder]{rows: []analysis.FrequentCobidder{
		{ParticipantBIN1: "1", ParticipantBIN2: "2", ParticipantBIN3: &third, ParticipantBIN4: &blank},
		{ParticipantBIN1: "1"},
	}}
	service := NewJointBidders(repository, nil, companies{"1": {BIN: "1", NameRu: "One"}, "3": {BIN: "3", NameRu: "Three"}}, nil)

	rows, _, err := service.List(t.Context(), export.GetIndicatorFilter{})

	require.NoError(t, err)
	assert.Equal(t, "One", rows[0].Participant1.NameRu)
	assert.Equal(t, company.Company{BIN: "2"}, rows[0].Participant2)
	require.NotNil(t, rows[0].Participant3)
	assert.Equal(t, "Three", rows[0].Participant3.NameRu)
	assert.Nil(t, rows[0].Participant4)
	assert.Nil(t, rows[1].Participant3)
}

func TestJointBiddersCacheDoesNotReuseRowsWithoutMonth(t *testing.T) {
	t.Parallel()
	for _, month := range []int32{0, 6} {
		filter := export.GetIndicatorFilter{}
		store := memoryStore{cache.GenerateKey("joint_bidders:get", filter): `{"Cobidders":[{"id":1,"year":2024}],"Count":1}`}
		repository := &fakeRepository[analysis.FrequentCobidder]{
			rows: []analysis.FrequentCobidder{{ID: 1, Year: 2024, Month: month}}, total: 1,
		}
		service := NewJointBidders(repository, nil, companies{}, cache.New(slog.New(slog.DiscardHandler), store))
		for range 2 {
			rows, count, err := service.List(t.Context(), filter)
			require.NoError(t, err)
			require.Equal(t, int64(1), count)
			require.Len(t, rows, 1)
			require.Equal(t, month, rows[0].Month)
		}
		require.Equal(t, 1, repository.calls["list"])
	}
}

// fragmentationRepository records what the contract read was asked.
type fragmentationRepository struct {
	*fakeRepository[analysis.ContractFragmentation]
	asked       *[]int64
	min, max    *float64
	contractErr error
}

func (r fragmentationRepository) Contracts(
	_ context.Context, ids []int64, minSum, maxSum float64,
) (map[int64][]analysis.ContractFragmentationContract, error) {
	*r.asked, *r.min, *r.max = ids, minSum, maxSum
	return map[int64][]analysis.ContractFragmentationContract{1: {{ID: 10}}}, r.contractErr
}

func newFragmentationRepository(rows []analysis.ContractFragmentation, contractErr error) fragmentationRepository {
	return fragmentationRepository{
		fakeRepository: &fakeRepository[analysis.ContractFragmentation]{rows: rows, total: int64(len(rows))},
		asked:          new([]int64), min: new(float64), max: new(float64), contractErr: contractErr,
	}
}

func TestContractFragmentationGroupsCarryCompaniesAndContracts(t *testing.T) {
	t.Parallel()
	repository := newFragmentationRepository([]analysis.ContractFragmentation{
		{ID: 1, SupplierBIN: "111111111111", CustomerBIN: "222222222222"},
		{ID: 2, SupplierBIN: "333333333333", CustomerBIN: "444444444444"},
	}, nil)
	service := NewContractFragmentation(repository, companies{
		"111111111111": {BIN: "111111111111", NameRu: "Supplier 1"},
		"222222222222": {BIN: "222222222222", NameRu: "Customer 1"},
	})

	for range 2 {
		rows, total, err := service.List(t.Context(), export.GetIndicatorFilter{})
		require.NoError(t, err)
		assert.Equal(t, int64(2), total)
		require.Len(t, rows, 2)
		assert.Equal(t, "Supplier 1", rows[0].Supplier.NameRu)
		assert.Equal(t, "Customer 1", rows[0].Customer.NameRu)
		assert.Equal(t, company.Company{BIN: "333333333333"}, rows[1].Supplier)
		assert.Equal(t, []analysis.ContractFragmentationContract{{ID: 10}}, rows[0].Contracts)
		assert.Empty(t, rows[1].Contracts)
	}

	assert.Equal(t, []int64{1, 2}, *repository.asked)
	assert.InDelta(t, serviceconfig.DefaultContractFragmentationMinSum, *repository.min, 0)
	assert.InDelta(t, serviceconfig.DefaultContractFragmentationMaxSum, *repository.max, 0)
	assert.Equal(t, 2, repository.calls["list"], "the indicator's reads are not cached")
}

func TestContractFragmentationWithoutGroupsReadsNoContracts(t *testing.T) {
	t.Parallel()
	repository := newFragmentationRepository(nil, nil)
	service := NewContractFragmentation(repository, companies{})

	rows, total, err := service.List(t.Context(), export.GetIndicatorFilter{})

	require.NoError(t, err)
	assert.Empty(t, rows)
	assert.Zero(t, total)
	assert.Nil(t, *repository.asked)
}

func TestContractFragmentationFailures(t *testing.T) {
	t.Parallel()
	rows := []analysis.ContractFragmentation{{ID: 1, SupplierBIN: "111111111111", CustomerBIN: "222222222222"}}

	lookupErr := errors.New("supplier fetch error")
	_, _, err := NewContractFragmentation(newFragmentationRepository(rows, nil), &lookups{err: lookupErr}).
		List(t.Context(), export.GetIndicatorFilter{})
	require.ErrorIs(t, err, lookupErr)

	contractErr := errors.New("contract read error")
	_, _, err = NewContractFragmentation(newFragmentationRepository(rows, contractErr), companies{}).
		List(t.Context(), export.GetIndicatorFilter{})
	require.ErrorIs(t, err, contractErr)
}

func TestContractDiffsByRootContractID(t *testing.T) {
	t.Parallel()
	registry := companies{
		"123456789012": {BIN: "123456789012", NameRu: "Supplier"},
		"987654321098": {BIN: "987654321098", NameRu: "Customer"},
	}
	service := NewContractSumIncrease(chainRepository{
		diff: &analysis.ContractDiff{
			ID: 1, CustomerBIN: "987654321098", SupplierBIN: "123456789012", RegionID: 1, Year: 2024,
		},
		contracts: []contract.Contract{{ID: 1, RootID: 123}},
	}, registry, nil)

	diff, contracts, err := service.GetContractDiffsByRootContractID(t.Context(), 123)

	require.NoError(t, err)
	require.NotNil(t, diff)
	assert.Equal(t, int64(1), diff.ID)
	assert.Equal(t, "Supplier", diff.Supplier.NameRu)
	assert.Equal(t, "Customer", diff.Customer.NameRu)
	assert.Equal(t, int32(1), diff.RegionID)
	assert.Equal(t, int32(2024), diff.Year)
	require.Len(t, contracts, 1)
	assert.Equal(t, int64(1), contracts[0].ID)
}

func TestContractDiffsByRootContractIDFailureAndAbsence(t *testing.T) {
	t.Parallel()
	failing := NewContractSumIncrease(chainRepository{err: errors.New("contract diff not found")}, companies{}, nil)
	diff, contracts, err := failing.GetContractDiffsByRootContractID(t.Context(), 123)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "contract diff not found")
	assert.Nil(t, diff)
	assert.Nil(t, contracts)

	absent := NewContractSumIncrease(chainRepository{}, companies{}, nil)
	diff, contracts, err = absent.GetContractDiffsByRootContractID(t.Context(), 123)
	require.NoError(t, err)
	assert.Nil(t, diff)
	assert.Nil(t, contracts)
}

func TestContractSumIncreaseListEnrichesEveryChain(t *testing.T) {
	t.Parallel()
	service := NewContractSumIncrease(chainRepository{fakeRepository: &fakeRepository[analysis.ContractDiff]{
		rows: []analysis.ContractDiff{
			{ID: 1, SupplierBIN: "123456789012", CustomerBIN: "987654321098"},
			{ID: 2, SupplierBIN: "111111111111"},
		},
	}}, companies{
		"123456789012": {BIN: "123456789012", NameRu: "Supplier 1"},
		"987654321098": {BIN: "987654321098", NameRu: "Customer 1"},
		"111111111111": {BIN: "111111111111", NameRu: "Supplier 2"},
	}, nil)

	rows, _, err := service.List(t.Context(), export.GetIndicatorFilter{})

	require.NoError(t, err)
	require.Len(t, rows, 2)
	assert.Equal(t, "Supplier 1", rows[0].Supplier.NameRu)
	assert.Equal(t, "Customer 1", rows[0].Customer.NameRu)
	assert.Equal(t, "Supplier 2", rows[1].Supplier.NameRu)
	assert.Empty(t, rows[1].Customer.NameRu)
}

// failingCompanies fails the lookup of one BIN.
type failingCompanies struct {
	companies
	bin string
	err error
}

func (c failingCompanies) GetCompanyByBIN(ctx context.Context, bin string) (*company.Company, error) {
	if bin == c.bin {
		return nil, c.err
	}
	return c.companies.GetCompanyByBIN(ctx, bin)
}

func TestEnrichSingleContractDiff(t *testing.T) {
	t.Parallel()
	input := analysis.ContractDiff{ID: 1, SupplierBIN: "123456789012", CustomerBIN: "987654321098"}
	registry := companies{
		"123456789012": {BIN: "123456789012", NameRu: "Supplier"},
		"987654321098": {BIN: "987654321098", NameRu: "Customer"},
	}

	result, err := NewContractSumIncrease(chainRepository{}, registry, nil).EnrichSingleContractDiff(t.Context(), input)
	require.NoError(t, err)
	assert.Equal(t, input.ID, result.ID)
	assert.Equal(t, "Supplier", result.Supplier.NameRu)
	assert.Equal(t, "Customer", result.Customer.NameRu)

	unknown, err := NewContractSumIncrease(chainRepository{}, companies{}, nil).EnrichSingleContractDiff(t.Context(), input)
	require.NoError(t, err)
	assert.Equal(t, company.Company{BIN: input.SupplierBIN}, unknown.Supplier)
	assert.Equal(t, company.Company{BIN: input.CustomerBIN}, unknown.Customer)

	wantErr := errors.New("company lookup failed")
	result, err = NewContractSumIncrease(chainRepository{}, failingCompanies{registry, input.CustomerBIN, wantErr}, nil).
		EnrichSingleContractDiff(t.Context(), input)
	require.ErrorIs(t, err, wantErr)
	assert.Contains(t, err.Error(), "get customer "+input.CustomerBIN)
	assert.Equal(t, input, result)
}

type contractPages struct {
	gotBINs []string
}

func (c *contractPages) GetJointBidderContracts(
	_ context.Context, bins []string, _ int32, _ *int32, _ []int32, _, _ int32,
) ([]contract.Contract, int64, error) {
	c.gotBINs = bins
	return []contract.Contract{{ID: 1}}, 1, nil
}

func TestJointBidderContractsComeFromTheContractRepository(t *testing.T) {
	t.Parallel()
	contracts := &contractPages{}
	service := NewJointBidders(&fakeRepository[analysis.FrequentCobidder]{}, contracts, companies{}, nil)

	rows, total, err := service.GetJointBidderContracts(t.Context(), []string{"1", "2"}, 2025, nil, nil, 10, 0)

	require.NoError(t, err)
	assert.Equal(t, int64(1), total)
	assert.Len(t, rows, 1)
	assert.Equal(t, []string{"1", "2"}, contracts.gotBINs)
}
