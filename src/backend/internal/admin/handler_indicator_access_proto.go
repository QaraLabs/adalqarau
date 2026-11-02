package admin

import (
	adminmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/admin"
	authmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/admin/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
)

func indicatorAccessFlagToProto(flag adminmodel.IndicatorAccessFlag) *pb.IndicatorAccessFlag {
	updatedAt := ""
	if flag.UpdatedAt != nil {
		updatedAt = flag.UpdatedAt.Format("2006-01-02 15:04:05")
	}
	return &pb.IndicatorAccessFlag{
		Indicator:    indicatorToProto(flag.Indicator),
		Enabled:      flag.Enabled,
		AllowedRoles: userRolesToProto(flag.AllowedRoleIDs),
		UpdatedAt:    updatedAt,
	}
}

func indicatorFromProto(indicator pbshared.SortIndicator) adminmodel.Indicator {
	switch indicator {
	case pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE:
		return adminmodel.IndicatorContractSumIncrease
	case pbshared.SortIndicator_SORT_INDICATOR_PARTNERSHIP_INTENSITY:
		return adminmodel.IndicatorPartnershipIntensity
	case pbshared.SortIndicator_SORT_INDICATOR_ACCELERATED_PAYMENTS:
		return adminmodel.IndicatorAcceleratedPayments
	case pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING:
		return adminmodel.IndicatorSuperDumping
	case pbshared.SortIndicator_SORT_INDICATOR_MINIMAL_DUMPING:
		return adminmodel.IndicatorMinimalDumping
	case pbshared.SortIndicator_SORT_INDICATOR_JOINT_BIDDERS:
		return adminmodel.IndicatorJointBidders
	case pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PRICES:
		return adminmodel.IndicatorAnomalousPrices
	case pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_FRAGMENTATION:
		return adminmodel.IndicatorContractFragmentation
	default:
		return ""
	}
}

func indicatorToProto(indicator adminmodel.Indicator) pbshared.SortIndicator {
	return map[adminmodel.Indicator]pbshared.SortIndicator{
		adminmodel.IndicatorContractSumIncrease:   pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE,
		adminmodel.IndicatorPartnershipIntensity:  pbshared.SortIndicator_SORT_INDICATOR_PARTNERSHIP_INTENSITY,
		adminmodel.IndicatorAcceleratedPayments:   pbshared.SortIndicator_SORT_INDICATOR_ACCELERATED_PAYMENTS,
		adminmodel.IndicatorSuperDumping:          pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING,
		adminmodel.IndicatorMinimalDumping:        pbshared.SortIndicator_SORT_INDICATOR_MINIMAL_DUMPING,
		adminmodel.IndicatorJointBidders:          pbshared.SortIndicator_SORT_INDICATOR_JOINT_BIDDERS,
		adminmodel.IndicatorAnomalousPrices:       pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PRICES,
		adminmodel.IndicatorContractFragmentation: pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_FRAGMENTATION,
	}[indicator]
}

func userRolesFromProto(roles []pbshared.UserRole) authmodel.UserRoles {
	result := make(authmodel.UserRoles, 0, len(roles))
	for _, role := range roles {
		switch role {
		case pbshared.UserRole_USER_ROLE_ADMIN:
			result = append(result, authmodel.UserRoleAdmin)
		case pbshared.UserRole_USER_ROLE_VIEWER:
			result = append(result, authmodel.UserRoleViewer)
		case pbshared.UserRole_USER_ROLE_PARTICIPANT:
			result = append(result, authmodel.UserRoleParticipant)
		default:
			result = append(result, authmodel.UserRoleUser)
		}
	}
	return result
}

func userRolesToProto(roleIDs []int32) []pbshared.UserRole {
	roles := make([]pbshared.UserRole, 0, len(roleIDs))
	for _, roleID := range roleIDs {
		switch authmodel.UserRole(roleID) {
		case authmodel.UserRoleUser:
			roles = append(roles, pbshared.UserRole_USER_ROLE_USER)
		case authmodel.UserRoleAdmin:
			roles = append(roles, pbshared.UserRole_USER_ROLE_ADMIN)
		case authmodel.UserRoleViewer:
			roles = append(roles, pbshared.UserRole_USER_ROLE_VIEWER)
		case authmodel.UserRoleParticipant:
			roles = append(roles, pbshared.UserRole_USER_ROLE_PARTICIPANT)
		default:
			roles = append(roles, pbshared.UserRole_USER_ROLE_UNSPECIFIED)
		}
	}
	return roles
}
