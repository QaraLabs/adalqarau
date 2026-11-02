package visualization

import (
	"context"
	"log/slog"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/logging"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/visualization/v1/visualizationv1connect"
	homesvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/home"
)

type riskIndicatorAccessService interface {
	AccessibleIndicators(ctx context.Context) (map[string]bool, error)
}

type visualizationService interface {
	GetAnalyticsLastUpdatedAt(context.Context) (*time.Time, error)
	GetCompanyGraph(context.Context, homesvc.CompanyGraphParams) (*homesvc.CompanyGraphResult, error)
	GetHighRiskCobiddersByYear(context.Context, int32, int32, float64, int32) (*homesvc.HighRiskCobiddersResult, error)
	GetIndicatorsByRegion(context.Context, *int32) ([]homesvc.RegionIndicatorData, error)
	GetIndicatorsByYear(context.Context, int32, int32, bool) ([]homesvc.IndicatorYearData, error)
	GetProtectedIndicatorsByYear(context.Context, int32, int32, []string) ([]homesvc.IndicatorYearData, error)
	GetMarketStatsByYear(context.Context, int32, int32) (*homesvc.MarketStatsResult, error)
	GetPartnershipByTradeMethod(context.Context, int32, int32) (*homesvc.PartnershipByTradeMethodResult, error)
	GetIndicatorsByYearAndRegion(context.Context, int32, int32, int32) (*homesvc.RegionalTrendsResult, error)
	GetTenderCompetitionByYear(context.Context, int32, int32, bool) ([]homesvc.TenderCompetitionYearStats, error)
	GetTenderParticipantDistribution(context.Context, *int32, int32, bool) (*homesvc.TenderParticipantDistributionResult, error)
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
