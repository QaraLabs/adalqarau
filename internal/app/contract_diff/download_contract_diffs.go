package contract_diff

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strconv"

	pb "github.com/DACA-Project/daca-api/internal/api/contract_diff"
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

func (s *Implementation) DownloadContractDiffs(req *pb.DownloadContractDiffsRequest, stream pb.ContractDiffService_DownloadContractDiffsServer) error {
	var (
		contractDiffs []models.ContractDiff
		err           error
	)

	ctx := context.Background()

	if req.ContractDiffsRequest == nil {
		filter := models.GetIndicatorFilter{
			IsFetchAll: true,
		}
		contractDiffs, _, err = s.svc.GetContractDiffs(ctx, filter)
		if err != nil {
			return status.Errorf(codes.Internal, "failed to fetch data: %v", err)
		}
	} else {
		sortFieldInt32 := make([]int32, len(req.ContractDiffsRequest.SortField))
		for i, field := range req.ContractDiffsRequest.SortField {
			sortFieldInt32[i] = int32(field)
		}

		filter, err := tools.RepackGetIndicatorFilter(
			req.ContractDiffsRequest.Page,
			req.ContractDiffsRequest.Limit,
			sortFieldInt32,
			req.ContractDiffsRequest.SortOrder,
			pb.SortField_name,
			req.ContractDiffsRequest.SearchText,
		)
		if err != nil {
			log.WithError(err).Error("Failed to parse request into filter")
			return status.Errorf(codes.InvalidArgument, "Invalid request parameters: %v", err)
		}

		contractDiffs, _, err = s.svc.GetContractDiffs(ctx, filter)
		if err != nil {
			return status.Errorf(codes.Internal, "failed to fetch data: %v", err)
		}
	}

	reader, err := generateExcelStream(contractDiffs)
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

		if err := stream.Send(&pb.DownloadContractDiffsResponse{
			Data: buffer[:n],
		}); err != nil {
			return status.Errorf(codes.Internal, "failed to send data: %v", err)
		}
	}

	return nil
}

func generateExcelStream(contractDiffs []models.ContractDiff) (*io.PipeReader, error) {
	f := excelize.NewFile()
	sheet := "Sheet1"
	f.NewSheet(sheet)

	headers := []string{
		"ID", "Первый договор", "Финальный договор", "Начальная сумма", "Финальная сумма",
		"Разница суммы контракта в %", "Фактическая начальная сумма", "Фактическая финальная сумма",
		"Фактическая разница суммы в %", "БИН Заказчика", "БИН Исполнителя", "Количество доп. соглашений",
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

	currencyStyle, err := f.NewStyle(&excelize.Style{
		NumFmt: 511,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create currency style: %w", err)
	}

	floatStyle, err := f.NewStyle(&excelize.Style{
		NumFmt: 2,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create float style: %w", err)
	}

	for i, diff := range contractDiffs {
		rowIndex := i + 2
		row := []interface{}{
			diff.ID,
			diff.FirstID,
			diff.LastID,
			tools.FloatValueOrDash(diff.FirstContractSum),
			tools.FloatValueOrDash(diff.LastContractSum),
			tools.FloatValueOrDash(diff.ContractSumDiffPercent),
			tools.FloatValueOrDash(diff.FirstFaktSum),
			tools.FloatValueOrDash(diff.LastFaktSum),
			tools.FloatValueOrDash(diff.FaktSumDiffPercent),
			diff.CustomerBIN,
			diff.SupplierBIN,
			diff.ContractCount - 1,
		}
		cell, _ := excelize.CoordinatesToCellName(1, rowIndex)
		f.SetSheetRow(sheet, cell, &row)

		f.SetCellStyle(sheet, fmt.Sprintf("A%d", rowIndex), fmt.Sprintf("C%d", rowIndex), textStyle)
		f.SetCellStyle(sheet, fmt.Sprintf("J%d", rowIndex), fmt.Sprintf("K%d", rowIndex), textStyle)
		f.SetCellStyle(sheet, fmt.Sprintf("D%d", rowIndex), fmt.Sprintf("E%d", rowIndex), currencyStyle)
		f.SetCellStyle(sheet, fmt.Sprintf("G%d", rowIndex), fmt.Sprintf("H%d", rowIndex), currencyStyle)
		f.SetCellStyle(sheet, fmt.Sprintf("F%d", rowIndex), fmt.Sprintf("I%d", rowIndex), floatStyle)
		f.SetCellStyle(sheet, fmt.Sprintf("L%d", rowIndex), fmt.Sprintf("L%d", rowIndex), numberStyle)

		f.SetCellHyperLink(sheet, fmt.Sprintf("B%d", rowIndex),
			fmt.Sprintf("https://goszakup.gov.kz/ru/egzcontract/cpublic/show/%d", diff.FirstID), "External")
		f.SetCellHyperLink(sheet, fmt.Sprintf("C%d", rowIndex),
			fmt.Sprintf("https://goszakup.gov.kz/ru/egzcontract/cpublic/show/%d", diff.LastID), "External")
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

func HandleDownloadContractDiffs(w http.ResponseWriter, r *http.Request, grpcPort int) {
	ctx := context.Background()

	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", "attachment; filename=\"Индикатор №1: Разница основного и доп соглашения.xlsx\"")

	conn, err := grpc.Dial(fmt.Sprintf(":%d", grpcPort), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		http.Error(w, "Failed to connect to gRPC server", http.StatusInternalServerError)
		return
	}
	defer conn.Close()

	client := pb.NewContractDiffServiceClient(conn)
	req := &pb.DownloadContractDiffsRequest{
		ContractDiffsRequest: buildContractDiffsRequest(r),
	}

	stream, err := client.DownloadContractDiffs(ctx, req)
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

func buildContractDiffsRequest(r *http.Request) *pb.GetContractDiffsRequest {
	var contractDiffsRequest pb.GetContractDiffsRequest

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
