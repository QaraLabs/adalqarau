package problematic_contracts

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strconv"

	pb "github.com/DACA-Project/daca-api/internal/api/problematic_contract"
	pb_shared "github.com/DACA-Project/daca-api/internal/api/shared"
	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/DACA-Project/daca-api/internal/tools"
	"github.com/DACA-Project/daca-api/internal/tools/excel"
	log "github.com/sirupsen/logrus"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

func (s *Implementation) DownloadProblematicContract(req *pb.DownloadProblematicContractRequest, stream pb.ProblematicContractService_DownloadProblematicContractServer) error {
	var (
		contracts []models.ProblematicContract
		err       error
	)

	ctx := context.Background()

	if req.ProblematicContractsRequest == nil {
		filter := models.GetIndicatorFilter{
			IsFetchAll: true,
		}
		contracts, _, err = s.svc.GetProblematicContracts(ctx, filter)
		if err != nil {
			return status.Errorf(codes.Internal, "failed to fetch data: %v", err)
		}
	} else {
		sortFieldInt32 := make([]int32, len(req.ProblematicContractsRequest.SortField))
		for i, field := range req.ProblematicContractsRequest.SortField {
			sortFieldInt32[i] = int32(field)
		}

		filter, err := tools.RepackGetIndicatorFilter(
			req.ProblematicContractsRequest.Page,
			req.ProblematicContractsRequest.Limit,
			sortFieldInt32,
			req.ProblematicContractsRequest.SortOrder,
			pb.SortField_name,
			req.ProblematicContractsRequest.SearchText,
			models.AllRegions,
			0,
		)
		if err != nil {
			log.WithError(err).Error("Failed to parse request into filter")
			return status.Errorf(codes.InvalidArgument, "Invalid request parameters: %v", err)
		}

		contracts, _, err = s.svc.GetProblematicContracts(ctx, filter)
		if err != nil {
			return status.Errorf(codes.Internal, "failed to fetch data: %v", err)
		}
	}

	reader, err := excel.GenerateProblematicContractsExcelStream(contracts)
	if err != nil {
		return status.Errorf(codes.Internal, "failed to generate excel file: %v", err)
	}
	defer reader.Close()

	buffer := make([]byte, 1024)
	for {
		n, err := reader.Read(buffer)
		if err != nil && err != io.EOF {
			return status.Errorf(codes.Internal, "failed to read excel data: %v", err)
		}
		if n == 0 {
			break
		}

		if err := stream.Send(&pb.DownloadProblematicContractResponse{
			Data: buffer[:n],
		}); err != nil {
			return status.Errorf(codes.Internal, "failed to send data: %v", err)
		}
	}

	return nil
}

func HandleDownloadProblematicContract(w http.ResponseWriter, r *http.Request, grpcPort int) {
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", "attachment; filename=\"Индикатор №3: Быстрооплаченные контракты.xlsx\"")

	ctx := context.Background()

	conn, err := grpc.Dial(fmt.Sprintf(":%d", grpcPort), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		http.Error(w, "Failed to connect to gRPC server", http.StatusInternalServerError)
		return
	}
	defer conn.Close()

	client := pb.NewProblematicContractServiceClient(conn)
	req := &pb.DownloadProblematicContractRequest{
		ProblematicContractsRequest: buildProblematicContractsRequest(r),
	}
	stream, err := client.DownloadProblematicContract(ctx, req)
	if err != nil {
		http.Error(w, "Failed to start download stream", http.StatusInternalServerError)
		return
	}

	for {
		resp, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			http.Error(w, "Error during streaming", http.StatusInternalServerError)
			return
		}
		_, err = w.Write(resp.Data)
		if err != nil {
			http.Error(w, "Error writing response", http.StatusInternalServerError)
			return
		}
	}
}

func buildProblematicContractsRequest(r *http.Request) *pb.GetProblematicContractsRequest {
	var contractDiffsRequest pb.GetProblematicContractsRequest

	if pageStr := r.URL.Query().Get("page"); pageStr != "" {
		page, err := strconv.Atoi(pageStr)
		if err == nil && page > 0 {
			contractDiffsRequest.Page = int32(page)
		}
	}

	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		limit, err := strconv.Atoi(limitStr)
		if err == nil && limit > 0 {
			contractDiffsRequest.Limit = int32(limit)
		}
	}

	if sortFields := r.URL.Query()["sort_field"]; len(sortFields) > 0 {
		for _, field := range sortFields {
			if sortField, ok := pb.SortField_value[field]; ok {
				contractDiffsRequest.SortField = append(contractDiffsRequest.SortField, pb.SortField(sortField))
			}
		}
	}

	if sortOrders := r.URL.Query()["sort_order"]; len(sortOrders) > 0 {
		for _, order := range sortOrders {
			if sortOrder, ok := pb_shared.SortOrder_value[order]; ok {
				contractDiffsRequest.SortOrder = append(contractDiffsRequest.SortOrder, pb_shared.SortOrder(sortOrder))
			}
		}
	}

	if contractDiffsRequest.Page == 0 && contractDiffsRequest.Limit == 0 &&
		len(contractDiffsRequest.SortField) == 0 && len(contractDiffsRequest.SortOrder) == 0 {
		return nil
	}

	return &contractDiffsRequest
}
