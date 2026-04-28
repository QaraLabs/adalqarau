package suspicious_contracts

import (
	"strings"

	"google.golang.org/protobuf/types/known/timestamppb"

	model "github.com/QaraLabs/adalqarau/src/backend/internal/model/suspicious_contracts"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/suspicious_contracts/v1"
)

func toProtoContract(item model.Contract) *pb.SuspiciousContract {
	factors := make([]*pb.FactorBreakdown, 0, len(item.FactorBreakdown))
	for _, factor := range item.FactorBreakdown {
		factors = append(factors, &pb.FactorBreakdown{
			Factor:       factor.Factor,
			Weight:       factor.Weight,
			Value:        int32(factor.Value),
			Contribution: factor.Contribution,
			Precision:    factor.Precision,
		})
	}

	indicatorFeedback := make([]*pb.ContractIndicatorFeedback, 0, len(item.IndicatorFeedback))
	for _, feedback := range item.IndicatorFeedback {
		indicatorFeedback = append(indicatorFeedback, &pb.ContractIndicatorFeedback{
			IndicatorId: feedback.IndicatorID,
			Verdict:     toProtoIndicatorVerdict(feedback.Verdict),
			Precision:   feedback.Precision,
		})
	}

	verdictHistory := make([]*pb.ContractVerdictHistoryItem, 0, len(item.VerdictHistory))
	for _, entry := range item.VerdictHistory {
		verdictHistory = append(verdictHistory, &pb.ContractVerdictHistoryItem{
			Verdict:       toProtoContractVerdict(entry.Verdict),
			Comment:       entry.Comment,
			CreatedAt:     timestamppb.New(entry.CreatedAt),
			CreatedBy:     entry.CreatedBy,
			CreatedByName: entry.CreatedByName,
		})
	}

	contract := &pb.SuspiciousContract{
		ContractId:           item.ContractID,
		ContractNumber:       item.ContractNumber,
		TrdBuyId:             item.TrdBuyID,
		CustomerBin:          item.CustomerBIN,
		CustomerName:         item.CustomerName,
		CustomerPid:          item.CustomerPID,
		SupplierBin:          item.SupplierBIN,
		SupplierName:         item.SupplierName,
		SupplierPid:          item.SupplierPID,
		ContractSum:          item.ContractSum,
		StatusId:             item.StatusID,
		LastUpdateDate:       timestamppb.New(item.LastUpdateDate),
		Score:                int32(item.Score),
		RiskLevel:            item.RiskLevel,
		TopReasons:           item.TopReasons,
		FactorBreakdowns:     factors,
		Participants:         toProtoParticipants(item.Participants),
		ContractVerdict:      toProtoContractVerdict(item.ContractVerdict),
		VerdictComment:       item.VerdictComment,
		VerdictUpdatedBy:     item.VerdictUpdatedBy,
		VerdictUpdatedByName: item.VerdictUpdatedByName,
		IndicatorFeedback:    indicatorFeedback,
		VerdictHistory:       verdictHistory,
	}
	if item.VerdictUpdatedAt != nil {
		contract.VerdictUpdatedAt = timestamppb.New(*item.VerdictUpdatedAt)
	}
	return contract
}

func toProtoContractVerdict(verdict model.ContractVerdict) pb.ContractVerdict {
	switch verdict {
	case "PENDING", model.ContractVerdictInReview:
		return pb.ContractVerdict_CONTRACT_VERDICT_IN_REVIEW
	case model.ContractVerdictInProgress:
		return pb.ContractVerdict_CONTRACT_VERDICT_IN_PROGRESS
	case "RESOLVED", model.ContractVerdictDone:
		return pb.ContractVerdict_CONTRACT_VERDICT_DONE
	case "DISMISSED", model.ContractVerdictCancelled:
		return pb.ContractVerdict_CONTRACT_VERDICT_CANCELLED
	default:
		return pb.ContractVerdict_CONTRACT_VERDICT_IN_REVIEW
	}
}

func toProtoIndicatorVerdict(verdict model.IndicatorVerdict) pb.IndicatorVerdict {
	switch verdict {
	case model.IndicatorVerdictConfirmed:
		return pb.IndicatorVerdict_INDICATOR_VERDICT_CONFIRMED
	case model.IndicatorVerdictIrrelevant:
		return pb.IndicatorVerdict_INDICATOR_VERDICT_IRRELEVANT
	default:
		return pb.IndicatorVerdict_INDICATOR_VERDICT_UNSPECIFIED
	}
}

func toProtoLearningPhase(phase model.IndicatorLearningPhase) pb.IndicatorLearningPhase {
	switch phase {
	case model.IndicatorLearningPhaseLogistic:
		return pb.IndicatorLearningPhase_INDICATOR_LEARNING_PHASE_LOGISTIC
	default:
		return pb.IndicatorLearningPhase_INDICATOR_LEARNING_PHASE_PRECISION
	}
}

func toProtoWeightTrend(trend model.IndicatorWeightTrend) pb.IndicatorWeightTrend {
	switch trend {
	case model.IndicatorWeightTrendUp:
		return pb.IndicatorWeightTrend_INDICATOR_WEIGHT_TREND_UP
	case model.IndicatorWeightTrendDown:
		return pb.IndicatorWeightTrend_INDICATOR_WEIGHT_TREND_DOWN
	default:
		return pb.IndicatorWeightTrend_INDICATOR_WEIGHT_TREND_STABLE
	}
}

func fromProtoContractVerdict(verdict pb.ContractVerdict) model.ContractVerdict {
	switch verdict {
	case pb.ContractVerdict_CONTRACT_VERDICT_IN_PROGRESS:
		return model.ContractVerdictInProgress
	case pb.ContractVerdict_CONTRACT_VERDICT_DONE:
		return model.ContractVerdictDone
	case pb.ContractVerdict_CONTRACT_VERDICT_CANCELLED:
		return model.ContractVerdictCancelled
	default:
		return model.ContractVerdictInReview
	}
}

func fromProtoIndicatorVerdict(verdict pb.IndicatorVerdict) model.IndicatorVerdict {
	switch verdict {
	case pb.IndicatorVerdict_INDICATOR_VERDICT_CONFIRMED:
		return model.IndicatorVerdictConfirmed
	case pb.IndicatorVerdict_INDICATOR_VERDICT_IRRELEVANT:
		return model.IndicatorVerdictIrrelevant
	default:
		return ""
	}
}

func normalizeIndicatorID(raw string) string {
	return strings.TrimSpace(raw)
}
