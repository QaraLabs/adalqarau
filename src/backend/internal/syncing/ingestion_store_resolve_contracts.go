package syncing

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
)

// Resolve prepares fetched contracts for the fact store: one snapshot per
// contract (the newest of the input), with the region and company BINs
// resolved. Regions are reference data, so a contract cannot be stored
// without them: failing to read them fails the page, which is retried.
func (r *IngestionStore) Resolve(ctx context.Context, contracts []contract.Contract) ([]contract.Contract, error) {
	lookup, err := r.loadRegionLookup(ctx)
	if err != nil {
		return nil, fmt.Errorf("resolve contracts: %w", err)
	}
	for i, c := range contracts {
		contracts[i].RegionID = r.determineRegionIDWithLookup(c.CustomerLegalAddress, lookup)
	}
	return newestContractSnapshots(r.updateBins(contracts)), nil
}

func (r *IngestionStore) loadRegionLookup(ctx context.Context) (*regionLookup, error) {
	now := time.Now()
	r.regionMu.RLock()
	cached, cachedAt := r.cachedRegions, r.regionsCachedAt
	r.regionMu.RUnlock()
	if cached != nil && now.Sub(cachedAt) < regionLookupCacheTTL {
		return cached, nil
	}

	regionMap, err := r.buildRegionMap(ctx)
	if err != nil {
		return nil, err
	}
	lookup := &regionLookup{
		regionMap:     regionMap,
		sortedAliases: sortedLongRegionAliases(regionMap),
	}
	r.regionMu.Lock()
	r.cachedRegions, r.regionsCachedAt = lookup, now
	r.regionMu.Unlock()
	return lookup, nil
}

func (r *IngestionStore) buildRegionMap(ctx context.Context) (map[string]int32, error) {
	rows, err := r.queries.ListRegions(ctx)
	if err != nil {
		return nil, fmt.Errorf("list regions: %w", err)
	}

	regions := make([]regionAliasSet, 0, len(rows))
	for _, row := range rows {
		regions = append(regions, regionAliasSet{
			regionID: row.RegionID,
			aliases:  row.Values,
		})
	}

	return r.buildSaveContractRegionMap(regions), nil
}

func (r *IngestionStore) determineRegionID(address string, regionMap map[string]int32) int32 {
	return r.determineRegionIDWithLookup(address, &regionLookup{
		regionMap:     regionMap,
		sortedAliases: sortedLongRegionAliases(regionMap),
	})
}

func (r *IngestionStore) determineRegionIDWithLookup(address string, lookup *regionLookup) int32 {
	normalizedAddress := normalizeRegionAlias(address)
	if normalizedAddress == "" {
		return 0
	}

	for _, part := range splitAddressParts(address) {
		if regionID, exists := lookup.regionMap[part]; exists {
			return regionID
		}
	}

	if isNumeric(normalizedAddress) {
		if regionID, exists := lookup.regionMap[normalizedAddress]; exists {
			return regionID
		}
		return 0
	}

	return findRegionIDInAddressWithAliases(normalizedAddress, lookup.regionMap, lookup.sortedAliases)
}

func isNumeric(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// updateBins resolves the BIN of both parties. The company card takes the first
// BIN known for the company. The contract row keeps the BIN the source states
// on the contract and, without one, takes that of the card: facts and cards
// are joined by it.
func (r *IngestionStore) updateBins(contracts []contract.Contract) []contract.Contract {
	for i := range contracts {
		c := &contracts[i]
		resolveParty(&c.CustomerBIN, &c.Customer)
		resolveParty(&c.SupplierBIN, &c.Supplier)
	}
	return contracts
}

func resolveParty(contractBIN *string, party *company.Company) {
	*contractBIN = strings.TrimSpace(*contractBIN)
	party.BIN = resolveBIN(
		strings.TrimSpace(party.BIN),
		*contractBIN,
		strings.TrimSpace(party.IIN),
		strings.TrimSpace(party.INN),
		strings.TrimSpace(party.UNP),
	)
	if *contractBIN == "" {
		*contractBIN = party.BIN
	}
}

func resolveBIN(bin, binFallback, iin, inn, unp string) string {
	if bin != "" {
		return bin
	}
	if binFallback != "" {
		return binFallback
	}
	if iin == "" {
		if inn == "" {
			inn = unp
		}
		iin = inn
	}
	return iin
}

// newestContractSnapshots keeps the newest whole snapshot per ID before batching.
// Valid source dates outrank missing/invalid dates; equal versions use the last
// response so nested evidence can refresh without a parent timestamp change.
func newestContractSnapshots(contracts []contract.Contract) []contract.Contract {
	unique := make(map[int64]contract.Contract, len(contracts))
	for _, c := range contracts {
		previous, exists := unique[c.ID]
		previousTime, previousValid := contract.ParseOWSTime(previous.LastUpdateDate)
		incomingTime, incomingValid := contract.ParseOWSTime(c.LastUpdateDate)
		if !exists || !previousValid || (incomingValid && !incomingTime.Before(previousTime)) {
			unique[c.ID] = c
		}
	}
	ids := make([]int64, 0, len(unique))
	for id := range unique {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	result := make([]contract.Contract, 0, len(unique))
	for _, id := range ids {
		result = append(result, unique[id])
	}
	return result
}

// MarkIngestion records that analysis inputs changed. Every write is bracketed
// by two marks, each committed on its own. The mark after the write is the one
// a nightly step relies on: a step that fingerprinted its inputs while the
// write was still open sees a different generation the next night. The mark
// before the write covers a process that dies between the write and that mark.
func (r *IngestionStore) MarkIngestion(ctx context.Context) error {
	if err := r.queries.BumpIngestionGeneration(ctx); err != nil {
		return fmt.Errorf("mark ingestion: %w", err)
	}
	return nil
}
