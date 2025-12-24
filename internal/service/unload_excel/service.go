package unload_excel

import (
	"context"

	"github.com/DACA-Project/daca-api/config"
	"github.com/DACA-Project/daca-api/internal/model/export"
	serviceanomalousprices "github.com/DACA-Project/daca-api/internal/service/anomalous_prices"
	"github.com/DACA-Project/daca-api/internal/service/contract"
	servicecontractdiff "github.com/DACA-Project/daca-api/internal/service/contract_diff"
	servicepair "github.com/DACA-Project/daca-api/internal/service/customer_supplier_pair"
	servicedumping "github.com/DACA-Project/daca-api/internal/service/dumping_contracts"
	servicefrequentcobidders "github.com/DACA-Project/daca-api/internal/service/frequent_cobidders"
	serviceminimaldumping "github.com/DACA-Project/daca-api/internal/service/minimal_dumping_contracts"
	serviceproblematic "github.com/DACA-Project/daca-api/internal/service/problematic_contracts"
)

type Service struct {
	repo                    Repository
	contractDiff            *servicecontractdiff.Service
	customerSupplierPair    *servicepair.Service
	problematicContracts    *serviceproblematic.Service
	dumpingContracts        *servicedumping.Service
	minimalDumpingContracts *serviceminimaldumping.Service
	frequentCobidders       *servicefrequentcobidders.Service
	anomalousPrices         *serviceanomalousprices.Service
	contract                *contract.Service
	s3                      S3
	minio                   config.Minio
	telegram                TelegramService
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

//go:generate minimock -i S3 -o ./mocks -s "_mock.go"
type S3 interface {
	UploadFile(
		ctx context.Context,
		bucket, key string,
		data []byte,
		contentType string,
	) (string, error)
	GetFile(ctx context.Context, bucket, key string) ([]byte, error)
	GetPermanentFileURL(bucket, key string) (string, error)
	GetBucket() string
}

//go:generate minimock -i TelegramService -o ./mocks -s "_mock.go"

// TelegramService defines the interface for sending unload-related notifications via Telegram.
type TelegramService interface {
	NotifyUnloadCreated(ctx context.Context, unload export.Unload) error
	NotifyUnloadCompleted(ctx context.Context, unload export.Unload) error
	NotifyUserUnloadCompleted(ctx context.Context, unload export.Unload) error
}

func NewUnloadExcelService(
	repo Repository,
	contractDiff *servicecontractdiff.Service,
	customerSupplierPair *servicepair.Service,
	problematicContracts *serviceproblematic.Service,
	dumpingContracts *servicedumping.Service,
	minimalDumpingContracts *serviceminimaldumping.Service,
	frequentCobidders *servicefrequentcobidders.Service,
	anomalousPrices *serviceanomalousprices.Service,
	contract *contract.Service,
	s3 S3,
	minio config.Minio,
	telegram TelegramService,
	secretKey string,
) *Service {
	return &Service{
		repo:                    repo,
		contractDiff:            contractDiff,
		customerSupplierPair:    customerSupplierPair,
		problematicContracts:    problematicContracts,
		dumpingContracts:        dumpingContracts,
		minimalDumpingContracts: minimalDumpingContracts,
		frequentCobidders:       frequentCobidders,
		anomalousPrices:         anomalousPrices,
		contract:                contract,
		s3:                      s3,
		minio:                   minio,
		telegram:                telegram,
		secretKey:               secretKey,
	}
}
