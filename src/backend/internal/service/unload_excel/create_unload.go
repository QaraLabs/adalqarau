package unloadexcel

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
)

func (s *Service) CanExportIndicator(ctx context.Context, indicator export.Indicator) (bool, error) {
	key := protectedExportIndicatorKey(indicator)
	if key == "" {
		return true, nil
	}
	info, err := context_info.GetContextInfo(ctx)
	if err != nil || !info.Roles.IsAdmin() || s.riskIndicators == nil {
		return false, err
	}
	roleIDs := make([]int32, 0, len(info.Roles))
	for _, role := range info.Roles {
		roleIDs = append(roleIDs, int32(role))
	}
	flags, err := s.riskIndicators.CheckAccessFlags(ctx, roleIDs)
	if err != nil {
		return false, err
	}
	for _, flag := range flags {
		if flag.Indicator == key {
			return flag.Enabled && flag.Accessible, nil
		}
	}
	return false, nil
}

func protectedExportIndicatorKey(indicator export.Indicator) string {
	switch indicator {
	case export.IndicatorSeasonalYearEndSpike:
		return "seasonal_year_end_spike"
	case export.IndicatorDuplicatePlanCosts:
		return "duplicate_plan_costs"
	case export.IndicatorUnitQuantityAnomalies:
		return "unit_quantity_anomalies"
	case export.IndicatorDirectAwardConcentration:
		return "direct_award_concentration"
	case export.IndicatorRepeatedNeed:
		return "repeated_need"
	case export.IndicatorMultiSupplierFragmentation:
		return "multi_supplier_fragmentation"
	case export.IndicatorPaymentWithoutAct:
		return "payment_without_act"
	case export.IndicatorSharedSupplierContacts:
		return "shared_supplier_contacts"
	case export.IndicatorAnomalousPrepayment:
		return "anomalous_prepayment"
	default:
		return ""
	}
}

func (s *Service) CreateUnload(ctx context.Context, unload export.Unload) (int64, error) {
	const op = "unload_excel.Service.CreateUnload"

	unloadID, err := s.repo.CreateUnload(ctx, unload)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return unloadID, nil
}
