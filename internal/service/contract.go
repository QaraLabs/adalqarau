package service

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"strconv"

	pb "github.com/RomanVassilchenko/DACA/internal/api/contract"
	pb_shared "github.com/RomanVassilchenko/DACA/internal/api/shared"
	log "github.com/sirupsen/logrus"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/RomanVassilchenko/DACA/config"
	"github.com/RomanVassilchenko/DACA/internal/models"
	"github.com/gorilla/mux"
	"github.com/machinebox/graphql"
)

type ContractRepository interface {
	InsertContracts(ctx context.Context, contracts []models.Contract) error
	FetchStoredContractDiffs(ctx context.Context, limit, offset int, sortCriteria []string) ([]models.ContractDiff, error)
	GetTotalContractDiffsCount(ctx context.Context) (int64, error)
	CalculateAndStoreContractDiffs(ctx context.Context, threshold float64) error
	DeleteContractDiff(ctx context.Context, id int64) error
	GetLastProcessedID(ctx context.Context, entityType string) (int64, error)
	UpdateLastProcessedID(ctx context.Context, entityType string, lastID int64) error
	InsertAct(ctx context.Context, contractID int64, act models.Act) error
	InsertContractPayment(ctx context.Context, contractID int64, payment models.ContractPayment) error
	FetchContractDiffsBySupplier(ctx context.Context, supplierBIN string) ([]models.ContractDiff, error)
	FetchContractDiffsByCustomer(ctx context.Context, customerBIN string) ([]models.ContractDiff, error)
	ListSuppliersWithSummary(ctx context.Context, limit, offset int, sortCriteria []string) ([]models.SupplierSummary, int64, error)
	ListCustomersWithSummary(ctx context.Context, limit, offset int, sortCriteria []string) ([]models.CustomerSummary, int64, error)
	GetContractDiffByID(ctx context.Context, id int64) (models.ContractDiff, error)
	GetContractDiffsBySupplier(ctx context.Context, supplierBIN string) ([]models.ContractDiff, error)
	GetContractDiffsByCustomer(ctx context.Context, customerBIN string) ([]models.ContractDiff, error)
}

type ContractServiceServer struct {
	pb.UnimplementedContractServiceServer
	repo ContractRepository
}

func NewContractServiceServer(repo ContractRepository) *ContractServiceServer {
	return &ContractServiceServer{repo: repo}
}

func (s *ContractServiceServer) GetContractDiffs(ctx context.Context, req *pb.GetContractDiffsRequest) (*pb.GetContractDiffsResponse, error) {
	page := int(req.Page)
	if page < 1 {
		page = 1
	}

	limit := int(req.Limit)
	if limit < 1 {
		limit = 20
	}
	offset := (page - 1) * limit

	sortFields := req.SortField
	sortOrders := req.SortOrder
	if len(sortFields) != len(sortOrders) {
		log.Error("Mismatch between sort fields and sort orders count")
		return nil, status.Errorf(codes.InvalidArgument, "Sort fields and orders must have the same length")
	}

	var sortCriteria []string
	for i, field := range sortFields {
		order := "ASC"
		if sortOrders[i] == pb_shared.SortOrder_DESCENDING {
			order = "DESC"
		}
		sortCriteria = append(sortCriteria, fmt.Sprintf("%s %s", field.String(), order))
	}

	contractDiffs, err := s.repo.FetchStoredContractDiffs(ctx, limit, offset, sortCriteria)
	if err != nil {
		log.WithError(err).Error("Failed to fetch contract diffs")
		return nil, status.Errorf(codes.Internal, "Failed to fetch contract diffs")
	}

	if len(contractDiffs) == 0 {
		return nil, status.Errorf(codes.NotFound, "No contracts found")
	}

	totalCount, err := s.repo.GetTotalContractDiffsCount(ctx)
	if err != nil {
		log.WithError(err).Error("Failed to get total contract diffs count")
		return nil, status.Errorf(codes.Internal, "Failed to get total contract diffs count")
	}

	totalPages := int(math.Ceil(float64(totalCount) / float64(limit)))

	var pbContractDiffs []*pb.ContractDiff
	for _, diff := range contractDiffs {
		pbDiff := &pb.ContractDiff{
			Id:                         diff.ID,
			LastId:                     diff.LastID,
			FirstId:                    diff.FirstID,
			ContractSumDiffPercent:     float64Value(diff.ContractSumDiffPercent),
			ContractSumWndsDiffPercent: float64Value(diff.ContractSumWndsDiffPercent),
			FaktSumDiffPercent:         float64Value(diff.FaktSumDiffPercent),
			FaktSumWndsDiffPercent:     float64Value(diff.FaktSumWndsDiffPercent),
			CalculatedAt:               diff.CalculatedAt,
			LastContractUrl:            "https://goszakup.gov.kz/ru/egzcontract/cpublic/show/" + strconv.FormatInt(diff.LastID, 10),
			FirstContractUrl:           "https://goszakup.gov.kz/ru/egzcontract/cpublic/show/" + strconv.FormatInt(diff.FirstID, 10),
			CustomerBin:                diff.CustomerBIN,
			SupplierBin:                diff.SupplierBIN,
		}
		pbContractDiffs = append(pbContractDiffs, pbDiff)
	}

	return &pb.GetContractDiffsResponse{
		ContractDiffs: pbContractDiffs,
		Page: &pb_shared.PageDescriptor{
			CurrentPage:  int32(page),
			TotalPages:   int32(totalPages),
			TotalCount:   int32(totalCount),
			CurrentLimit: int32(limit),
		},
	}, nil
}

func (s *ContractServiceServer) GetContractDiffByID(ctx context.Context, req *pb.GetContractDiffByIDRequest) (*pb.GetContractDiffResponse, error) {
	diff, err := s.repo.GetContractDiffByID(ctx, req.Id)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to get contract diff")
	}

	return &pb.GetContractDiffResponse{
		ContractDiff: &pb.ContractDiff{
			Id:                         diff.ID,
			LastId:                     diff.LastID,
			FirstId:                    diff.FirstID,
			ContractSumDiffPercent:     float64Value(diff.ContractSumDiffPercent),
			ContractSumWndsDiffPercent: float64Value(diff.ContractSumWndsDiffPercent),
			FaktSumDiffPercent:         float64Value(diff.FaktSumDiffPercent),
			FaktSumWndsDiffPercent:     float64Value(diff.FaktSumWndsDiffPercent),
			CalculatedAt:               diff.CalculatedAt,
			LastContractUrl:            "https://goszakup.gov.kz/ru/egzcontract/cpublic/show/" + strconv.FormatInt(diff.LastID, 10),
			FirstContractUrl:           "https://goszakup.gov.kz/ru/egzcontract/cpublic/show/" + strconv.FormatInt(diff.FirstID, 10),
			CustomerBin:                diff.CustomerBIN,
			SupplierBin:                diff.SupplierBIN,
		},
	}, nil
}

func (s *ContractServiceServer) GetContractDiffsBySupplier(ctx context.Context, req *pb.GetContractDiffsBySupplierRequest) (*pb.GetContractDiffsResponse, error) {
	diffs, err := s.repo.GetContractDiffsBySupplier(ctx, req.SupplierBin)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to get contract diffs")
	}

	var pbContractDiffs []*pb.ContractDiff
	for _, diff := range diffs {
		pbDiff := &pb.ContractDiff{
			Id:                         diff.ID,
			LastId:                     diff.LastID,
			FirstId:                    diff.FirstID,
			ContractSumDiffPercent:     float64Value(diff.ContractSumDiffPercent),
			ContractSumWndsDiffPercent: float64Value(diff.ContractSumWndsDiffPercent),
			FaktSumDiffPercent:         float64Value(diff.FaktSumDiffPercent),
			FaktSumWndsDiffPercent:     float64Value(diff.FaktSumWndsDiffPercent),
			CalculatedAt:               diff.CalculatedAt,
			LastContractUrl:            "https://goszakup.gov.kz/ru/egzcontract/cpublic/show/" + strconv.FormatInt(diff.LastID, 10),
			FirstContractUrl:           "https://goszakup.gov.kz/ru/egzcontract/cpublic/show/" + strconv.FormatInt(diff.FirstID, 10),
			CustomerBin:                diff.CustomerBIN,
			SupplierBin:                diff.SupplierBIN,
		}
		pbContractDiffs = append(pbContractDiffs, pbDiff)
	}

	return &pb.GetContractDiffsResponse{
		ContractDiffs: pbContractDiffs,
	}, nil
}

func (s *ContractServiceServer) GetContractDiffsByCustomer(ctx context.Context, req *pb.GetContractDiffsByCustomerRequest) (*pb.GetContractDiffsResponse, error) {
	diffs, err := s.repo.GetContractDiffsByCustomer(ctx, req.CustomerBin)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to get contract diffs")
	}

	var pbContractDiffs []*pb.ContractDiff
	for _, diff := range diffs {
		pbDiff := &pb.ContractDiff{
			Id:                         diff.ID,
			LastId:                     diff.LastID,
			FirstId:                    diff.FirstID,
			ContractSumDiffPercent:     float64Value(diff.ContractSumDiffPercent),
			ContractSumWndsDiffPercent: float64Value(diff.ContractSumWndsDiffPercent),
			FaktSumDiffPercent:         float64Value(diff.FaktSumDiffPercent),
			FaktSumWndsDiffPercent:     float64Value(diff.FaktSumWndsDiffPercent),
			CalculatedAt:               diff.CalculatedAt,
			LastContractUrl:            "https://goszakup.gov.kz/ru/egzcontract/cpublic/show/" + strconv.FormatInt(diff.LastID, 10),
			FirstContractUrl:           "https://goszakup.gov.kz/ru/egzcontract/cpublic/show/" + strconv.FormatInt(diff.FirstID, 10),
			CustomerBin:                diff.CustomerBIN,
			SupplierBin:                diff.SupplierBIN,
		}
		pbContractDiffs = append(pbContractDiffs, pbDiff)
	}

	return &pb.GetContractDiffsResponse{
		ContractDiffs: pbContractDiffs,
	}, nil
}

func (s *ContractServiceServer) DeleteContractDiff(ctx context.Context, req *pb.DeleteContractDiffRequest) (*pb.DeleteContractDiffResponse, error) {
	if err := s.repo.DeleteContractDiff(ctx, req.Id); err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to delete contract diff")
	}

	return &pb.DeleteContractDiffResponse{
		Message: "Contract diff deleted successfully",
	}, nil
}

type ContractService struct {
	repo ContractRepository
}

func NewContractService(repo ContractRepository) *ContractService {
	return &ContractService{repo: repo}
}

func (s *ContractService) SaveContracts(ctx context.Context, cfg config.Config, contracts []models.Contract) error {
	batchSize := cfg.Cron.SaveContractsBatchSize
	totalContracts := len(contracts)

	for start := 0; start < totalContracts; start += batchSize {
		end := start + batchSize
		if end > totalContracts {
			end = totalContracts
		}
		contractBatch := contracts[start:end]

		if err := s.repo.InsertContracts(ctx, contractBatch); err != nil {
			return fmt.Errorf("failed to insert contracts batch: %w", err)
		}

		for _, contract := range contractBatch {
			for _, act := range contract.Acts {
				if err := s.repo.InsertAct(ctx, contract.ID, act); err != nil {
					return fmt.Errorf("failed to insert act for contract %d: %w", contract.ID, err)
				}
			}

			for _, payment := range contract.ContractPayments {
				if err := s.repo.InsertContractPayment(ctx, contract.ID, payment); err != nil {
					return fmt.Errorf("failed to insert payment for contract %d: %w", contract.ID, err)
				}
			}
		}
	}

	return nil
}

func (s *ContractService) CalculateAndStoreContractDiffs(ctx context.Context, cfg config.Config) error {
	threshold := cfg.Cron.ContractDiffPercentageThreshold
	return s.repo.CalculateAndStoreContractDiffs(ctx, threshold)
}

func (s *ContractService) HandleDeleteContract(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	if err := s.repo.DeleteContractDiff(r.Context(), id); err != nil {
		http.Error(w, "Failed to delete contract diff", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (s *ContractService) FetchContracts(ctx context.Context, cfg config.Config) error {
	log.Println("Fetching contracts data...")

	after, err := s.repo.GetLastProcessedID(ctx, "contract")
	if err != nil {
		return err
	}

	client := graphql.NewClient(cfg.API.BaseURL + "/v3/graphql")

	for {
		select {
		case <-ctx.Done():
			log.Println("Cron job canceled")
			return nil
		default:
		}

		query := `
    query Contract($limit: Int!, $after: Int!) {
        Contract(
            limit: $limit
            after: $after
        ) {
            id
            contractSum
            contractSumWnds
            faktSum
            faktSumWnds
            rootId
            parentId
            refContractYearTypeId
            customerBin
            supplierBiin
            crdate
            lastUpdateDate
            finYear
            refContractStatusId
            refSubjectTypeId
						refContractTypeId
            Supplier {
                organizer
                markNationalCompany
            }
            Acts {
                typeAct
            }
            contractNumberSys
            ContractPayment {
                payDate
            }
        }
    }`

		batchSize := cfg.Cron.FetchContractsBatchSize
		variables := map[string]interface{}{
			"limit": batchSize,
			"after": after,
		}

		req := graphql.NewRequest(query)
		for key, value := range variables {
			req.Var(key, value)
		}

		req.Header.Set("Authorization", "Bearer "+cfg.API.Token)
		req.Header.Set("Content-Type", "application/json")

		var respData struct {
			Contract []models.Contract `json:"Contract"`
		}

		if err := client.Run(ctx, req, &respData); err != nil {
			return fmt.Errorf("failed to fetch data: %v", err)
		}

		if len(respData.Contract) == 0 {
			log.Println("No more contracts to fetch.")
			break
		}

		if err := s.SaveContracts(ctx, cfg, respData.Contract); err != nil {
			return fmt.Errorf("error saving contracts: %v", err)
		}

		log.Printf("Successfully saved %d contracts", len(respData.Contract))

		after = respData.Contract[len(respData.Contract)-1].ID
		if err := s.repo.UpdateLastProcessedID(ctx, "contract", after); err != nil {
			return fmt.Errorf("failed to update last processed ID: %v", err)
		}

		if len(respData.Contract) < 200 {
			log.Println("Reached the last page of contracts.")
			break
		}
	}

	return nil
}
