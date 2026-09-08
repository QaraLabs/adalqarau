package jointbidders

import (
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFrequentCobidderMappings(t *testing.T) {
	t.Parallel()

	participant3 := company.Company{BIN: "P3"}
	participant3Total := 7
	participant3Percentage := 33.3
	winnerCount := int32(2)
	cobidder := analysis.FrequentCobidder{
		ID: 1, ParticipantBIN1: "P1", ParticipantBIN2: "P2", JointTenderCount: 5,
		Participant1Total: 10, Participant2Total: 11,
		Participant1Percentage: 50, Participant2Percentage: 55, MaxPercentage: 55,
		RegionID: 2, Year: 2026, Month: 6,
		Participant1: company.Company{BIN: "P1"}, Participant2: company.Company{BIN: "P2"},
		Participant3: &participant3, Participant3Total: &participant3Total,
		Participant3Percentage:       &participant3Percentage,
		CollusionDistinctWinnerCount: &winnerCount,
	}

	got := toProtoFrequentCobidder(cobidder)
	assert.Equal(t, cobidder.ID, got.GetId())
	require.NotNil(t, got.Month)
	assert.Equal(t, int32(6), got.GetMonth())
	assert.Equal(t, cobidder.ParticipantBIN1, got.GetParticipantBin_1())
	assert.Equal(t, cobidder.Participant1.BIN, got.GetParticipant_1().GetBin())
	assert.Equal(t, participant3.BIN, got.GetParticipant_3().GetBin())
	assert.Equal(t, int32(participant3Total), got.GetParticipant_3Total())
	assert.InDelta(t, participant3Percentage, got.GetParticipant_3Percentage(), 0.001)
	assert.Equal(t, winnerCount, got.GetCollusionDistinctWinnerCount())
	assert.Nil(t, got.Participant_4)

	require.Len(t, toProtoFrequentCobidders([]analysis.FrequentCobidder{cobidder}), 1)
	assert.Nil(t, toProtoFrequentCobidders(nil))
}

func TestUnknownJointBidderMonthRetainsPresence(t *testing.T) {
	got := toProtoFrequentCobidder(analysis.FrequentCobidder{})
	require.NotNil(t, got.Month)
	require.Zero(t, got.GetMonth())
}
