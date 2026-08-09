package analysis

import (
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/joint_bidders/v1"
)

// FrequentCobidder represents a pair of companies that frequently appear together in tenders.
type FrequentCobidder struct {
	ID                     int64   `json:"id"                         db:"id"`
	ParticipantBIN1        string  `json:"participant_bin_1"          db:"participant_bin_1"`
	ParticipantBIN2        string  `json:"participant_bin_2"          db:"participant_bin_2"`
	JointTenderCount       int     `json:"joint_tender_count"         db:"joint_tender_count"`
	Participant1Total      int     `json:"participant_1_total"        db:"participant_1_total"`
	Participant2Total      int     `json:"participant_2_total"        db:"participant_2_total"`
	Participant1Percentage float64 `json:"participant_1_percentage"   db:"participant_1_percentage"`
	Participant2Percentage float64 `json:"participant_2_percentage"   db:"participant_2_percentage"`
	MaxPercentage          float64 `json:"max_percentage"             db:"max_percentage"`
	RegionID               int32   `json:"region_id"                  db:"region_id"`
	Year                   int32   `json:"year"                       db:"year"`
	// Enriched company data (not stored in DB).
	Participant1 company.Company `json:"participant_1"`
	Participant2 company.Company `json:"participant_2"`

	// Optional participants 3 and 4 (for 3-4 BIN filter, computed dynamically).
	ParticipantBIN3                *string          `json:"participant_bin_3,omitempty"`
	ParticipantBIN4                *string          `json:"participant_bin_4,omitempty"`
	Participant3                   *company.Company `json:"participant_3,omitempty"`
	Participant4                   *company.Company `json:"participant_4,omitempty"`
	Participant3Total              *int             `json:"participant_3_total,omitempty"`
	Participant4Total              *int             `json:"participant_4_total,omitempty"`
	Participant3Percentage         *float64         `json:"participant_3_percentage,omitempty"`
	Participant4Percentage         *float64         `json:"participant_4_percentage,omitempty"`
	CollusionDistinctWinnerCount   *int32           `json:"collusion_distinct_winner_count,omitempty"`
	CollusionWinnerSwitchCount     *int32           `json:"collusion_winner_switch_count,omitempty"`
	CollusionDistinctCustomerCount *int32           `json:"collusion_distinct_customer_count,omitempty"`
	CollusionSingleCustomer        *bool            `json:"collusion_single_customer,omitempty"`
	CollusionMarketENSTRUFamily    *string          `json:"collusion_market_enstru_family,omitempty"`
	CollusionMarketTenderCount     *int32           `json:"collusion_market_tender_count,omitempty"`
	CollusionMarketSupplierCount   *int32           `json:"collusion_market_supplier_count,omitempty"`
}

// FrequentCobidders is a slice of FrequentCobidder.
type FrequentCobidders []FrequentCobidder

// ToProto converts FrequentCobidder to protobuf message.
func (f *FrequentCobidder) ToProto() *pb.JointBidder {
	result := &pb.JointBidder{
		Id:                      f.ID,
		ParticipantBin_1:        f.ParticipantBIN1,
		ParticipantBin_2:        f.ParticipantBIN2,
		JointTenderCount:        int32(f.JointTenderCount),
		Participant_1Total:      int32(f.Participant1Total),
		Participant_2Total:      int32(f.Participant2Total),
		Participant_1Percentage: f.Participant1Percentage,
		Participant_2Percentage: f.Participant2Percentage,
		MaxPercentage:           f.MaxPercentage,
		RegionId:                f.RegionID,
		Year:                    f.Year,
		Participant_1:           f.Participant1.ToProtoSupplier(),
		Participant_2:           f.Participant2.ToProtoSupplier(),
		ParticipantBin_3:        f.ParticipantBIN3,
		ParticipantBin_4:        f.ParticipantBIN4,
	}
	if f.Participant3 != nil {
		result.Participant_3 = f.Participant3.ToProtoSupplier()
	}
	if f.Participant4 != nil {
		result.Participant_4 = f.Participant4.ToProtoSupplier()
	}
	if f.Participant3Total != nil {
		v := int32(*f.Participant3Total)
		result.Participant_3Total = &v
	}
	if f.Participant4Total != nil {
		v := int32(*f.Participant4Total)
		result.Participant_4Total = &v
	}
	if f.Participant3Percentage != nil {
		result.Participant_3Percentage = f.Participant3Percentage
	}
	if f.Participant4Percentage != nil {
		result.Participant_4Percentage = f.Participant4Percentage
	}
	result.CollusionDistinctWinnerCount = f.CollusionDistinctWinnerCount
	result.CollusionWinnerSwitchCount = f.CollusionWinnerSwitchCount
	result.CollusionDistinctCustomerCount = f.CollusionDistinctCustomerCount
	result.CollusionSingleCustomer = f.CollusionSingleCustomer
	result.CollusionMarketEnstruFamily = f.CollusionMarketENSTRUFamily
	result.CollusionMarketTenderCount = f.CollusionMarketTenderCount
	result.CollusionMarketSupplierCount = f.CollusionMarketSupplierCount
	return result
}

// ToProtoSlice converts a slice of FrequentCobidder to protobuf messages.
func (f *FrequentCobidder) ToProtoSlice(cobidders []FrequentCobidder) []*pb.JointBidder {
	if len(cobidders) == 0 {
		return nil
	}

	pbCobidders := make([]*pb.JointBidder, 0, len(cobidders))
	for _, c := range cobidders {
		pbCobidders = append(pbCobidders, c.ToProto())
	}
	return pbCobidders
}
