package visualization

import (
	"context"
	"log/slog"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/logging"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/visualization/v1/visualizationv1connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/home"
)

type riskIndicatorAccessService interface {
	AccessibleIndicators(ctx context.Context) (map[string]bool, error)
}

type visualizationService interface {
	GetAnalyticsLastUpdatedAt(context.Context) (*time.Time, error)
	GetCompanyGraph(context.Context, home.CompanyGraphParams) (*home.CompanyGraphResult, error)
	GetHighRiskCobiddersByYear(context.Context, int32, int32, float64, int32) (*home.HighRiskCobiddersResult, error)
	GetIndicatorsByRegion(context.Context, *int32) ([]home.RegionIndicatorData, error)
	GetIndicatorsByYear(context.Context, int32, int32, bool) ([]home.IndicatorYearData, error)
	GetProtectedIndicatorsByYear(context.Context, int32, int32, []string) ([]home.IndicatorYearData, error)
	GetMarketStatsByYear(context.Context, int32, int32) (*home.MarketStatsResult, error)
	GetPartnershipByTradeMethod(context.Context, int32, int32) (*home.PartnershipByTradeMethodResult, error)
	GetIndicatorsByYearAndRegion(context.Context, int32, int32, int32) (*home.RegionalTrendsResult, error)
	GetTenderCompetitionByYear(context.Context, int32, int32, bool) ([]home.TenderCompetitionYearStats, error)
	GetTenderParticipantDistribution(context.Context, *int32, int32, bool) (*home.TenderParticipantDistributionResult, error)
}

// Implementation provides the VisualizationService gRPC handlers.
// It reuses the home service which already has all visualization-related methods.
type Implementation struct {
	logger         *slog.Logger
	svc            visualizationService
	riskIndicators riskIndicatorAccessService
}

// Ensure Implementation implements the Connect handler interface.
var _ visualizationv1connect.VisualizationServiceHandler = (*Implementation)(nil)

// NewVisualizationServiceServer creates a new visualization service implementation.
func NewVisualizationServiceServer(
	logger *slog.Logger,
	svc visualizationService,
	riskIndicators riskIndicatorAccessService,
) *Implementation {
	return &Implementation{logger: logging.Required(logger), svc: svc, riskIndicators: riskIndicators}
}
