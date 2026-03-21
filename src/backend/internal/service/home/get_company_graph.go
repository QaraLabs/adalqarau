package home

import (
	"context"

	"github.com/DACA-Project/daca/src/backend/internal/model/region"
	homerepo "github.com/DACA-Project/daca/src/backend/internal/repository/home"
	"github.com/DACA-Project/daca/src/backend/internal/service/cache"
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
	GraphType      string // "partnership" or "joint_bidders"
	Year           *int32
	Regions        region.Regions
	MinEdgeWeight  int32
	MinPercentage  float64
	MaxEdges       int32
	FocusBINs      []string
	ParticipantCnt int32
	UserRegionIDs  []int32
}

// GetCompanyGraph returns graph data for relationship visualization.
func (s *Service) GetCompanyGraph(
	ctx context.Context,
	params CompanyGraphParams,
) (*CompanyGraphResult, error) {
	cacheKey := cache.GenerateKey("visualization:company_graph", params)
	var cached CompanyGraphResult
	if found, _ := s.cache.Get(ctx, cacheKey, &cached); found {
		return &cached, nil
	}

	filter := homerepo.CompanyGraphFilter{
		Year:           params.Year,
		Regions:        params.Regions,
		MinEdgeWeight:  params.MinEdgeWeight,
		MinPercentage:  params.MinPercentage,
		MaxEdges:       params.MaxEdges,
		FocusBINs:      params.FocusBINs,
		ParticipantCnt: params.ParticipantCnt,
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
		return nil, err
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

	_ = s.cache.Set(ctx, cacheKey, result)
	return result, nil
}

// buildGraphResult constructs nodes from edges and computes metadata.
func buildGraphResult(
	edges []homerepo.CompanyGraphEdge,
	params CompanyGraphParams,
) *CompanyGraphResult {
	type nodeInfo struct {
		customerContracts int64
		supplierContracts int64
		partners          map[string]struct{}
		regionID          int32
	}

	nodeMap := make(map[string]*nodeInfo)

	ensureNode := func(bin string, regionID int32) *nodeInfo {
		if n, ok := nodeMap[bin]; ok {
			return n
		}
		nodeMap[bin] = &nodeInfo{
			partners: make(map[string]struct{}),
			regionID: regionID,
		}
		return nodeMap[bin]
	}

	graphEdges := make([]GraphEdge, 0, len(edges))

	for _, e := range edges {
		source := ensureNode(e.SourceBIN, e.RegionID)
		target := ensureNode(e.TargetBIN, e.RegionID)

		source.customerContracts += e.Count
		source.partners[e.TargetBIN] = struct{}{}

		target.supplierContracts += e.Count
		target.partners[e.SourceBIN] = struct{}{}

		riskLevel := "low"
		pct := e.CustomerPercentage
		if e.SupplierPercentage > pct {
			pct = e.SupplierPercentage
		}
		if pct >= riskThresholdHigh {
			riskLevel = "high"
		} else if pct >= riskThresholdMedium {
			riskLevel = "medium"
		}

		status := statusToString(e.Status)

		graphEdges = append(graphEdges, GraphEdge{
			Source:             e.SourceBIN,
			Target:             e.TargetBIN,
			Weight:             e.Count,
			Percentage:         pct,
			IndicatorID:        e.IndicatorID,
			Status:             status,
			RiskLevel:          riskLevel,
			CustomerPercentage: e.CustomerPercentage,
			SupplierPercentage: e.SupplierPercentage,
		})
	}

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
			Name:              bin, // Will be enriched with company name
			NodeType:          nodeType,
			Value:             info.customerContracts + info.supplierContracts,
			RegionID:          info.regionID,
			CustomerContracts: info.customerContracts,
			SupplierContracts: info.supplierContracts,
			UniquePartners:    int64(len(info.partners)),
		})
	}

	totalEdges := int64(len(graphEdges))
	totalNodes := int64(len(nodes))
	truncated := false
	if params.MaxEdges > 0 && totalEdges >= int64(params.MaxEdges) {
		truncated = true
	}

	return &CompanyGraphResult{
		Nodes: nodes,
		Edges: graphEdges,
		Metadata: GraphMetadata{
			TotalEdges:    totalEdges,
			ReturnedEdges: totalEdges,
			TotalNodes:    totalNodes,
			ReturnedNodes: totalNodes,
			Truncated:     truncated,
			UserRegionIDs: params.UserRegionIDs,
		},
	}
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
