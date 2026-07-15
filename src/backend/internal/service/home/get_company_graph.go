package home

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	homerepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/home"
)

// GraphNode represents a company node in the graph.
type GraphNode struct {
	ID                string
	Name              string
	NodeType          string // "customer", "supplier", "both"
	Value             int64  // Total contract count
	RegionID          int32
	CustomerContracts int64
	SupplierContracts int64
	UniquePartners    int64
}

// GraphEdge represents a relationship edge in the graph.
type GraphEdge struct {
	Source             string
	Target             string
	Weight             int64
	Percentage         float64
	IndicatorID        int64
	Status             string
	RiskLevel          string
	CustomerPercentage float64
	SupplierPercentage float64
}

// GraphMetadata contains graph statistics and truncation info.
type GraphMetadata struct {
	TotalEdges    int64
	ReturnedEdges int64
	TotalNodes    int64
	ReturnedNodes int64
	Truncated     bool
	UserRegionIDs []int32
}

// CompanyGraphResult holds the complete graph result.
type CompanyGraphResult struct {
	Nodes    []GraphNode
	Edges    []GraphEdge
	Metadata GraphMetadata
}

// CompanyGraphParams holds validated parameters for graph queries.
type CompanyGraphParams struct {
	GraphType     string // "partnership" or "joint_bidders"
	Year          *int32
	Regions       region.Regions
	MinEdgeWeight int32
	MinPercentage float64
	MaxEdges      int32
	FocusBIN      string
	UserRegionIDs []int32
}

// GetCompanyGraph returns graph data for relationship visualization.
func (s *Service) GetCompanyGraph(
	ctx context.Context,
	params CompanyGraphParams,
) (*CompanyGraphResult, error) {
	const op = "home.Service.GetCompanyGraph"

	filter := homerepo.CompanyGraphFilter{
		Year:          params.Year,
		Regions:       params.Regions,
		MinEdgeWeight: params.MinEdgeWeight,
		MinPercentage: params.MinPercentage,
		MaxEdges:      params.MaxEdges,
		FocusBIN:      params.FocusBIN,
	}

	var edges []homerepo.CompanyGraphEdge
	var err error

	switch params.GraphType {
	case "joint_bidders":
		edges, err = s.repo.GetJointBiddersGraphEdges(ctx, filter)
	default:
		edges, err = s.repo.GetPartnershipGraphEdges(ctx, filter)
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	result := buildGraphResult(edges, params)

	// Enrich nodes with company names
	bins := make([]string, 0, len(result.Nodes))
	for _, node := range result.Nodes {
		bins = append(bins, node.ID)
	}

	names, nameErr := s.repo.GetCompanyNames(ctx, bins)
	if nameErr == nil {
		for i := range result.Nodes {
			if name, ok := names[result.Nodes[i].ID]; ok && name != "" {
				result.Nodes[i].Name = name
			}
		}
	}

	return result, nil
}

type graphNodeAccumulator struct {
	customerContracts int64
	supplierContracts int64
	partners          map[string]struct{}
	regionID          int32
}

func buildGraphResult(
	edges []homerepo.CompanyGraphEdge,
	params CompanyGraphParams,
) *CompanyGraphResult {
	nodeMap, graphEdges := accumulateGraph(edges)
	nodes := projectGraphNodes(nodeMap)
	return &CompanyGraphResult{
		Nodes:    nodes,
		Edges:    graphEdges,
		Metadata: buildGraphMetadata(nodes, graphEdges, params),
	}
}

func accumulateGraph(
	edges []homerepo.CompanyGraphEdge,
) (map[string]*graphNodeAccumulator, []GraphEdge) {
	nodeMap := make(map[string]*graphNodeAccumulator)
	ensureNode := func(bin string, regionID int32) *graphNodeAccumulator {
		if node, ok := nodeMap[bin]; ok {
			return node
		}
		nodeMap[bin] = &graphNodeAccumulator{partners: make(map[string]struct{}), regionID: regionID}
		return nodeMap[bin]
	}

	graphEdges := make([]GraphEdge, 0, len(edges))
	for _, edge := range edges {
		source := ensureNode(edge.SourceBIN, edge.RegionID)
		target := ensureNode(edge.TargetBIN, edge.RegionID)
		source.customerContracts += edge.Count
		source.partners[edge.TargetBIN] = struct{}{}
		target.supplierContracts += edge.Count
		target.partners[edge.SourceBIN] = struct{}{}

		percentage := edge.CustomerPercentage
		if edge.SupplierPercentage > percentage {
			percentage = edge.SupplierPercentage
		}
		graphEdges = append(graphEdges, GraphEdge{
			Source:             edge.SourceBIN,
			Target:             edge.TargetBIN,
			Weight:             edge.Count,
			Percentage:         percentage,
			IndicatorID:        edge.IndicatorID,
			Status:             statusToString(edge.Status),
			RiskLevel:          riskLevelForPercentage(percentage),
			CustomerPercentage: edge.CustomerPercentage,
			SupplierPercentage: edge.SupplierPercentage,
		})
	}
	return nodeMap, graphEdges
}

func projectGraphNodes(nodeMap map[string]*graphNodeAccumulator) []GraphNode {
	nodes := make([]GraphNode, 0, len(nodeMap))
	for bin, info := range nodeMap {
		nodeType := "both"
		if info.customerContracts > 0 && info.supplierContracts == 0 {
			nodeType = "customer"
		} else if info.supplierContracts > 0 && info.customerContracts == 0 {
			nodeType = "supplier"
		}
		nodes = append(nodes, GraphNode{
			ID:                bin,
			Name:              bin,
			NodeType:          nodeType,
			Value:             info.customerContracts + info.supplierContracts,
			RegionID:          info.regionID,
			CustomerContracts: info.customerContracts,
			SupplierContracts: info.supplierContracts,
			UniquePartners:    int64(len(info.partners)),
		})
	}
	return nodes
}

func buildGraphMetadata(
	nodes []GraphNode,
	edges []GraphEdge,
	params CompanyGraphParams,
) GraphMetadata {
	totalEdges := int64(len(edges))
	totalNodes := int64(len(nodes))
	return GraphMetadata{
		TotalEdges:    totalEdges,
		ReturnedEdges: totalEdges,
		TotalNodes:    totalNodes,
		ReturnedNodes: totalNodes,
		Truncated:     params.MaxEdges > 0 && totalEdges >= int64(params.MaxEdges),
		UserRegionIDs: params.UserRegionIDs,
	}
}

func riskLevelForPercentage(percentage float64) string {
	if percentage >= riskThresholdHigh {
		return "high"
	}
	if percentage >= riskThresholdMedium {
		return "medium"
	}
	return "low"
}

// statusToString converts integer status to string.
func statusToString(status int32) string {
	switch status {
	case StatusPending:
		return "pending"
	case StatusInProgress:
		return "in_progress"
	case StatusResolved:
		return "resolved"
	case StatusRejected:
		return "rejected"
	default:
		return ""
	}
}

// Risk level percentage thresholds.
const (
	riskThresholdHigh   = 80.0
	riskThresholdMedium = 50.0
)

// Status constants matching repository.
const (
	StatusPending    = 1
	StatusInProgress = 2
	StatusResolved   = 3
	StatusRejected   = 4
)
