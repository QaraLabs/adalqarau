// Package ingest writes source snapshots to the landing tables.
package ingest

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	"github.com/shopspring/decimal"
	"golang.org/x/sync/errgroup"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/chdb"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

// MaxSnapshotsPerCall bounds one ingest call.
const MaxSnapshotsPerCall = 5000

// ErrInvalid marks a request the caller must fix before retrying.
var ErrInvalid = errors.New("invalid ingest request")

// Store writes snapshots. It is safe for concurrent use.
type Store struct {
	db  *chdb.DB
	now func() time.Time
}

// NewStore returns a Store writing to the base database of db.
func NewStore(db *chdb.DB) *Store {
	return &Store{db: db, now: time.Now}
}

// Contracts stores contract snapshots. Children are written before the
// contract rows that make them current, so a call interrupted halfway leaves
// the previous state in place and a retry completes it.
func (s *Store) Contracts(ctx context.Context, snapshots []*analyticsv1.ContractSnapshot) error {
	if len(snapshots) > MaxSnapshotsPerCall {
		return fmt.Errorf("%w: %d snapshots exceed the limit of %d", ErrInvalid, len(snapshots), MaxSnapshotsPerCall)
	}
	for i, snapshot := range snapshots {
		if snapshot.GetContract().GetId() == 0 {
			return fmt.Errorf("%w: snapshot %d has no contract id", ErrInvalid, i)
		}
		if err := checkAmounts(snapshot); err != nil {
			return err
		}
	}
	if len(snapshots) == 0 {
		return nil
	}

	ingestedAt := s.now().UTC()
	hashes := make([]uint64, len(snapshots))
	for i, snapshot := range snapshots {
		hash, err := snapshotHash(snapshot)
		if err != nil {
			return fmt.Errorf("ingest contracts: hash contract %d: %w", snapshot.GetContract().GetId(), err)
		}
		hashes[i] = hash
	}

	hasPlans, hasActs, hasPayments := false, false, false
	type companyKey struct {
		bin string
		pid int64
	}
	companiesByKey := make(map[companyKey]*analyticsv1.Company, len(snapshots)*2)
	companyOrder := make([]companyKey, 0, len(snapshots)*2)
	for _, snapshot := range snapshots {
		if len(snapshot.GetPlans()) > 0 {
			hasPlans = true
		}
		if len(snapshot.GetActs()) > 0 {
			hasActs = true
		}
		if len(snapshot.GetPayments()) > 0 {
			hasPayments = true
		}
		for _, company := range []*analyticsv1.Company{snapshot.GetCustomer(), snapshot.GetSupplier()} {
			if company.GetBin() == "" {
				continue
			}
			key := companyKey{bin: company.GetBin(), pid: company.GetPid()}
			if _, seen := companiesByKey[key]; !seen {
				companyOrder = append(companyOrder, key)
			}
			companiesByKey[key] = company
		}
	}

	// Child tables are independent of each other and must all be durable before
	// contract_snapshots; inserting them concurrently overlaps async_insert waits.
	g, gctx := errgroup.WithContext(ctx)
	if hasPlans {
		g.Go(func() error {
			if err := s.insert(gctx, "contract_plan_snapshots", func(batch driver.Batch) error {
				for i, snapshot := range snapshots {
					for ordinal, plan := range snapshot.GetPlans() {
						if err := appendPlan(batch, snapshot.GetContract().GetId(), hashes[i], uint32(ordinal), ingestedAt, plan); err != nil {
							return err
						}
					}
				}
				return nil
			}); err != nil {
				return fmt.Errorf("ingest contracts: plans: %w", err)
			}
			return nil
		})
	}
	if hasActs {
		g.Go(func() error {
			if err := s.insert(gctx, "contract_act_snapshots", func(batch driver.Batch) error {
				for i, snapshot := range snapshots {
					for ordinal, act := range snapshot.GetActs() {
						if err := appendAct(batch, snapshot.GetContract().GetId(), hashes[i], uint32(ordinal), ingestedAt, act); err != nil {
							return err
						}
					}
				}
				return nil
			}); err != nil {
				return fmt.Errorf("ingest contracts: acts: %w", err)
			}
			return nil
		})
	}
	if hasPayments {
		g.Go(func() error {
			if err := s.insert(gctx, "contract_payment_snapshots", func(batch driver.Batch) error {
				for i, snapshot := range snapshots {
					for ordinal, payment := range snapshot.GetPayments() {
						if err := appendPayment(batch, snapshot.GetContract().GetId(), hashes[i], uint32(ordinal), ingestedAt, payment); err != nil {
							return err
						}
					}
				}
				return nil
			}); err != nil {
				return fmt.Errorf("ingest contracts: payments: %w", err)
			}
			return nil
		})
	}
	if len(companyOrder) > 0 {
		g.Go(func() error {
			if err := s.insert(gctx, "companies", func(batch driver.Batch) error {
				for _, key := range companyOrder {
					if err := appendCompany(batch, ingestedAt, companiesByKey[key]); err != nil {
						return err
					}
				}
				return nil
			}); err != nil {
				return fmt.Errorf("ingest contracts: companies: %w", err)
			}
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		return err
	}

	if err := s.insert(ctx, "contract_snapshots", func(batch driver.Batch) error {
		for i, snapshot := range snapshots {
			if err := appendContract(batch, hashes[i], ingestedAt, snapshot.GetContract()); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return fmt.Errorf("ingest contracts: contracts: %w", err)
	}
	return nil
}

// TenderParticipants stores the complete participant list of each tender.
func (s *Store) TenderParticipants(ctx context.Context, snapshots []*analyticsv1.TenderSnapshot) error {
	if len(snapshots) > MaxSnapshotsPerCall {
		return fmt.Errorf("%w: %d snapshots exceed the limit of %d", ErrInvalid, len(snapshots), MaxSnapshotsPerCall)
	}
	for i, snapshot := range snapshots {
		if snapshot.GetTrdBuyId() == 0 {
			return fmt.Errorf("%w: snapshot %d has no tender id", ErrInvalid, i)
		}
	}
	if len(snapshots) == 0 {
		return nil
	}

	ingestedAt := s.now().UTC()
	hashes := make([]uint64, len(snapshots))
	for i, snapshot := range snapshots {
		hash, err := snapshotHash(snapshot)
		if err != nil {
			return fmt.Errorf("ingest tender participants: hash tender %d: %w", snapshot.GetTrdBuyId(), err)
		}
		hashes[i] = hash
	}

	hasParticipants := false
	for _, snapshot := range snapshots {
		if len(snapshot.GetParticipants()) > 0 {
			hasParticipants = true
			break
		}
	}
	if hasParticipants {
		if err := s.insert(ctx, "tender_participant_snapshots", func(batch driver.Batch) error {
			for i, snapshot := range snapshots {
				for ordinal, participant := range snapshot.GetParticipants() {
					err := batch.Append(
						snapshot.GetTrdBuyId(), hashes[i], uint32(ordinal), ingestedAt,
						participant.GetId(), participant.GetSupplierId(), participant.GetSupplierBin(),
						participant.GetSupplierName(), participant.GetSupplierFullName(),
						optionalTime(participant.GetDateApply()),
					)
					if err != nil {
						return err
					}
				}
			}
			return nil
		}); err != nil {
			return fmt.Errorf("ingest tender participants: participants: %w", err)
		}
	}

	if err := s.insert(ctx, "tender_snapshots", func(batch driver.Batch) error {
		for i, snapshot := range snapshots {
			err := batch.Append(snapshot.GetTrdBuyId(), hashes[i], ingestedAt, uint32(len(snapshot.GetParticipants())))
			if err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return fmt.Errorf("ingest tender participants: tenders: %w", err)
	}
	return nil
}

// ReferencePrices stores reference prices. Each price is a snapshot of its
// own: the latest one ingested for a catalogue code, unit, and year is current.
func (s *Store) ReferencePrices(ctx context.Context, prices []*analyticsv1.ReferencePrice) error {
	if len(prices) > MaxSnapshotsPerCall {
		return fmt.Errorf("%w: %d prices exceed the limit of %d", ErrInvalid, len(prices), MaxSnapshotsPerCall)
	}
	for i, price := range prices {
		if err := checkReferencePrice(price); err != nil {
			return fmt.Errorf("%w: price %d %v", ErrInvalid, i, err)
		}
	}
	if len(prices) == 0 {
		return nil
	}

	ingestedAt := s.now().UTC()
	hashes := make([]uint64, len(prices))
	for i, price := range prices {
		hash, err := snapshotHash(price)
		if err != nil {
			return fmt.Errorf("ingest reference prices: hash price of %s: %w", price.GetRefEnstruCode(), err)
		}
		hashes[i] = hash
	}

	if err := s.insert(ctx, "reference_price_snapshots", func(batch driver.Batch) error {
		for i, price := range prices {
			if err := appendReferencePrice(batch, hashes[i], ingestedAt, price); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return fmt.Errorf("ingest reference prices: %w", err)
	}
	return nil
}

// RNUEntries stores a page of a generation of the register. The generation
// row is written last, so a page that failed leaves it incomplete.
func (s *Store) RNUEntries(ctx context.Context, generation *analyticsv1.Generation, entries []*analyticsv1.RNUEntry) error {
	if err := checkGeneration(generation, len(entries)); err != nil {
		return err
	}
	for i, entry := range entries {
		if entry.GetSourceEntryId() == "" {
			return fmt.Errorf("%w: entry %d has no identifier", ErrInvalid, i)
		}
	}

	ingestedAt := s.now().UTC()
	if len(entries) > 0 {
		err := s.insert(ctx, s.db.Base()+".rnu_entry_snapshots", func(batch driver.Batch) error {
			for _, entry := range entries {
				if appendErr := appendRNUEntry(batch, generation.GetId(), ingestedAt, entry); appendErr != nil {
					return appendErr
				}
			}
			return nil
		})
		if err != nil {
			return fmt.Errorf("ingest RNU entries: %w", err)
		}
	}
	if !generation.GetComplete() {
		return nil
	}
	if err := s.insert(ctx, s.db.Base()+".rnu_generations", func(batch driver.Batch) error {
		return batch.Append(generation.GetId(), ingestedAt)
	}); err != nil {
		return fmt.Errorf("ingest RNU entries: complete generation: %w", err)
	}
	return nil
}

// ActiveTenders stores a page of a generation of the open tenders. Items are
// written before their tenders and the generation row last, so a page that
// failed leaves the generation incomplete.
func (s *Store) ActiveTenders(
	ctx context.Context,
	generation *analyticsv1.Generation,
	windowStart *timestamppb.Timestamp,
	tenders []*analyticsv1.ActiveTender,
) error {
	if err := checkGeneration(generation, len(tenders)); err != nil {
		return err
	}
	if windowStart == nil {
		return fmt.Errorf("%w: a generation of tenders needs a window start", ErrInvalid)
	}
	for _, tender := range tenders {
		if err := checkActiveTender(tender); err != nil {
			return err
		}
	}

	ingestedAt := s.now().UTC()
	hasItems := false
	for _, tender := range tenders {
		if len(tender.GetItems()) > 0 {
			hasItems = true
			break
		}
	}
	if hasItems {
		err := s.insert(ctx, s.db.Base()+".active_tender_item_snapshots", func(batch driver.Batch) error {
			for _, tender := range tenders {
				for ordinal, item := range tender.GetItems() {
					if appendErr := appendActiveTenderItem(batch, generation.GetId(), tender.GetId(), uint32(ordinal), ingestedAt, item); appendErr != nil {
						return appendErr
					}
				}
			}
			return nil
		})
		if err != nil {
			return fmt.Errorf("ingest active tenders: items: %w", err)
		}
	}
	if len(tenders) > 0 {
		err := s.insert(ctx, s.db.Base()+".active_tender_snapshots", func(batch driver.Batch) error {
			for _, tender := range tenders {
				if appendErr := appendActiveTender(batch, generation.GetId(), ingestedAt, tender); appendErr != nil {
					return appendErr
				}
			}
			return nil
		})
		if err != nil {
			return fmt.Errorf("ingest active tenders: %w", err)
		}
	}
	if !generation.GetComplete() {
		return nil
	}
	if err := s.insert(ctx, s.db.Base()+".active_tender_generations", func(batch driver.Batch) error {
		return batch.Append(generation.GetId(), windowStart.AsTime(), ingestedAt)
	}); err != nil {
		return fmt.Errorf("ingest active tenders: complete generation: %w", err)
	}
	return nil
}

func checkGeneration(generation *analyticsv1.Generation, rows int) error {
	if generation.GetId() <= 0 {
		return fmt.Errorf("%w: generation %d is not positive", ErrInvalid, generation.GetId())
	}
	if rows > MaxSnapshotsPerCall {
		return fmt.Errorf("%w: %d rows exceed the limit of %d", ErrInvalid, rows, MaxSnapshotsPerCall)
	}
	return nil
}

// checkActiveTender rejects a tender that cannot be identified, placed in
// time, or stored.
func checkActiveTender(tender *analyticsv1.ActiveTender) error {
	if tender.GetId() == 0 {
		return fmt.Errorf("%w: a tender has no identifier", ErrInvalid)
	}
	if tender.GetPublishedAt() == nil || tender.GetApplicationDeadline() == nil {
		return fmt.Errorf("%w: tender %d has no publication date or deadline", ErrInvalid, tender.GetId())
	}
	amounts := []float64{tender.GetTotalSum()}
	for _, item := range tender.GetItems() {
		amounts = append(amounts, item.GetAmount())
	}
	for _, amount := range amounts {
		// The comparison is false for NaN, which is rejected as well.
		if !(math.Abs(amount) <= maxAmount) {
			return fmt.Errorf("%w: tender %d has an amount out of range: %v", ErrInvalid, tender.GetId(), amount)
		}
	}
	return nil
}

// checkReferencePrice rejects a price that cannot be identified or stored.
// The year must fit the schema: a price for an unknown year matches nothing.
func checkReferencePrice(price *analyticsv1.ReferencePrice) error {
	switch {
	case price.GetRefEnstruCode() == "" || price.GetRefUnitsCode() == "":
		return errors.New("has no catalogue code or unit")
	case price.GetYear() <= 0 || price.GetYear() > math.MaxUint16:
		return fmt.Errorf("has year %d", price.GetYear())
	case price.GetRecordCount() < 0:
		return fmt.Errorf("has record count %d", price.GetRecordCount())
	// The comparison is false for NaN, which is rejected as well.
	case !(price.GetMedianPrice() >= 0 && price.GetMedianPrice() <= maxAmount):
		return fmt.Errorf("has a median price out of range: %v", price.GetMedianPrice())
	}
	return nil
}

// insert sends one batch to a landing table. Source pages are small, so the
// server buffers them (async_insert) instead of creating a part per call; the
// call still returns only after the data is durable.
func (s *Store) insert(ctx context.Context, table string, fill func(driver.Batch) error) error {
	ctx = clickhouse.Context(ctx, clickhouse.WithSettings(clickhouse.Settings{
		"async_insert":          1,
		"wait_for_async_insert": 1,
	}))
	batch, err := s.db.PrepareBatch(ctx, "INSERT INTO "+table)
	if err != nil {
		return fmt.Errorf("prepare batch: %w", err)
	}
	if err = fill(batch); err != nil {
		_ = batch.Abort()
		return fmt.Errorf("append row: %w", err)
	}
	if batch.Rows() == 0 {
		return batch.Abort()
	}
	if err = batch.Send(); err != nil {
		return fmt.Errorf("send batch: %w", err)
	}
	return nil
}

// snapshotHash identifies the content of a snapshot. Two snapshots with the
// same hash are the same data, so storing either is enough.
func snapshotHash(message proto.Message) (uint64, error) {
	encoded, err := proto.MarshalOptions{Deterministic: true}.Marshal(message)
	if err != nil {
		return 0, err
	}
	sum := sha256.Sum256(encoded)
	return binary.BigEndian.Uint64(sum[:8]), nil
}

func optionalTime(value *timestamppb.Timestamp) *time.Time {
	if value == nil {
		return nil
	}
	converted := value.AsTime()
	return &converted
}

// requiredTime maps an unset source time to the epoch, which sorts before
// every real modification time.
func requiredTime(value *timestamppb.Timestamp) time.Time {
	if value == nil {
		return time.Unix(0, 0).UTC()
	}
	return value.AsTime()
}

// maxAmount is the largest magnitude the Decimal(18, 2) money columns hold.
const maxAmount = 9_999_999_999_999_999

// money converts a source amount to the exact decimal the schema stores,
// rounded to tiyn. The caller has checked the amount with checkAmounts.
func money(amount float64) decimal.Decimal {
	return decimal.NewFromFloat(amount).Round(2)
}

// checkAmounts rejects amounts the money columns cannot represent, naming the
// contract, so that one corrupt source value is reported instead of failing
// the whole batch with a storage error.
func checkAmounts(snapshot *analyticsv1.ContractSnapshot) error {
	contract := snapshot.GetContract()
	amounts := []float64{contract.GetContractSum(), contract.GetFaktSum()}
	for _, plan := range snapshot.GetPlans() {
		amounts = append(amounts, plan.GetPrice(), plan.GetAmount(), plan.GetSum1(), plan.GetPrepayment())
	}
	for _, act := range snapshot.GetActs() {
		amounts = append(amounts, act.GetSumAvans(), act.GetSumBeginning(), act.GetSumFine(), act.GetSumPreviously())
	}
	for _, payment := range snapshot.GetPayments() {
		amounts = append(amounts, payment.GetPaySum())
	}
	for _, amount := range amounts {
		// The comparison is false for NaN, which is rejected as well.
		if !(math.Abs(amount) <= maxAmount) {
			return fmt.Errorf("%w: contract %d has an amount out of range: %v", ErrInvalid, contract.GetId(), amount)
		}
	}
	return nil
}

// smallUint stores identifiers the schema keeps in 16 bits. Values outside
// the range are source noise and become 0, the schema's "unknown".
func smallUint(value int32) uint16 {
	if value < 0 || value > 65535 {
		return 0
	}
	return uint16(value)
}
