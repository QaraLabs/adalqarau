package middleware

import "testing"

func TestParticipantAuthorizationBlocksRiskProcedures(t *testing.T) {
	for _, test := range []struct {
		path string
		want bool
	}{
		{"/active_tenders.v1.ActiveTendersService/ListActiveTenders", true},
		{"/auth.v1.AuthService/GetCurrentUser", true},
		{"/visualization.v1.VisualizationService/GetIndicatorsByYear", false},
	} {
		if got := participantProcedureAllowed(test.path); got != test.want {
			t.Fatalf("participantProcedureAllowed(%q) = %t, want %t", test.path, got, test.want)
		}
	}
}
