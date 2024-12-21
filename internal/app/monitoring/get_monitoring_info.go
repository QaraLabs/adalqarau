package monitoring

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/api/monitoring"
	"github.com/prometheus/client_golang/prometheus"
	log "github.com/sirupsen/logrus"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var (
	contractsGauge             = prometheus.NewGauge(prometheus.GaugeOpts{Name: "contracts_total", Help: "Total number of contracts"})
	contractDiffsGauge         = prometheus.NewGauge(prometheus.GaugeOpts{Name: "contract_diffs_total", Help: "Total number of contract diffs"})
	customerSupplierPairsGauge = prometheus.NewGauge(prometheus.GaugeOpts{Name: "customer_supplier_pairs_total", Help: "Total number of customer-supplier pairs"})
	problematicContractsGauge  = prometheus.NewGauge(prometheus.GaugeOpts{Name: "problematic_contracts_total", Help: "Total number of problematic contracts"})
)

func init() {
	prometheus.MustRegister(contractsGauge, contractDiffsGauge, customerSupplierPairsGauge, problematicContractsGauge)
}

func (s *Implementation) GetMonitoringInfo(ctx context.Context, req *pb.GetMonitoringInfoRequest) (*pb.GetMonitoringInfoResponse, error) {
	info, err := s.svc.GetMonitoringInfo(ctx)
	if err != nil {
		log.WithError(err).Error("Failed to fetch monitoring info")
		return nil, status.Errorf(codes.Internal, "Failed to fetch monitoring info")
	}

	contractsGauge.Set(float64(info.ContractsCount))
	contractDiffsGauge.Set(float64(info.ContractDiffCount))
	customerSupplierPairsGauge.Set(float64(info.CustomerSupplierPairsCount))
	problematicContractsGauge.Set(float64(info.ProblematicContractsCount))

	return &pb.GetMonitoringInfoResponse{
		Contracts:             int32(info.ContractsCount),
		ContractDiffs:         int32(info.ContractDiffCount),
		CustomerSupplierPairs: int32(info.CustomerSupplierPairsCount),
		ProblematicContracts:  int32(info.ProblematicContractsCount),
	}, nil
}
