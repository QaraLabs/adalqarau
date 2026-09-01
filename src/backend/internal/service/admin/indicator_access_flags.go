package admin

import (
	"context"
	"fmt"

	adminmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/admin"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
)

func (s *Service) ListIndicatorAccessFlags(ctx context.Context) ([]adminmodel.IndicatorAccessFlag, error) {
	const op = "admin.Service.ListIndicatorAccessFlags"

	if err := ensureAdmin(ctx); err != nil {
		return nil, err
	}

	rows, err := s.repository.ListIndicatorAccessFlags(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return rows, nil
}

func (s *Service) UpdateIndicatorAccessFlag(
	ctx context.Context,
	indicator adminmodel.Indicator,
	enabled bool,
	allowedRoles auth.UserRoles,
) (adminmodel.IndicatorAccessFlag, error) {
	const op = "admin.Service.UpdateIndicatorAccessFlag"

	if err := ensureAdmin(ctx); err != nil {
		return adminmodel.IndicatorAccessFlag{}, err
	}

	description := indicatorDescription(indicator)
	if description == "" {
		return adminmodel.IndicatorAccessFlag{}, apperror.BadRequest(
			fmt.Errorf("%s: unsupported indicator %v", op, indicator),
			apperror.ReasonUnknownIndicator,
		)
	}

	row, err := s.repository.UpdateIndicatorAccessFlag(ctx, adminmodel.IndicatorAccessFlag{
		Enabled: enabled, AllowedRoleIDs: roleIDs(allowedRoles), Indicator: indicator,
	}, description)
	if err != nil {
		return adminmodel.IndicatorAccessFlag{}, fmt.Errorf("%s: %w", op, err)
	}

	return row, nil
}

func ensureAdmin(ctx context.Context) error {
	ctxInfo, err := context_info.GetContextInfo(ctx)
	if err != nil {
		return apperror.AccessDenied(err, apperror.ReasonAuthenticationRequired)
	}
	if !ctxInfo.Roles.IsAdmin() {
		return apperror.AccessDenied(nil, apperror.ReasonAdminRequired)
	}
	return nil
}

func roleIDs(roles auth.UserRoles) []int32 {
	ids := make([]int32, 0, len(roles))
	for _, role := range roles {
		ids = append(ids, int32(role))
	}
	return ids
}

func indicatorDescription(indicator adminmodel.Indicator) string {
	switch indicator {
	case adminmodel.IndicatorContractSumIncrease:
		return "Contract sum increase"
	case adminmodel.IndicatorPartnershipIntensity:
		return "Partnership intensity"
	case adminmodel.IndicatorAcceleratedPayments:
		return "Accelerated payments"
	case adminmodel.IndicatorSuperDumping:
		return "Super dumping"
	case adminmodel.IndicatorMinimalDumping:
		return "Minimal dumping"
	case adminmodel.IndicatorJointBidders:
		return "Joint bidders"
	case adminmodel.IndicatorAnomalousPrices:
		return "Anomalous prices"
	case adminmodel.IndicatorContractFragmentation:
		return "Contract fragmentation"
	default:
		return ""
	}
}
