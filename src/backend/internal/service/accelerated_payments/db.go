package acceleratedpayments

import (
	"context"
	"fmt"
	"time"

	"github.com/samber/lo"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/sqlcutil"
)

const (
	contractStatusID   = 390
	contractYearTypeID = 1
	contractTypeID     = 1
)

const (
	subjectTypeCustomer = 2
	subjectTypeSupplier = 3
)

func (s *Service) ListExportBatch(
	ctx context.Context,
	filter export.GetIndicatorFilter,
	afterID int64,
	limit int32,
) ([]analysis.ProblematicContract, error) {
	params := buildProblematicContractsParams(filter)
	rows, err := s.queries.ListProblematicContractsExportBatch(ctx, db.ListProblematicContractsExportBatchParams{
		AfterID:         afterID,
		Status:          params.Status,
		Year:            params.Year,
		RegionIds:       params.RegionIds,
		TradeMethodName: params.TradeMethodName,
		CustomerSearch:  params.CustomerSearch,
		SupplierSearch:  params.SupplierSearch,
		IDSearch:        params.IDSearch,
		LimitCount:      limit,
	})
	if err != nil {
		return nil, fmt.Errorf("list problematic contracts export batch: %w", err)
	}
	contracts := make([]analysis.ProblematicContract, 0, len(rows))
	for _, row := range rows {
		contracts = append(contracts, analysis.ProblematicContract{
			ID: row.ID, ContractNumberSys: row.ContractNumberSys, CrDate: row.PcCrdate,
			PayDate: row.PcPayDate, PaySum: row.PaySum, ActTypes: row.ActTypes,
			CustomerBIN: row.CustomerBin, SupplierBIN: row.SupplierBin,
			FaktTradeName: row.FaktTradeName, Status: common.IndicatorStatus(row.Status),
			Reason: row.Reason, AssignedTo: row.AssignedTo, AssignedToName: row.AssignedToName,
			LastContractDate: sqlcutil.AnyStringOrNil(row.LastContractDate),
		})
	}
	return contracts, nil
}

func (s *Service) getProblematicContracts(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]analysis.ProblematicContract, error) {
	const op = "accelerated_payments.Service.getProblematicContracts"

	params := buildProblematicContractsParams(filter)

	var contracts []analysis.ProblematicContract
	if filter.IsFetchAll {
		rows, err := s.queries.GetProblematicContractsAll(ctx, db.GetProblematicContractsAllParams{
			Status:          params.Status,
			Year:            params.Year,
			RegionIds:       params.RegionIds,
			TradeMethodName: params.TradeMethodName,
			CustomerSearch:  params.CustomerSearch,
			SupplierSearch:  params.SupplierSearch,
			IDSearch:        params.IDSearch,
		})
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		contracts = mapProblematicContractsAll(rows)
	} else {
		rows, err := s.queries.GetProblematicContracts(ctx, params)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		contracts = mapProblematicContracts(rows)
	}

	return contracts, nil
}

func buildProblematicContractsParams(
	filter export.GetIndicatorFilter,
) db.GetProblematicContractsParams {
	sortField, sortAsc := sqlcutil.SelectSort(filter.SortCriteria, map[string]string{
		"id":           "id",
		"pay_sum":      "pay_sum",
		"customer_bin": "customer_bin",
		"supplier_bin": "supplier_bin",
		"status":       "status",
	})

	return db.GetProblematicContractsParams{
		Status:          lo.EmptyableToPtr(filter.Status),
		Year:            lo.EmptyableToPtr(filter.Year),
		RegionIds:       filter.Regions.ToInt32s(),
		TradeMethodName: lo.EmptyableToPtr(filter.FaktTradeMethod),
		CustomerSearch:  lo.EmptyableToPtr(filter.SearchText.Customer),
		SupplierSearch:  lo.EmptyableToPtr(filter.SearchText.Supplier),
		IDSearch:        lo.EmptyableToPtr(filter.SearchText.ID),
		SortField:       sortField,
		SortAsc:         sortAsc,
		OffsetCount:     filter.Offset,
		LimitCount:      filter.Limit,
	}
}

func mapProblematicContracts(rows []db.GetProblematicContractsRow) []analysis.ProblematicContract {
	contracts := make([]analysis.ProblematicContract, 0, len(rows))
	for _, row := range rows {
		contracts = append(contracts, analysis.ProblematicContract{
			ID:                row.ID,
			ContractNumberSys: row.ContractNumberSys,
			CrDate:            row.PcCrdate,
			PayDate:           row.PcPayDate,
			PaySum:            row.PaySum,
			ActTypes:          row.ActTypes,
			CustomerBIN:       row.CustomerBin,
			SupplierBIN:       row.SupplierBin,
			FaktTradeName:     row.FaktTradeName,
			Status:            common.IndicatorStatus(row.Status),
			Reason:            row.Reason,
			AssignedTo:        row.AssignedTo,
			AssignedToName:    row.AssignedToName,
			LastContractDate:  sqlcutil.AnyStringOrNil(row.LastContractDate),
		})
	}

	return contracts
}

func mapProblematicContractsAll(
	rows []db.GetProblematicContractsAllRow,
) []analysis.ProblematicContract {
	contracts := make([]analysis.ProblematicContract, 0, len(rows))
	for _, row := range rows {
		contracts = append(contracts, analysis.ProblematicContract{
			ID:                row.ID,
			ContractNumberSys: row.ContractNumberSys,
			CrDate:            row.PcCrdate,
			PayDate:           row.PcPayDate,
			PaySum:            row.PaySum,
			ActTypes:          row.ActTypes,
			CustomerBIN:       row.CustomerBin,
			SupplierBIN:       row.SupplierBin,
			FaktTradeName:     row.FaktTradeName,
			Status:            common.IndicatorStatus(row.Status),
			Reason:            row.Reason,
			AssignedTo:        row.AssignedTo,
			AssignedToName:    row.AssignedToName,
			LastContractDate:  sqlcutil.AnyStringOrNil(row.LastContractDate),
		})
	}

	return contracts
}

func (s *Service) getTotalProblematicContractsCount(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) (int64, error) {
	const op = "accelerated_payments.Service.getTotalProblematicContractsCount"

	count, err := s.queries.CountProblematicContracts(ctx, db.CountProblematicContractsParams{
		Status:          lo.EmptyableToPtr(filter.Status),
		Year:            lo.EmptyableToPtr(filter.Year),
		RegionIds:       filter.Regions.ToInt32s(),
		TradeMethodName: lo.EmptyableToPtr(filter.FaktTradeMethod),
		CustomerSearch:  lo.EmptyableToPtr(filter.SearchText.Customer),
		SupplierSearch:  lo.EmptyableToPtr(filter.SearchText.Supplier),
		IDSearch:        lo.EmptyableToPtr(filter.SearchText.ID),
	})
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return count, nil
}

func (s *Service) updateProblematicContract(
	ctx context.Context,
	updateRequest common.UpdateRequest,
) error {
	const op = "accelerated_payments.Service.updateProblematicContract"

	err := s.queries.UpdateProblematicContract(ctx, db.UpdateProblematicContractParams{
		Status:           int32(updateRequest.Status),
		IndicatorID:      updateRequest.IndicatorID,
		Indicator:        int32(updateRequest.Indicator),
		Login:            updateRequest.Login,
		CreatedAt:        timestamptz(updateRequest.CreatedAt),
		Reason:           updateRequest.Reason,
		InProgressStatus: int32(common.InProgress),
		AssignedTo:       updateRequest.AssignedTo,
		InReviewStatus:   int32(common.InReview),
		E2eRunID:         context_info.E2ERunIDPtr(ctx),
	})
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (s *Service) getLastUpdatedAt(ctx context.Context) (*time.Time, error) {
	analyticsUpdatedAt, err := s.queries.GetIndicatorAnalyticsLastUpdatedAt(
		ctx,
		"ACCELERATED_PAYMENTS",
	)
	if err != nil {
		return nil, fmt.Errorf("get accelerated payments analytics last updated at: %w", err)
	}
	if value := sqlcutil.TimestamptzPtr(analyticsUpdatedAt); value != nil {
		return value, nil
	}

	updatedAt, err := s.queries.GetAcceleratedPaymentsLastUpdatedAt(ctx)
	if err != nil {
		return nil, fmt.Errorf("get accelerated payments last updated at: %w", err)
	}

	return sqlcutil.TimestamptzPtr(updatedAt), nil
}
