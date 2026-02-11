package visualization

import (
	"context"

	"connectrpc.com/connect"

	homerepo "github.com/DACA-Project/daca/src/backend/internal/repository/home"
	homesvc "github.com/DACA-Project/daca/src/backend/internal/service/home"

	pb "github.com/DACA-Project/daca/src/backend/internal/pb/visualization/v1"
	"github.com/DACA-Project/daca/src/backend/internal/tools/context_info"
	"github.com/DACA-Project/daca/src/backend/internal/tools/handlers"
	"github.com/DACA-Project/daca/src/backend/internal/tools/human_error"
)

const (
	defaultMinEdgeWeightYear     int32 = 5
	defaultMinEdgeWeightAllYears int32 = 20
	defaultMinPercentage               = 50.0
	defaultMaxEdgesYear          int32 = 3000
	defaultMaxEdgesAllYears      int32 = 15000
)

func (i *Implementation) GetCompanyGraph(
	ctx context.Context,
	req *connect.Request[pb.GetCompanyGraphRequest],
) (*connect.Response[pb.GetCompanyGraphResponse], error) {
	const op = "GetCompanyGraph"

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

	// Build filter with adaptive defaults
	var year *int32
	if req.Msg.Year != nil {
		y := req.Msg.GetYear()
		year = &y
	}

	minEdgeWeight := req.Msg.GetMinEdgeWeight()
	if minEdgeWeight == 0 {
		if year != nil {
			minEdgeWeight = defaultMinEdgeWeightYear
		} else {
			minEdgeWeight = defaultMinEdgeWeightAllYears
		}
	}
	// Enforce minimum for all-years mode
	if year == nil && minEdgeWeight < defaultMinEdgeWeightAllYears {
		minEdgeWeight = defaultMinEdgeWeightAllYears
	}

	minPercentage := req.Msg.GetMinPercentage()
	if minPercentage == 0 && graphType == "joint_bidders" {
		minPercentage = defaultMinPercentage
	}

	maxEdges := req.Msg.GetMaxEdges()
	if maxEdges == 0 {
		if year != nil {
			maxEdges = defaultMaxEdgesYear
		} else {
			maxEdges = defaultMaxEdgesAllYears
		}
	}

	participantCount := req.Msg.GetParticipantCount()
	if participantCount == 0 {
		participantCount = 2
	}

	params := homesvc.CompanyGraphParams{
		GraphType: graphType,
		Filter: homerepo.CompanyGraphFilter{
			Year:           year,
			Regions:        ctxInfo.Regions,
			MinEdgeWeight:  minEdgeWeight,
			MinPercentage:  minPercentage,
			MaxEdges:       maxEdges,
			FocusBINs:      req.Msg.GetFocusBins(),
			ParticipantCnt: participantCount,
		},
		UserRegionIDs: ctxInfo.Regions.ToInt32s(),
	}

	result, err := i.svc.GetCompanyGraph(ctx, params)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op, err,
			"Не удалось получить данные графа компаний",
			human_error.Internal,
		)
	}

	resp := companyGraphResultToProto(result)
	resp.LastUpdated = handlers.ResolveLastUpdated(ctx, i.svc.GetAnalyticsLastUpdatedAt, op)

	return connect.NewResponse(resp), nil
}

func companyGraphResultToProto(result *homesvc.CompanyGraphResult) *pb.GetCompanyGraphResponse {
	nodes := make([]*pb.GraphNode, 0, len(result.Nodes))
	for _, n := range result.Nodes {
		nodes = append(nodes, &pb.GraphNode{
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
		})
	}

	edges := make([]*pb.GraphEdge, 0, len(result.Edges))
	for _, e := range result.Edges {
		edges = append(edges, &pb.GraphEdge{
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
		})
	}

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
