package argus

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	argusadapter "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/argus"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	unloadexcelservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/unload_excel"
)

// PinForExport returns the client an export reads Argus through: one pinned
// to the build published when the export opens, so every page and every
// sheet of the export comes from that build even if another is published
// meanwhile. It returns nil when Argus is not configured.
func PinForExport(ctx context.Context, client *argusadapter.Client) (*argusadapter.Client, error) {
	if client == nil {
		return nil, nil
	}
	pinned, err := client.Pinned(ctx)
	if err != nil {
		return nil, fmt.Errorf("pin argus build for export: %w", err)
	}
	return pinned, nil
}

// allIndicatorsSnapshotRouted reads the indicator sheets of the
// all-indicators export from Argus for each routed module. The contract and
// payment sheets are facts and stay in the PostgreSQL snapshot, which also
// owns closing it.
//
// The client should be pinned (see PinForExport), so the routed sheets come
// from one build. That build and the PostgreSQL snapshot are separate
// snapshots: the indicator sheets match what the pages show, not the
// PostgreSQL state of the contract sheets. Routed reads run under ctx, the
// snapshot's own deadline, whatever context the caller passes.
type allIndicatorsSnapshotRouted struct {
	unloadexcelservice.AllIndicatorsSnapshot
	routed map[string]bool
	client *argusadapter.Client
	ctx    context.Context
}

// AllIndicatorsSnapshot returns the snapshot the all-indicators export reads
// through: postgres itself when none of its indicators is routed. ctx bounds
// the routed reads; pass the PostgreSQL snapshot's context so its deadline
// bounds the whole export.
func AllIndicatorsSnapshot(
	ctx context.Context,
	cfg *config.Config,
	client *argusadapter.Client,
	postgres unloadexcelservice.AllIndicatorsSnapshot,
) unloadexcelservice.AllIndicatorsSnapshot {
	routedModules := make(map[string]bool)
	for _, module := range []string{
		ModuleContractSumIncrease, ModulePartnershipIntensity, ModuleAcceleratedPayments,
		ModuleSuperDumping, ModuleMinimalDumping,
	} {
		if routed(cfg, client, module) {
			routedModules[module] = true
		}
	}
	if len(routedModules) == 0 {
		return postgres
	}
	return allIndicatorsSnapshotRouted{AllIndicatorsSnapshot: postgres, routed: routedModules, client: client, ctx: ctx}
}

func (s allIndicatorsSnapshotRouted) ListContractDiffs(
	_ context.Context, filter export.GetIndicatorFilter, afterID int64, limit int32,
) ([]analysis.ContractDiff, error) {
	if s.routed[ModuleContractSumIncrease] {
		return s.client.ContractSumIncreaseReads().ListExportBatch(s.ctx, filter, afterID, limit)
	}
	return s.AllIndicatorsSnapshot.ListContractDiffs(s.ctx, filter, afterID, limit)
}

func (s allIndicatorsSnapshotRouted) ListCustomerSupplierPairs(
	_ context.Context, filter export.GetIndicatorFilter, afterID int64, limit int32,
) ([]analysis.CustomerSupplierPair, error) {
	if s.routed[ModulePartnershipIntensity] {
		return s.client.PartnershipIntensityReads().ListExportBatch(s.ctx, filter, afterID, limit)
	}
	return s.AllIndicatorsSnapshot.ListCustomerSupplierPairs(s.ctx, filter, afterID, limit)
}

func (s allIndicatorsSnapshotRouted) ListProblematicContracts(
	_ context.Context, filter export.GetIndicatorFilter, afterID int64, limit int32,
) ([]analysis.ProblematicContract, error) {
	if s.routed[ModuleAcceleratedPayments] {
		return s.client.AcceleratedPaymentsReads().ListExportBatch(s.ctx, filter, afterID, limit)
	}
	return s.AllIndicatorsSnapshot.ListProblematicContracts(s.ctx, filter, afterID, limit)
}

func (s allIndicatorsSnapshotRouted) ListDumpingContracts(
	_ context.Context, filter export.GetIndicatorFilter, afterID int64, limit int32,
) ([]analysis.DumpingContract, error) {
	if s.routed[ModuleSuperDumping] {
		return s.client.SuperDumpingReads().ListExportBatch(s.ctx, filter, afterID, limit)
	}
	return s.AllIndicatorsSnapshot.ListDumpingContracts(s.ctx, filter, afterID, limit)
}

func (s allIndicatorsSnapshotRouted) ListMinimalDumpingContracts(
	_ context.Context, filter export.GetIndicatorFilter, afterID int64, limit int32,
) ([]analysis.MinimalDumpingContract, error) {
	if s.routed[ModuleMinimalDumping] {
		return s.client.MinimalDumpingReads().ListExportBatch(s.ctx, filter, afterID, limit)
	}
	return s.AllIndicatorsSnapshot.ListMinimalDumpingContracts(s.ctx, filter, afterID, limit)
}
