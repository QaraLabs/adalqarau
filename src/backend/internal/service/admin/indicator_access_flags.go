package admin

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/admin/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

func (s *Service) ListIndicatorAccessFlags(ctx context.Context) ([]*pb.IndicatorAccessFlag, error) {
	const op = "admin.Service.ListIndicatorAccessFlags"

	if err := ensureAdmin(ctx); err != nil {
		return nil, err
	}

	rows, err := s.queries.ListIndicatorAccessFlags(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	flags := make([]*pb.IndicatorAccessFlag, 0, len(rows))
	for _, row := range rows {
		flags = append(flags, adminAccessFlagToProto(row))
	}

	return flags, nil
}

func (s *Service) UpdateIndicatorAccessFlag(
	ctx context.Context,
	indicator pbshared.SortIndicator,
	enabled bool,
	allowedRoles []pbshared.UserRole,
) (*pb.IndicatorAccessFlag, error) {
	const op = "admin.Service.UpdateIndicatorAccessFlag"

	if err := ensureAdmin(ctx); err != nil {
		return nil, err
	}

	indicatorKey := indicatorKey(indicator)
	if indicatorKey == "" {
		return nil, human_error.BadRequest(
			fmt.Errorf("%s: unsupported indicator %v", op, indicator),
			"Неизвестный индикатор",
		)
	}

	row, err := s.queries.UpdateIndicatorAccessFlag(ctx, db.UpdateIndicatorAccessFlagParams{
		Enabled:        enabled,
		AllowedRoleIds: adminRoleIDs(allowedRoles),
		Description:    indicatorDescription(indicator),
		Indicator:      indicatorKey,
	})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	flag := adminAccessFlagToProto(row)
	return flag, nil
}

func ensureAdmin(ctx context.Context) error {
	ctxInfo, err := context_info.GetContextInfo(ctx)
	if err != nil {
		return human_error.AccessDenied(err, human_error.MsgAccessDeniedAuthenticationRequired)
	}
	if !ctxInfo.Roles.IsAdmin() {
		return human_error.AccessDenied(nil, human_error.MsgAccessDeniedAdminRequired)
	}
	return nil
}

func adminAccessFlagToProto(row db.IndicatorAccessFlag) *pb.IndicatorAccessFlag {
	updatedAt := ""
	if row.UpdatedAt.Valid {
		updatedAt = row.UpdatedAt.Time.Format("2006-01-02 15:04:05")
	}
	return &pb.IndicatorAccessFlag{
		Indicator:    protoIndicator(row.Indicator),
		Enabled:      row.Enabled,
		AllowedRoles: adminRoleIDsToProto(row.AllowedRoleIds),
		UpdatedAt:    updatedAt,
	}
}

func adminRoleIDs(roles []pbshared.UserRole) []int32 {
	ids := make([]int32, 0, len(roles))
	for _, role := range roles {
		ids = append(ids, int32(auth.UserRoleFromProto(role)))
	}
	return ids
}

func adminRoleIDsToProto(roleIDs []int32) []pbshared.UserRole {
	roles := make([]pbshared.UserRole, 0, len(roleIDs))
	for _, roleID := range roleIDs {
		roles = append(roles, auth.UserRole(roleID).ToProto())
	}
	return roles
}

func protoIndicator(indicator string) pbshared.SortIndicator {
	switch indicator {
	case "seasonal_year_end_spike":
		return pbshared.SortIndicator_SORT_INDICATOR_SEASONAL_YEAR_END_SPIKE
	case "duplicate_plan_costs":
		return pbshared.SortIndicator_SORT_INDICATOR_DUPLICATE_PLAN_COSTS
	case "unit_quantity_anomalies":
		return pbshared.SortIndicator_SORT_INDICATOR_UNIT_QUANTITY_ANOMALIES
	case "pre_payment_sum_multiplier":
		return pbshared.SortIndicator_SORT_INDICATOR_PRE_PAYMENT_SUM_MULTIPLIER
	case "contract_sum_increase":
		return pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE
	case "partnership_intensity":
		return pbshared.SortIndicator_SORT_INDICATOR_PARTNERSHIP_INTENSITY
	case "accelerated_payments":
		return pbshared.SortIndicator_SORT_INDICATOR_ACCELERATED_PAYMENTS
	case "super_dumping":
		return pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING
	case "minimal_dumping":
		return pbshared.SortIndicator_SORT_INDICATOR_MINIMAL_DUMPING
	case "joint_bidders":
		return pbshared.SortIndicator_SORT_INDICATOR_JOINT_BIDDERS
	case "anomalous_prices":
		return pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PRICES
	case "contract_fragmentation":
		return pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_FRAGMENTATION
	default:
		return pbshared.SortIndicator_SORT_INDICATOR_UNSPECIFIED
	}
}

func indicatorKey(indicator pbshared.SortIndicator) string {
	switch indicator {
	case pbshared.SortIndicator_SORT_INDICATOR_SEASONAL_YEAR_END_SPIKE:
		return "seasonal_year_end_spike"
	case pbshared.SortIndicator_SORT_INDICATOR_DUPLICATE_PLAN_COSTS:
		return "duplicate_plan_costs"
	case pbshared.SortIndicator_SORT_INDICATOR_UNIT_QUANTITY_ANOMALIES:
		return "unit_quantity_anomalies"
	case pbshared.SortIndicator_SORT_INDICATOR_PRE_PAYMENT_SUM_MULTIPLIER:
		return "pre_payment_sum_multiplier"
	case pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE:
		return "contract_sum_increase"
	case pbshared.SortIndicator_SORT_INDICATOR_PARTNERSHIP_INTENSITY:
		return "partnership_intensity"
	case pbshared.SortIndicator_SORT_INDICATOR_ACCELERATED_PAYMENTS:
		return "accelerated_payments"
	case pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING:
		return "super_dumping"
	case pbshared.SortIndicator_SORT_INDICATOR_MINIMAL_DUMPING:
		return "minimal_dumping"
	case pbshared.SortIndicator_SORT_INDICATOR_JOINT_BIDDERS:
		return "joint_bidders"
	case pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PRICES:
		return "anomalous_prices"
	case pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_FRAGMENTATION:
		return "contract_fragmentation"
	default:
		return ""
	}
}

func indicatorDescription(indicator pbshared.SortIndicator) string {
	switch indicator {
	case pbshared.SortIndicator_SORT_INDICATOR_SEASONAL_YEAR_END_SPIKE:
		return "Seasonal year-end payment spike"
	case pbshared.SortIndicator_SORT_INDICATOR_DUPLICATE_PLAN_COSTS:
		return "Duplicate plan costs"
	case pbshared.SortIndicator_SORT_INDICATOR_UNIT_QUANTITY_ANOMALIES:
		return "Unit quantity anomalies"
	case pbshared.SortIndicator_SORT_INDICATOR_PRE_PAYMENT_SUM_MULTIPLIER:
		return "Pre-payment sum multiplier"
	case pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE:
		return "Contract sum increase"
	case pbshared.SortIndicator_SORT_INDICATOR_PARTNERSHIP_INTENSITY:
		return "Partnership intensity"
	case pbshared.SortIndicator_SORT_INDICATOR_ACCELERATED_PAYMENTS:
		return "Accelerated payments"
	case pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING:
		return "Super dumping"
	case pbshared.SortIndicator_SORT_INDICATOR_MINIMAL_DUMPING:
		return "Minimal dumping"
	case pbshared.SortIndicator_SORT_INDICATOR_JOINT_BIDDERS:
		return "Joint bidders"
	case pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PRICES:
		return "Anomalous prices"
	case pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_FRAGMENTATION:
		return "Contract fragmentation"
	default:
		return ""
	}
}
