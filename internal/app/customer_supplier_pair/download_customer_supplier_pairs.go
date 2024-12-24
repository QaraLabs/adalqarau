package customer_supplier_pair

import (
	"context"
	"fmt"
	"net/http"
	"strconv"

	"io"

	pb "github.com/DACA-Project/daca-api/internal/api/customer_supplier_pair"
	pb_shared "github.com/DACA-Project/daca-api/internal/api/shared"
	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/DACA-Project/daca-api/internal/tools"
	log "github.com/sirupsen/logrus"
	"github.com/xuri/excelize/v2"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

func (s *Implementation) DownloadCustomerSupplierPairs(req *pb.DownloadCustomerSupplierPairsRequest, stream pb.CustomerSupplierPairService_DownloadCustomerSupplierPairsServer) error {
	var (
		pairs []models.CustomerSupplierPair
		err   error
	)

	ctx := context.Background()

	if req.CustomerSupplierPairsRequest == nil {
		filter := models.GetIndicatorFilter{
			IsFetchAll: true,
		}
		pairs, _, err = s.svc.GetCustomerSupplierPairs(ctx, filter)
		if err != nil {
			return status.Errorf(codes.Internal, "failed to fetch data: %v", err)
		}
	}

	if req.CustomerSupplierPairsRequest != nil {

		sortFieldInt32 := make([]int32, len(req.CustomerSupplierPairsRequest.SortField))
		for i, field := range req.CustomerSupplierPairsRequest.SortField {
			sortFieldInt32[i] = int32(field)
		}

		filter, err := tools.RepackGetIndicatorFilter(
			req.CustomerSupplierPairsRequest.Page,
			req.CustomerSupplierPairsRequest.Limit,
			sortFieldInt32,
			req.CustomerSupplierPairsRequest.SortOrder,
			pb.SortField_name,
			req.CustomerSupplierPairsRequest.SearchText,
		)
		if err != nil {
			log.WithError(err).Error("Failed to parse request into filter")
			return status.Errorf(codes.InvalidArgument, "Invalid request parameters: %v", err)
		}

		pairs, _, err = s.svc.GetCustomerSupplierPairs(ctx, filter)
		if err != nil {
			return status.Errorf(codes.Internal, "failed to fetch data: %v", err)
		}
	}

	reader, err := generateExcelStream(pairs)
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

		if err := stream.Send(&pb.DownloadCustomerSupplierPairsResponse{
			Data: buffer[:n],
		}); err != nil {
			return status.Errorf(codes.Internal, "failed to send data: %v", err)
		}
	}

	return nil
}

func generateExcelStream(pairs []models.CustomerSupplierPair) (*io.PipeReader, error) {
	f := excelize.NewFile()
	sheet := "Sheet1"
	f.NewSheet(sheet)

	headers := []string{
		"ID", "БИН Заказчика", "БИН Исполнителя", "Количество общих сделок",
		"Процент общих сделок у заказчика %", "Процент общих сделок у поставщика %",
	}
	f.SetSheetRow(sheet, "A1", &headers)

	textStyle, err := f.NewStyle(&excelize.Style{
		NumFmt: 49,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create text style: %w", err)
	}

	numberStyle, err := f.NewStyle(&excelize.Style{
		NumFmt: 1,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create number style: %w", err)
	}

	floatStyle, err := f.NewStyle(&excelize.Style{
		NumFmt: 2,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create float style: %w", err)
	}

	for i, pair := range pairs {
		rowIndex := i + 2
		row := []interface{}{
			pair.ID,
			pair.CustomerBIN,
			pair.SupplierBIN,
			pair.Count,
			fmt.Sprintf("%.2f", pair.CustomerPercentage),
			fmt.Sprintf("%.2f", pair.SupplierPercentage),
		}
		cell, _ := excelize.CoordinatesToCellName(1, rowIndex)
		f.SetSheetRow(sheet, cell, &row)

		f.SetCellStyle(sheet, fmt.Sprintf("A%d", rowIndex), fmt.Sprintf("A%d", rowIndex), textStyle)
		f.SetCellStyle(sheet, fmt.Sprintf("B%d", rowIndex), fmt.Sprintf("B%d", rowIndex), textStyle)
		f.SetCellStyle(sheet, fmt.Sprintf("C%d", rowIndex), fmt.Sprintf("C%d", rowIndex), textStyle)
		f.SetCellStyle(sheet, fmt.Sprintf("D%d", rowIndex), fmt.Sprintf("D%d", rowIndex), numberStyle)
		f.SetCellStyle(sheet, fmt.Sprintf("E%d", rowIndex), fmt.Sprintf("E%d", rowIndex), floatStyle)
		f.SetCellStyle(sheet, fmt.Sprintf("F%d", rowIndex), fmt.Sprintf("F%d", rowIndex), floatStyle)
	}

	for colIndex, header := range headers {
		column, _ := excelize.ColumnNumberToName(colIndex + 1)
		width := float64(len(header) + 2)
		if width < 9 {
			width = 9
		}
		f.SetColWidth(sheet, column, column, width)
	}

	reader, writer := io.Pipe()
	go func() {
		defer writer.Close()
		if err := f.Write(writer); err != nil {
			writer.CloseWithError(fmt.Errorf("failed to write excel data: %w", err))
		}
	}()
	return reader, nil
}

func HandleDownloadCustomerSupplierPairs(w http.ResponseWriter, r *http.Request, grpcPort int) {
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", "attachment; filename=\"Индикатор №2: Общие договоры заказчика и исполнителя.xlsx\"")

	ctx := context.Background()

	conn, err := grpc.Dial(fmt.Sprintf(":%d", grpcPort), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		http.Error(w, "Failed to connect to gRPC server", http.StatusInternalServerError)
		return
	}
	defer conn.Close()

	client := pb.NewCustomerSupplierPairServiceClient(conn)
	req := &pb.DownloadCustomerSupplierPairsRequest{
		CustomerSupplierPairsRequest: buildCustomerSupplierPairsRequest(r),
	}
	stream, err := client.DownloadCustomerSupplierPairs(ctx, req)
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

func buildCustomerSupplierPairsRequest(r *http.Request) *pb.GetCustomerSupplierPairsRequest {
	var contractDiffsRequest pb.GetCustomerSupplierPairsRequest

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
