package visualization

import (
	"context"

	"connectrpc.com/connect"

	homesvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/home"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/visualization/v1"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
	"github.com/samber/lo"
)

const (
	defaultCompanyGraphMinEdgeWeightYear     int32   = 15
	defaultCompanyGraphMinEdgeWeightAllYears int32   = 20
	defaultCompanyGraphMinPercentage         float64 = 70
	defaultCompanyGraphMaxEdgesYear          int32   = 1000
	defaultCompanyGraphMaxEdgesAllYears      int32   = 5000
)

func (impl *Implementation) GetCompanyGraph(
	ctx context.Context,
	req *connect.Request[pb.GetCompanyGraphRequest],
) (*connect.Response[pb.GetCompanyGraphResponse], error) {
	const op = "visualization.Implementation.GetCompanyGraph"

	// Extract user context for region filtering
	ctxInfo, err := context_info.GetContextInfo(ctx)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op, err,
			"Не удалось получить информацию о пользователе",
			human_error.Internal,
		)
	}

	// Determine graph type
	graphType := "partnership"
	if req.Msg.GetGraphType() == pb.GraphType_GRAPH_TYPE_JOINT_BIDDERS {
		graphType = "joint_bidders"
	}

	var year *int32
	if req.Msg.Year != nil {
		y := req.Msg.GetYear()
		year = &y
	}

	minEdgeWeight := defaultCompanyGraphMinEdgeWeightAllYears
	maxEdges := defaultCompanyGraphMaxEdgesAllYears
	if year != nil {
		minEdgeWeight = defaultCompanyGraphMinEdgeWeightYear
		maxEdges = defaultCompanyGraphMaxEdgesYear
	}

	params := homesvc.CompanyGraphParams{
		GraphType:     graphType,
		Year:          year,
		Regions:       ctxInfo.Regions,
		MinEdgeWeight: minEdgeWeight,
		MinPercentage: defaultCompanyGraphMinPercentage,
		MaxEdges:      maxEdges,
		FocusBIN:      req.Msg.GetFocusBin(),
		UserRegionIDs: ctxInfo.Regions.ToInt32s(),
	}

	result, err := impl.svc.GetCompanyGraph(ctx, params)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op, err,
			"Не удалось получить данные графа компаний",
			human_error.Internal,
		)
	}

	resp := companyGraphResultToProto(result)
	resp.LastUpdated = handlers.ResolveLastUpdated(ctx, impl.svc.GetAnalyticsLastUpdatedAt, op)

	return connect.NewResponse(resp), nil
}

func companyGraphResultToProto(result *homesvc.CompanyGraphResult) *pb.GetCompanyGraphResponse {
	nodes := lo.Map(result.Nodes, func(n homesvc.GraphNode, _ int) *pb.GraphNode {
		return &pb.GraphNode{
			Id:       n.ID,
			Name:     n.Name,
			NodeType: n.NodeType,
			Value:    n.Value,
			RegionId: n.RegionID,
			Metadata: &pb.NodeMetadata{
				CustomerContracts: n.CustomerContracts,
				SupplierContracts: n.SupplierContracts,
				UniquePartners:    n.UniquePartners,
			},
		}
	})

	edges := lo.Map(result.Edges, func(e homesvc.GraphEdge, _ int) *pb.GraphEdge {
		return &pb.GraphEdge{
			Source:     e.Source,
			Target:     e.Target,
			Weight:     e.Weight,
			Percentage: e.Percentage,
			Metadata: &pb.EdgeMetadata{
				IndicatorId:        e.IndicatorID,
				Status:             e.Status,
				RiskLevel:          e.RiskLevel,
				CustomerPercentage: e.CustomerPercentage,
				SupplierPercentage: e.SupplierPercentage,
			},
		}
	})

	return &pb.GetCompanyGraphResponse{
		Nodes: nodes,
		Edges: edges,
		Metadata: &pb.GraphMetadata{
			TotalEdges:    result.Metadata.TotalEdges,
			ReturnedEdges: result.Metadata.ReturnedEdges,
			TotalNodes:    result.Metadata.TotalNodes,
			ReturnedNodes: result.Metadata.ReturnedNodes,
			Truncated:     result.Metadata.Truncated,
			UserRegionIds: result.Metadata.UserRegionIDs,
		},
	}
}
