package unload_excel

import (
	"context"

	"github.com/DACA-Project/daca-api/config"
	"github.com/DACA-Project/daca-api/internal/app/contract_diff"
	"github.com/DACA-Project/daca-api/internal/app/customer_supplier_pair"
	"github.com/DACA-Project/daca-api/internal/app/dumping_contracts"
	"github.com/DACA-Project/daca-api/internal/app/minimal_dumping_contracts"
	"github.com/DACA-Project/daca-api/internal/app/problematic_contracts"
	"github.com/DACA-Project/daca-api/internal/app/telegram"
	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/DACA-Project/daca-api/internal/service/contract"
)

type Service struct {
	repo                    Repository
	contractDiff            contract_diff.Service
	customerSupplierPair    customer_supplier_pair.Service
	problematicContracts    problematic_contracts.Service
	dumpingContracts        dumping_contracts.Service
	minimalDumpingContracts minimal_dumping_contracts.Service
	contract                contract.Service
	s3                      S3
	minio                   config.Minio
	telegram                telegram.Service
}

//go:generate minimock -i Repository -o ./mocks -s "_mock.go"
type Repository interface {
	CreateUnload(ctx context.Context, unload models.Unload) (int64, error)
	GetUnloadList(ctx context.Context) ([]models.Unload, error)
	GetUnloadListByLogin(ctx context.Context, login string) ([]models.Unload, error)
	GetDownloadURL(ctx context.Context, unloadID int64) (string, error)
	CancelUnload(ctx context.Context, unloadID int64) error
	GetNextUnloadRequest(ctx context.Context) (models.Unload, error)
	UpdateUnloadStatus(ctx context.Context, unloadID int64, status models.Status) error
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
	contractDiff contract_diff.Service,
	customerSupplierPair customer_supplier_pair.Service,
	problematicContracts problematic_contracts.Service,
	dumpingContracts dumping_contracts.Service,
	minimalDumpingContracts minimal_dumping_contracts.Service,
	contract contract.Service,
	s3 S3,
	minio config.Minio,
	telegram telegram.Service,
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
	}
}
