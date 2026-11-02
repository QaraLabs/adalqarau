package ingest

import (
	"time"

	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	"github.com/shopspring/decimal"

	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

// The append functions list values in the column order of the landing tables
// in chdb/schema. TestLandingRowsMatchSnapshots fails when
// a value lands in the wrong column.

func appendContract(batch driver.Batch, hash uint64, ingestedAt time.Time, c *analyticsv1.Contract) error {
	return batch.Append(
		c.GetId(), requiredTime(c.GetLastUpdateDate()), hash, ingestedAt,
		c.GetRootId(), c.GetParentId(), c.GetTrdBuyId(), c.GetTrdBuyNumberAnno(), c.GetContractNumberSys(),
		smallUint(c.GetFinYear()), smallUint(c.GetRegionId()),
		c.GetCustomerBin(), c.GetSupplierBin(), c.GetCustomerLegalAddress(), c.GetSupplierLegalAddress(),
		money(c.GetContractSum()), money(c.GetFaktSum()), c.GetDeleted(),
		c.GetRefContractStatusId(), c.GetRefContractYearTypeId(), c.GetRefSubjectTypeId(),
		c.GetRefContractTypeId(), c.GetRefContractCancelId(),
		c.GetFaktTradeName(), c.GetFaktTradeNameKk(),
		c.GetRefContractStatusName(), c.GetRefContractStatusNameKk(),
		c.GetRefContractCancelName(), c.GetRefContractCancelNameKk(),
		optionalTime(c.GetCrdate()), optionalTime(c.GetSignDate()), optionalTime(c.GetEcEndDate()),
		optionalTime(c.GetPlanExecDate()), optionalTime(c.GetFaktExecDate()), optionalTime(c.GetContractEndDate()),
		c.GetRefCurrencyCode(), c.GetExchangeRate(),
	)
}

func appendPlan(batch driver.Batch, contractID int64, hash uint64, ordinal uint32, ingestedAt time.Time, p *analyticsv1.ContractPlan) error {
	return batch.Append(
		contractID, hash, ordinal, ingestedAt,
		p.GetId(), p.GetRootrecordId(), p.GetRefTradeMethodsId(),
		p.GetRefEnstruCode(), p.GetRefUnitsCode(), p.GetCodeGu(),
		p.GetCount(), money(p.GetPrice()), money(p.GetAmount()), money(p.GetSum1()), money(p.GetPrepayment()),
		p.GetRefMonthsId(), p.GetRefPlnPointStatusId(), p.GetRefSubjectTypeId(), p.GetRefEnstruId(),
		p.GetRefPointTypeId(), p.GetRefJustificationId(), p.GetRefAmendmentAgreemTypeId(),
		p.GetRefAmendmAgreemJustifId(), p.GetCreatedinActId(), p.GetActiveActId(),
		p.GetIsActive(), p.GetIsDeleted(), smallUint(p.GetPlnPointYear()),
		p.GetDescRu(), p.GetExtraDescRu(), p.GetDescKk(), p.GetExtraDescKk(), p.GetSupplyDateRu(),
		optionalTime(p.GetDateCreate()), optionalTime(p.GetTimestamp()),
	)
}

func appendAct(batch driver.Batch, contractID int64, hash uint64, ordinal uint32, ingestedAt time.Time, a *analyticsv1.Act) error {
	return batch.Append(
		contractID, hash, ordinal, ingestedAt,
		a.GetId(), a.GetTypeAct(), a.GetNumberAct(),
		a.GetStatusId(), a.GetStatusNameRu(), a.GetStatusNameKk(),
		a.GetIsDeleted(), a.GetDayOverdue(),
		money(a.GetSumAvans()), money(a.GetSumBeginning()), money(a.GetSumFine()), money(a.GetSumPreviously()),
		optionalTime(a.GetAktDate()), optionalTime(a.GetApproveDate()),
		optionalTime(a.GetRevokeDate()), optionalTime(a.GetCreateDateAct()),
	)
}

func appendPayment(batch driver.Batch, contractID int64, hash uint64, ordinal uint32, ingestedAt time.Time, p *analyticsv1.Payment) error {
	return batch.Append(
		contractID, hash, ordinal, ingestedAt,
		p.GetId(), p.GetActId(), money(p.GetPaySum()), p.GetCurrency(), p.GetRate(),
		optionalTime(p.GetPayDate()), optionalTime(p.GetCreateDate()),
	)
}

func appendCompany(batch driver.Batch, ingestedAt time.Time, c *analyticsv1.Company) error {
	return batch.Append(
		c.GetBin(), c.GetPid(), ingestedAt,
		c.GetNameRu(), c.GetFullNameRu(), c.GetNameKk(), c.GetFullNameKk(),
		c.GetEmail(), c.GetPhone(), c.GetWebsite(), c.GetCountryCode(),
		c.GetQvazi(), c.GetCustomer(), c.GetOrganizer(), c.GetMarkNationalCompany(), c.GetSupplier(),
		smallUint(c.GetYear()), c.GetTypeSupplier(),
	)
}

func appendRNUEntry(batch driver.Batch, generation int64, ingestedAt time.Time, e *analyticsv1.RNUEntry) error {
	return batch.Append(
		generation, e.GetSourceEntryId(), ingestedAt,
		e.GetRnuId(), e.GetSupplierBin(), e.GetSupplierNameRu(), e.GetSupplierNameKk(),
		e.GetReasonId(), e.GetSourceSystemId(),
		optionalTime(e.GetStartDate()), optionalTime(e.GetEndDate()), optionalTime(e.GetIndexDate()),
	)
}

func appendActiveTender(batch driver.Batch, generation int64, ingestedAt time.Time, t *analyticsv1.ActiveTender) error {
	return batch.Append(
		generation, t.GetId(), ingestedAt,
		t.GetNumber(), t.GetNameRu(), t.GetNameKk(),
		t.GetCustomerBin(), t.GetCustomerNameRu(), t.GetCustomerNameKk(), t.GetCustomerRegionId(),
		t.GetPublishedAt().AsTime(), t.GetApplicationDeadline().AsTime(),
		t.GetStatusId(), t.GetStatusRu(), t.GetStatusKk(), money(t.GetTotalSum()),
	)
}

func appendActiveTenderItem(
	batch driver.Batch, generation, tenderID int64, ordinal uint32, ingestedAt time.Time, i *analyticsv1.ActiveTenderItem,
) error {
	return batch.Append(
		generation, tenderID, ordinal, ingestedAt,
		i.GetId(), i.GetLotId(), i.GetNameRu(), i.GetNameKk(),
		i.GetEnstruCode(), i.GetUnitCode(), i.GetQuantity(), money(i.GetAmount()),
	)
}

// referencePriceScale is the scale of reference_price_snapshots.median_price.
const referencePriceScale = 19

func appendReferencePrice(batch driver.Batch, hash uint64, ingestedAt time.Time, p *analyticsv1.ReferencePrice) error {
	return batch.Append(
		p.GetRefEnstruCode(), p.GetRefUnitsCode(), smallUint(p.GetYear()), hash, ingestedAt,
		uint32(p.GetRecordCount()),
		// The shortest decimal form of the value, which is what PostgreSQL
		// stores for the same price.
		decimal.NewFromFloat(p.GetMedianPrice()).Round(referencePriceScale),
	)
}
