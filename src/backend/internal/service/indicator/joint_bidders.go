package indicator

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/cache"
)

// JointBiddersKeys are the cache keys of joint bidders. Its filter values are
// not cached.
var JointBiddersKeys = Keys{List: "joint_bidders:get:v3"}

// JointBidderContractRepository reads the contracts of the tenders a group
// shared. The indicator records which tenders those were, not their contracts.
type JointBidderContractRepository interface {
	GetJointBidderContracts(context.Context, []string, int32, *int32, []int32, int32, int32) ([]contract.Contract, int64, error)
}

// JointBidders is the indicator with the contracts of a group.
type JointBidders struct {
	*Service[analysis.FrequentCobidder]
	contracts JointBidderContractRepository
}

// NewJointBidders returns the joint-bidders indicator.
func NewJointBidders(
	repository Repository[analysis.FrequentCobidder],
	contracts JointBidderContractRepository,
	companies CompanyRepository,
	cache *cache.Cache,
) *JointBidders {
	return &JointBidders{
		Service: New(repository, cache, Spec[analysis.FrequentCobidder]{
			Name:   "joint_bidders",
			Keys:   JointBiddersKeys,
			Enrich: attachCompanies(companies, binOnly, jointBidderParties),
		}),
		contracts: contracts,
	}
}

// jointBidderParties names the participants of a group. The third and fourth
// are present only in groups of that size.
func jointBidderParties(row *analysis.FrequentCobidder) []party {
	parties := []party{{row.ParticipantBIN1, &row.Participant1}, {row.ParticipantBIN2, &row.Participant2}}
	if row.ParticipantBIN3 != nil && *row.ParticipantBIN3 != "" {
		row.Participant3 = &company.Company{}
		parties = append(parties, party{*row.ParticipantBIN3, row.Participant3})
	}
	if row.ParticipantBIN4 != nil && *row.ParticipantBIN4 != "" {
		row.Participant4 = &company.Company{}
		parties = append(parties, party{*row.ParticipantBIN4, row.Participant4})
	}
	return parties
}

// GetJointBidderContracts returns one page of the contracts of a group's
// joint tenders, with their number.
func (s *JointBidders) GetJointBidderContracts(
	ctx context.Context,
	bins []string,
	year int32,
	month *int32,
	regions []int32,
	limit, offset int32,
) ([]contract.Contract, int64, error) {
	return s.contracts.GetJointBidderContracts(ctx, bins, year, month, regions, limit, offset)
}
