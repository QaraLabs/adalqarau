// Package argus composes the connection to Argus and decides, per module,
// whether reads are served by Argus or by PostgreSQL.
//
// Routing exists for the migration: a module moves to Argus once its build
// step and read model are in place, and moves back by removing it from
// ARGUS_READ_MODULES. PostgreSQL keeps computing a routed module until its
// tables are retired, so moving back needs no backfill.
//
// No reader of a routed module falls back to PostgreSQL's copy: the API, the
// Excel exports, and the company report read it from Argus, its freshness
// included. Its PostgreSQL refresh can therefore stop without any page going
// stale. What stays in PostgreSQL is facts, configuration, access, the
// computations themselves, and the frozen groups of four joint bidders (see
// homeRouted). The regional home reads need both indicator_counts and
// market_stats routed.
package argus

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	argusadapter "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/argus"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	acceleratedpaymentsservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/accelerated_payments"
	anomalouspricesservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/anomalous_prices"
	contractfragmentationservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract_fragmentation"
	contractsumincreaseservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract_sum_increase"
	jointbiddersservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/joint_bidders"
	minimaldumpingservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/minimal_dumping"
	partnershipintensityservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/partnership_intensity"
	superdumpingservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/super_dumping"
)

// Modules whose reads can be routed to Argus. The names are the names of the
// Argus build steps.
const (
	ModuleSuperDumping          = "super_dumping"
	ModuleMinimalDumping        = "minimal_dumping"
	ModuleAcceleratedPayments   = "accelerated_payments"
	ModuleContractSumIncrease   = "contract_sum_increase"
	ModulePartnershipIntensity  = "partnership_intensity"
	ModuleContractFragmentation = "contract_fragmentation"
	ModuleAnomalousPrices       = "anomalous_prices"
	ModuleJointBidders          = "joint_bidders"
)

var knownModules = slices.Concat([]string{
	ModuleSuperDumping,
	ModuleMinimalDumping,
	ModuleAcceleratedPayments,
	ModuleContractSumIncrease,
	ModulePartnershipIntensity,
	ModuleContractFragmentation,
	ModuleAnomalousPrices,
	ModuleJointBidders,
	ModuleSuspiciousContracts,
	ModuleCompanyAppearances,
	ModuleCompanyIndicatorCounts,
	ModuleCompanyRisk,
}, riskIndicatorModules, homeProjectionModules)

// Enabled reports whether an Argus instance is configured.
func Enabled(cfg *config.Config) bool {
	return cfg.Argus.Url != ""
}

// Connect returns the Argus client, or nil when Argus is not configured. It
// rejects a configuration that routes reads to an Argus that is not there.
func Connect(cfg *config.Config) (*argusadapter.Client, error) {
	modules, err := readModules(cfg)
	if err != nil {
		return nil, err
	}
	if !Enabled(cfg) {
		if len(modules) > 0 {
			return nil, fmt.Errorf("connect argus: ARGUS_READ_MODULES is set but ARGUS_URL is empty")
		}
		return nil, nil
	}
	client, err := argusadapter.NewClient(cfg.Argus.Url, cfg.Argus.AuthToken)
	if err != nil {
		return nil, fmt.Errorf("connect argus: %w", err)
	}
	return client, nil
}

// readModules parses ARGUS_READ_MODULES and rejects names no module has, so
// a typo cannot silently leave a module on PostgreSQL.
func readModules(cfg *config.Config) ([]string, error) {
	var modules []string
	for name := range strings.SplitSeq(cfg.Argus.ReadModules, ",") {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		if !slices.Contains(knownModules, name) {
			return nil, fmt.Errorf("connect argus: unknown module %q in ARGUS_READ_MODULES", name)
		}
		modules = append(modules, name)
	}
	return modules, nil
}

// routed reports whether a module's reads go to Argus. client is the result
// of Connect for the same configuration, which has already reported a
// malformed module list.
func routed(cfg *config.Config, client *argusadapter.Client, module string) bool {
	modules, err := readModules(cfg)
	return err == nil && client != nil && slices.Contains(modules, module)
}

// Each routed repository reads the indicator from Argus while PostgreSQL
// keeps computing its own copy: the embedded adapter serves every read of the
// port, and Process goes to the PostgreSQL repository.

type superDumpingRouted struct {
	*argusadapter.SuperDumpingReads
	postgres superdumpingservice.Repository
}

func (r superDumpingRouted) Process(ctx context.Context, percentageThreshold, sumThreshold float64) error {
	return r.postgres.Process(ctx, percentageThreshold, sumThreshold)
}

// SuperDumpingRepository returns the repository the super-dumping service
// reads through: Argus when the module is routed there, otherwise postgres.
func SuperDumpingRepository(
	cfg *config.Config,
	client *argusadapter.Client,
	postgres superdumpingservice.Repository,
) superdumpingservice.Repository {
	if !routed(cfg, client, ModuleSuperDumping) {
		return postgres
	}
	return superDumpingRouted{SuperDumpingReads: client.SuperDumpingReads(), postgres: postgres}
}

type minimalDumpingRouted struct {
	*argusadapter.MinimalDumpingReads
	postgres minimaldumpingservice.Repository
}

func (r minimalDumpingRouted) Process(ctx context.Context, percentageThreshold, sumThreshold float64) (int64, int64, error) {
	return r.postgres.Process(ctx, percentageThreshold, sumThreshold)
}

// MinimalDumpingRepository returns the repository the minimal-dumping service
// reads through.
func MinimalDumpingRepository(
	cfg *config.Config,
	client *argusadapter.Client,
	postgres minimaldumpingservice.Repository,
) minimaldumpingservice.Repository {
	if !routed(cfg, client, ModuleMinimalDumping) {
		return postgres
	}
	return minimalDumpingRouted{MinimalDumpingReads: client.MinimalDumpingReads(), postgres: postgres}
}

type acceleratedPaymentsRouted struct {
	*argusadapter.AcceleratedPaymentsReads
	postgres acceleratedpaymentsservice.Repository
}

func (r acceleratedPaymentsRouted) Process(ctx context.Context, paymentDays int, sumThreshold float64) (int64, int64, error) {
	return r.postgres.Process(ctx, paymentDays, sumThreshold)
}

// AcceleratedPaymentsRepository returns the repository the
// accelerated-payments service reads through.
func AcceleratedPaymentsRepository(
	cfg *config.Config,
	client *argusadapter.Client,
	postgres acceleratedpaymentsservice.Repository,
) acceleratedpaymentsservice.Repository {
	if !routed(cfg, client, ModuleAcceleratedPayments) {
		return postgres
	}
	return acceleratedPaymentsRouted{AcceleratedPaymentsReads: client.AcceleratedPaymentsReads(), postgres: postgres}
}

type contractSumIncreaseRouted struct {
	*argusadapter.ContractSumIncreaseReads
	postgres contractsumincreaseservice.Repository
}

func (r contractSumIncreaseRouted) Process(ctx context.Context, percentageThreshold, sumThreshold float64) error {
	return r.postgres.Process(ctx, percentageThreshold, sumThreshold)
}

// ContractSumIncreaseRepository returns the repository the
// contract-sum-increase service reads through.
func ContractSumIncreaseRepository(
	cfg *config.Config,
	client *argusadapter.Client,
	postgres contractsumincreaseservice.Repository,
) contractsumincreaseservice.Repository {
	if !routed(cfg, client, ModuleContractSumIncrease) {
		return postgres
	}
	return contractSumIncreaseRouted{ContractSumIncreaseReads: client.ContractSumIncreaseReads(), postgres: postgres}
}

type partnershipIntensityRouted struct {
	*argusadapter.PartnershipIntensityReads
	postgres partnershipintensityservice.Repository
}

func (r partnershipIntensityRouted) Process(ctx context.Context, threshold float64, minCount int) error {
	return r.postgres.Process(ctx, threshold, minCount)
}

// PartnershipIntensityRepository returns the repository the
// partnership-intensity service reads through.
func PartnershipIntensityRepository(
	cfg *config.Config,
	client *argusadapter.Client,
	postgres partnershipintensityservice.Repository,
) partnershipintensityservice.Repository {
	if !routed(cfg, client, ModulePartnershipIntensity) {
		return postgres
	}
	return partnershipIntensityRouted{PartnershipIntensityReads: client.PartnershipIntensityReads(), postgres: postgres}
}

// contractFragmentationRouted also leaves the processing cursor in
// PostgreSQL: it belongs to the PostgreSQL computation, not to the reads.
type contractFragmentationRouted struct {
	*argusadapter.ContractFragmentationReads
	postgres contractfragmentationservice.Repository
}

func (r contractFragmentationRouted) LastProcessedID(ctx context.Context, entity string) (int64, error) {
	return r.postgres.LastProcessedID(ctx, entity)
}

func (r contractFragmentationRouted) UpdateLastProcessedID(ctx context.Context, entity string, id int64) error {
	return r.postgres.UpdateLastProcessedID(ctx, entity, id)
}

func (r contractFragmentationRouted) MaxContractID(ctx context.Context) (int64, error) {
	return r.postgres.MaxContractID(ctx)
}

func (r contractFragmentationRouted) Process(ctx context.Context, monthRange int, minSum, maxSum float64) error {
	return r.postgres.Process(ctx, monthRange, minSum, maxSum)
}

// ContractFragmentationRepository returns the repository the
// contract-fragmentation service reads through.
func ContractFragmentationRepository(
	cfg *config.Config,
	client *argusadapter.Client,
	postgres contractfragmentationservice.Repository,
) contractfragmentationservice.Repository {
	if !routed(cfg, client, ModuleContractFragmentation) {
		return postgres
	}
	return contractFragmentationRouted{ContractFragmentationReads: client.ContractFragmentationReads(), postgres: postgres}
}

type anomalousPricesRouted struct {
	*argusadapter.AnomalousPricesReads
	postgres anomalouspricesservice.Repository
}

func (r anomalousPricesRouted) Process(ctx context.Context, threshold, minPrice float64, year *int) error {
	return r.postgres.Process(ctx, threshold, minPrice, year)
}

// AnomalousPricesRepository returns the repository the anomalous-prices
// service reads through.
func AnomalousPricesRepository(
	cfg *config.Config,
	client *argusadapter.Client,
	postgres anomalouspricesservice.Repository,
) anomalouspricesservice.Repository {
	if !routed(cfg, client, ModuleAnomalousPrices) {
		return postgres
	}
	return anomalousPricesRouted{AnomalousPricesReads: client.AnomalousPricesReads(), postgres: postgres}
}

// jointBiddersRouted leaves the contracts of a group in PostgreSQL: Argus
// stores which tenders a group shared, not the contracts of those tenders.
type jointBiddersRouted struct {
	*argusadapter.JointBiddersReads
	postgres jointbiddersservice.Repository
}

func (r jointBiddersRouted) GetJointBidderContracts(
	ctx context.Context,
	bins []string,
	year int32,
	month *int32,
	regions []int32,
	limit, offset int32,
) ([]contract.Contract, int64, error) {
	return r.postgres.GetJointBidderContracts(ctx, bins, year, month, regions, limit, offset)
}

func (r jointBiddersRouted) Process(ctx context.Context, now time.Time) (bool, error) {
	return r.postgres.Process(ctx, now)
}

// JointBiddersRepository returns the repository the joint-bidders service
// reads through.
func JointBiddersRepository(
	cfg *config.Config,
	client *argusadapter.Client,
	postgres jointbiddersservice.Repository,
) jointbiddersservice.Repository {
	if !routed(cfg, client, ModuleJointBidders) {
		return postgres
	}
	return jointBiddersRouted{JointBiddersReads: client.JointBiddersReads(), postgres: postgres}
}
