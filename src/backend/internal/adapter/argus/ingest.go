package argus

import (
	"context"
	"fmt"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	argusv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/argus/v1"
)

// ingestBatchSize keeps one request well below the Argus per-call limit of
// 5000 snapshots and its message size limit.
const ingestBatchSize = 1000

// IngestContracts sends full contract snapshots to Argus. Argus stores a
// snapshot once however often it is sent, so a failed call is safe to retry.
func (c *Client) IngestContracts(ctx context.Context, contracts []contract.Contract) error {
	for start := 0; start < len(contracts); start += ingestBatchSize {
		end := min(start+ingestBatchSize, len(contracts))
		snapshots := make([]*argusv1.ContractSnapshot, 0, end-start)
		for i := start; i < end; i++ {
			snapshots = append(snapshots, contractSnapshot(&contracts[i]))
		}
		request := connect.NewRequest(&argusv1.IngestContractsRequest{Snapshots: snapshots})
		if _, err := c.ingest.IngestContracts(ctx, request); err != nil {
			return fmt.Errorf("argus: ingest contracts: %w", err)
		}
	}
	return nil
}

// IngestTenderParticipants sends the complete participant list of one tender.
// An empty list is meaningful: it records that the tender has no participants.
func (c *Client) IngestTenderParticipants(
	ctx context.Context,
	trdBuyID int64,
	participants []contract.TenderParticipant,
) error {
	snapshot := &argusv1.TenderSnapshot{
		TrdBuyId:     trdBuyID,
		Participants: make([]*argusv1.TenderParticipant, 0, len(participants)),
	}
	for i := range participants {
		participant := &participants[i]
		snapshot.Participants = append(snapshot.Participants, &argusv1.TenderParticipant{
			Id:               participant.ID,
			SupplierId:       participant.SupplierID,
			SupplierBin:      participant.SupplierBIN,
			SupplierName:     participant.SupplierName,
			SupplierFullName: participant.SupplierFullName,
			DateApply:        sourceTime(participant.DateApply),
		})
	}
	request := connect.NewRequest(&argusv1.IngestTenderParticipantsRequest{
		Snapshots: []*argusv1.TenderSnapshot{snapshot},
	})
	if _, err := c.ingest.IngestTenderParticipants(ctx, request); err != nil {
		return fmt.Errorf("argus: ingest participants of tender %d: %w", trdBuyID, err)
	}
	return nil
}

// contractSnapshot maps a contract and its children as the source returned
// them. Argus keeps source data unfiltered; the rules that decide which rows
// count belong to the computations that read them.
func contractSnapshot(c *contract.Contract) *argusv1.ContractSnapshot {
	snapshot := &argusv1.ContractSnapshot{
		Contract: &argusv1.Contract{
			Id:                      c.ID,
			LastUpdateDate:          sourceTime(c.LastUpdateDate),
			RootId:                  c.RootID,
			ParentId:                c.ParentID,
			TrdBuyId:                c.TrdBuyID,
			TrdBuyNumberAnno:        c.TrdBuyNumberAnno,
			ContractNumberSys:       c.ContractNumberSys,
			FinYear:                 int32(c.FinYear),
			RegionId:                c.RegionID,
			CustomerBin:             c.CustomerBIN,
			SupplierBin:             c.SupplierBIN,
			CustomerLegalAddress:    c.CustomerLegalAddress,
			SupplierLegalAddress:    c.SupplierLegalAddress,
			ContractSum:             c.ContractSum,
			FaktSum:                 c.FaktSum,
			Deleted:                 c.Deleted != 0,
			RefContractStatusId:     c.RefContractStatusID,
			RefContractYearTypeId:   c.RefContractYearTypeID,
			RefSubjectTypeId:        c.RefSubjectTypeID,
			RefContractTypeId:       c.RefContractTypeID,
			RefContractCancelId:     c.RefContractCancelID,
			FaktTradeName:           c.FaktTradeName,
			FaktTradeNameKk:         c.FaktTradeNameKk,
			RefContractStatusName:   c.RefContractStatusName,
			RefContractStatusNameKk: c.RefContractStatusNameKk,
			RefContractCancelName:   c.RefContractCancelName,
			RefContractCancelNameKk: c.RefContractCancelNameKk,
			Crdate:                  sourceTime(c.CrDate),
			SignDate:                sourceTime(c.SignDate),
			EcEndDate:               sourceTime(c.EcEndDate),
			PlanExecDate:            sourceTime(c.PlanExecDate),
			FaktExecDate:            sourceTime(c.FaktExecDate),
			ContractEndDate:         sourceTime(c.ContractEndDate),
			RefCurrencyCode:         c.RefCurrencyCode,
			ExchangeRate:            c.ExchangeRate,
		},
		Plans:    make([]*argusv1.ContractPlan, 0, len(c.ContractUnits)),
		Acts:     make([]*argusv1.Act, 0, len(c.Acts)),
		Payments: make([]*argusv1.Payment, 0, len(c.ContractPayments)),
		Customer: companyCard(&c.Customer),
		Supplier: companyCard(&c.Supplier),
	}

	for _, unit := range c.ContractUnits {
		if unit.Plans == nil {
			continue
		}
		plan := unit.Plans
		snapshot.Plans = append(snapshot.Plans, &argusv1.ContractPlan{
			Id:                       plan.ID,
			RootrecordId:             plan.RootrecordID,
			RefTradeMethodsId:        plan.RefTradeMethodsID,
			RefEnstruCode:            plan.RefEnstruCode,
			RefUnitsCode:             plan.RefUnitsCode,
			CodeGu:                   plan.CodeGu,
			Count:                    plan.Count,
			Price:                    plan.Price,
			Amount:                   plan.Amount,
			Sum1:                     plan.Sum1,
			Prepayment:               plan.Prepayment,
			RefMonthsId:              plan.RefMonthsID,
			RefPlnPointStatusId:      plan.RefPlnPointStatusID,
			RefSubjectTypeId:         plan.RefSubjectTypeID,
			RefEnstruId:              plan.RefEnstruID,
			RefPointTypeId:           plan.RefPointTypeID,
			RefJustificationId:       plan.RefJustificationID,
			RefAmendmentAgreemTypeId: plan.RefAmendmentAgreemTypeID,
			RefAmendmAgreemJustifId:  plan.RefAmendmAgreemJustifID,
			CreatedinActId:           plan.CreatedinActID,
			ActiveActId:              plan.ActiveActID,
			IsActive:                 plan.IsActive != 0,
			IsDeleted:                plan.IsDeleted != 0,
			PlnPointYear:             int32(plan.PlnPointYear),
			DescRu:                   plan.DescRu,
			ExtraDescRu:              plan.ExtraDescRu,
			DescKk:                   plan.DescKk,
			ExtraDescKk:              plan.ExtraDescKk,
			SupplyDateRu:             plan.SupplyDateRu,
			DateCreate:               sourceTime(plan.DateCreate),
			Timestamp:                sourceTime(plan.Timestamp),
		})
	}

	for i := range c.Acts {
		act := &c.Acts[i]
		snapshot.Acts = append(snapshot.Acts, &argusv1.Act{
			Id:            act.ID,
			TypeAct:       act.TypeAct,
			NumberAct:     act.NumberAct,
			StatusId:      act.StatusID,
			StatusNameRu:  act.StatusNameRu,
			StatusNameKk:  act.StatusNameKk,
			IsDeleted:     act.IsDeleted != 0,
			DayOverdue:    int32(act.DayOverdue),
			SumAvans:      act.SumAvans,
			SumBeginning:  act.SumBeginning,
			SumFine:       act.SumFine,
			SumPreviously: act.SumPreviously,
			AktDate:       sourceTime(act.AktDate),
			ApproveDate:   sourceTime(act.ApproveDate),
			RevokeDate:    sourceTime(act.RevokeDate),
			CreateDateAct: sourceTime(act.CreateDateAct),
		})
	}

	for i := range c.ContractPayments {
		payment := &c.ContractPayments[i]
		snapshot.Payments = append(snapshot.Payments, &argusv1.Payment{
			Id:         payment.ID,
			ActId:      payment.ActID,
			PaySum:     payment.PaySum,
			Currency:   payment.Currency,
			Rate:       payment.Rate,
			PayDate:    sourceTime(payment.PayDate),
			CreateDate: sourceTime(payment.CreateDate),
		})
	}
	return snapshot
}

// companyCard maps a company card, or returns nil when the source sent none.
func companyCard(c *company.Company) *argusv1.Company {
	if c.BIN == "" {
		return nil
	}
	return &argusv1.Company{
		Pid:                 c.PID,
		Bin:                 c.BIN,
		NameRu:              c.NameRu,
		FullNameRu:          c.FullNameRu,
		NameKk:              c.NameKk,
		FullNameKk:          c.FullNameKk,
		Email:               c.Email,
		Phone:               c.Phone,
		Website:             c.Website,
		CountryCode:         c.CountryCode,
		Qvazi:               c.Qvazi != 0,
		Customer:            c.Customer != 0,
		Organizer:           c.Organizer != 0,
		MarkNationalCompany: c.MarkNationalCompany != 0,
		Supplier:            c.Supplier != 0,
		Year:                int32(c.Year),
		TypeSupplier:        int32(c.TypeSupplier),
	}
}

// sourceTime converts a portal timestamp. Empty and unparseable values map to
// nil, which Argus stores as "the source had no value".
func sourceTime(value string) *timestamppb.Timestamp {
	parsed, ok := contract.ParseOWSTime(value)
	if !ok {
		return nil
	}
	return timestamppb.New(parsed)
}
