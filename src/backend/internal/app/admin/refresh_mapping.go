package admin

import (
	"time"

	pb "github.com/DACA-Project/daca/src/backend/internal/pb/admin/v1"
	adminsvc "github.com/DACA-Project/daca/src/backend/internal/service/admin"
)

func fromProtoRefreshTarget(target pb.RefreshTarget) adminsvc.RefreshTarget {
	switch target {
	case pb.RefreshTarget_REFRESH_TARGET_UNSPECIFIED:
		return ""
	case pb.RefreshTarget_REFRESH_TARGET_CONTRACT_SUM_INCREASE:
		return adminsvc.RefreshTargetContractSumIncrease
	case pb.RefreshTarget_REFRESH_TARGET_CONTRACT_FRAGMENTATION:
		return adminsvc.RefreshTargetContractFragmentation
	case pb.RefreshTarget_REFRESH_TARGET_PARTNERSHIP_INTENSITY:
		return adminsvc.RefreshTargetPartnershipIntensity
	case pb.RefreshTarget_REFRESH_TARGET_ACCELERATED_PAYMENTS:
		return adminsvc.RefreshTargetAcceleratedPayments
	case pb.RefreshTarget_REFRESH_TARGET_SUPER_DUMPING:
		return adminsvc.RefreshTargetSuperDumping
	case pb.RefreshTarget_REFRESH_TARGET_MINIMAL_DUMPING:
		return adminsvc.RefreshTargetMinimalDumping
	case pb.RefreshTarget_REFRESH_TARGET_JOINT_BIDDERS:
		return adminsvc.RefreshTargetJointBidders
	case pb.RefreshTarget_REFRESH_TARGET_ANOMALOUS_PRICES:
		return adminsvc.RefreshTargetAnomalousPrices
	case pb.RefreshTarget_REFRESH_TARGET_VISUALIZATION:
		return adminsvc.RefreshTargetVisualization
	case pb.RefreshTarget_REFRESH_TARGET_SUSPICIOUS_CONTRACTS:
		return adminsvc.RefreshTargetSuspiciousContracts
	default:
		return ""
	}
}

func toProtoRefreshTarget(target adminsvc.RefreshTarget) pb.RefreshTarget {
	switch target {
	case adminsvc.RefreshTargetContractSumIncrease:
		return pb.RefreshTarget_REFRESH_TARGET_CONTRACT_SUM_INCREASE
	case adminsvc.RefreshTargetContractFragmentation:
		return pb.RefreshTarget_REFRESH_TARGET_CONTRACT_FRAGMENTATION
	case adminsvc.RefreshTargetPartnershipIntensity:
		return pb.RefreshTarget_REFRESH_TARGET_PARTNERSHIP_INTENSITY
	case adminsvc.RefreshTargetAcceleratedPayments:
		return pb.RefreshTarget_REFRESH_TARGET_ACCELERATED_PAYMENTS
	case adminsvc.RefreshTargetSuperDumping:
		return pb.RefreshTarget_REFRESH_TARGET_SUPER_DUMPING
	case adminsvc.RefreshTargetMinimalDumping:
		return pb.RefreshTarget_REFRESH_TARGET_MINIMAL_DUMPING
	case adminsvc.RefreshTargetJointBidders:
		return pb.RefreshTarget_REFRESH_TARGET_JOINT_BIDDERS
	case adminsvc.RefreshTargetAnomalousPrices:
		return pb.RefreshTarget_REFRESH_TARGET_ANOMALOUS_PRICES
	case adminsvc.RefreshTargetVisualization:
		return pb.RefreshTarget_REFRESH_TARGET_VISUALIZATION
	case adminsvc.RefreshTargetSuspiciousContracts:
		return pb.RefreshTarget_REFRESH_TARGET_SUSPICIOUS_CONTRACTS
	default:
		return pb.RefreshTarget_REFRESH_TARGET_UNSPECIFIED
	}
}

func toProtoRefreshState(state adminsvc.RefreshState) pb.RefreshState {
	switch state {
	case adminsvc.RefreshStateRunning:
		return pb.RefreshState_REFRESH_STATE_RUNNING
	case adminsvc.RefreshStateCompleted:
		return pb.RefreshState_REFRESH_STATE_COMPLETED
	case adminsvc.RefreshStateFailed:
		return pb.RefreshState_REFRESH_STATE_FAILED
	case adminsvc.RefreshStateIdle:
		return pb.RefreshState_REFRESH_STATE_IDLE
	default:
		return pb.RefreshState_REFRESH_STATE_UNSPECIFIED
	}
}

func toRFC3339(value *time.Time) string {
	if value == nil || value.IsZero() {
		return ""
	}
	return value.UTC().Format(time.RFC3339)
}
