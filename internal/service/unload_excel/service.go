package unload_excel

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/model/export"

	"github.com/DACA-Project/daca-api/config"
	"github.com/DACA-Project/daca-api/internal/app/telegram"
	"github.com/DACA-Project/daca-api/internal/service/contract"
	service_contract_diff "github.com/DACA-Project/daca-api/internal/service/contract_diff"
	service_pair "github.com/DACA-Project/daca-api/internal/service/customer_supplier_pair"
	service_dumping "github.com/DACA-Project/daca-api/internal/service/dumping_contracts"
	service_minimal_dumping "github.com/DACA-Project/daca-api/internal/service/minimal_dumping_contracts"
	service_problematic "github.com/DACA-Project/daca-api/internal/service/problematic_contracts"
)

type Service struct {
	repo                    Repository
	contractDiff            *service_contract_diff.Service
	customerSupplierPair    *service_pair.Service
	problematicContracts    *service_problematic.Service
	dumpingContracts        *service_dumping.Service
	minimalDumpingContracts *service_minimal_dumping.Service
	contract                contract.Service
	s3                      S3
	minio                   config.Minio
	telegram                telegram.Service
	secretKey               string
}

//go:generate minimock -i Repository -o ./mocks -s "_mock.go"
type Repository interface {
	CreateUnload(ctx context.Context, unload export.Unload) (int64, error)
	GetUnloadList(ctx context.Context) ([]export.Unload, error)
	GetUnloadListByLogin(ctx context.Context, login string) ([]export.Unload, error)
	GetDownloadURL(ctx context.Context, unloadID int64) (string, error)
	CancelUnload(ctx context.Context, unloadID int64) error
	GetNextUnloadRequest(ctx context.Context) (export.Unload, error)
	UpdateUnloadStatus(ctx context.Context, unloadID int64, status export.Status) error
	CompleteUnload(ctx context.Context, unloadID int64, url string) error
}

type S3 interface {
	UploadFile(
		ctx context.Context,
		bucket, key string,
		data []byte,
		contentType string,
	) (string, error)
	GetFile(ctx context.Context, bucket, key string) ([]byte, error)
	GetPermanentFileURL(bucket, key string) (string, error)
}

func NewUnloadExcelService(
	repo Repository,
	contractDiff *service_contract_diff.Service,
	customerSupplierPair *service_pair.Service,
	problematicContracts *service_problematic.Service,
	dumpingContracts *service_dumping.Service,
	minimalDumpingContracts *service_minimal_dumping.Service,
	contract contract.Service,
	s3 S3,
	minio config.Minio,
	telegram telegram.Service,
	secretKey string,
) *Service {
	return &Service{
		repo:                    repo,
		contractDiff:            contractDiff,
		customerSupplierPair:    customerSupplierPair,
		problematicContracts:    problematicContracts,
		dumpingContracts:        dumpingContracts,
		minimalDumpingContracts: minimalDumpingContracts,
		contract:                contract,
		s3:                      s3,
		minio:                   minio,
		telegram:                telegram,
		secretKey:               secretKey,
	}
}
