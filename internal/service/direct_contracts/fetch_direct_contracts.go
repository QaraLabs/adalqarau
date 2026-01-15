package direct_contracts

import (
	"context"
	"fmt"
	"time"

	"github.com/DACA-Project/daca-api/config"
	"github.com/DACA-Project/daca-api/internal/model/contract"
	"github.com/DACA-Project/daca-api/internal/tools/logger"
	"github.com/machinebox/graphql"
)

const directContractsQuery = `
	query Contract($ids: [Int!], $limit: Int, $after: Int) {
		Contract(filter: { id: $ids }, limit: $limit, after: $after) {
			id
			contractSum
			faktSum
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
			customerLegalAddress
			supplierLegalAddress
			trdBuyId
			trdBuyNumberAnno
			Supplier {
				pid
				bin
				iin
				inn
				unp
				nameRu
				fullNameRu
				email
				phone
				website
				countryCode
				qvazi
				customer
				organizer
				markNationalCompany
				year
				supplier
				typeSupplier
			}
			Customer {
				pid
				bin
				iin
				inn
				unp
				nameRu
				fullNameRu
				email
				phone
				website
				countryCode
				qvazi
				customer
				organizer
				markNationalCompany
				year
				supplier
				typeSupplier
			}
			Acts {
				typeAct
			}
			contractNumberSys
			ContractPayment {
				payDate
				paySum
			}
			FaktTradeMethods {
				nameRu
			}
			ContractUnits {
				Plans {
					id
					rootrecordId
					refTradeMethodsId
					refUnitsCode
					codeGu
					count
					price
					amount
					refMonthsId
					refPlnPointStatusId
					refSubjectTypeId
					refEnstruCode
					refEnstruId
					dateCreate
					timestamp
					refPointTypeId
					descRu
					extraDescRu
					sum1
					supplyDateRu
					prepayment
					refJustificationId
					refAmendmentAgreemTypeId
					createdinActId
					isActive
					activeActId
					isDeleted
					plnPointYear
					refAmendmAgreemJustifId
				}
			}
		}
	}
`

type Filter struct {
	IDs   []int64 `json:"ids,omitempty"`
	Limit int     `json:"limit,omitempty"`
	After int64   `json:"after,omitempty"`
}

type GraphQLResponse struct {
	Contract []contract.Contract `json:"Contract"`
}

func (s *Service) queryContracts(
	ctx context.Context,
	cfg config.Config,
	filter Filter,
) ([]contract.Contract, error) {
	client := graphql.NewClient(cfg.Api.BaseUrl + "/v3/graphql")

	req := graphql.NewRequest(directContractsQuery)

	if len(filter.IDs) > 0 {
		req.Var("ids", filter.IDs)
	}
	if filter.Limit > 0 {
		req.Var("limit", filter.Limit)
	}
	if filter.After > 0 || len(filter.IDs) == 0 {
		req.Var("after", filter.After)
	}

	req.Header.Set("Authorization", "Bearer "+cfg.Api.Token)
	req.Header.Set("Content-Type", "application/json")

	var respData GraphQLResponse
	if err := client.Run(ctx, req, &respData); err != nil {
		return nil, fmt.Errorf("failed to fetch data: %w", err)
	}

	return respData.Contract, nil
}

func (s *Service) FetchDirectContracts(ctx context.Context, cfg config.Config) error {
	logger.Info(ctx, "Fetching direct contracts data...")

	after, err := s.repo.GetLastProcessedID(ctx, directContractsEntityType)
	if err != nil {
		return fmt.Errorf("failed to get last processed ID: %w", err)
	}

	progress := s.initProgressTracker(ctx)
	defer close(progress.done)

	return s.fetchContractsLoop(ctx, cfg, after, progress)
}

type progressTracker struct {
	totalSynced int
	batchSynced int
	done        chan struct{}
}

func (s *Service) initProgressTracker(ctx context.Context) *progressTracker {
	progress := &progressTracker{
		done: make(chan struct{}),
	}

	ticker := time.NewTicker(1 * time.Minute)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				if progress.batchSynced > 0 {
					logger.Info(ctx, "Progress update",
						logger.WithInt("synced_last_minute", progress.batchSynced),
						logger.WithInt("total_synced", progress.totalSynced))
					progress.batchSynced = 0
				}
			case <-progress.done:
				return
			}
		}
	}()

	return progress
}

func (s *Service) fetchContractsLoop(
	ctx context.Context,
	cfg config.Config,
	after int64,
	progress *progressTracker,
) error {
	for {
		select {
		case <-ctx.Done():
			logger.Info(ctx, "Cron job canceled")
			return nil
		default:
		}

		contracts, shouldBreak, err := s.fetchBatch(ctx, cfg, after)
		if err != nil {
			return err
		}

		if shouldBreak {
			logger.Info(ctx, "No more direct contracts to fetch.",
				logger.WithInt("total_synced", progress.totalSynced))
			break
		}

		if err = s.SaveDirectContracts(ctx, contracts); err != nil {
			return fmt.Errorf("error saving direct contracts: %w", err)
		}

		after, shouldBreak, err = s.updateProgress(ctx, contracts, progress)
		if err != nil {
			return err
		}

		if shouldBreak {
			logger.Info(ctx, "Reached the last page of direct contracts.",
				logger.WithInt("total_synced", progress.totalSynced))
			break
		}
	}

	return nil
}

func (s *Service) fetchBatch(
	ctx context.Context,
	cfg config.Config,
	after int64,
) ([]contract.Contract, bool, error) {
	filter := Filter{
		Limit: directContractsFetchLimit,
		After: after,
	}

	contracts, err := s.queryContracts(ctx, cfg, filter)
	if err != nil {
		return nil, false, fmt.Errorf("failed to query contracts: %w", err)
	}

	if len(contracts) == 0 {
		if err = s.repo.UpdateLastProcessedID(ctx, directContractsEntityType, 0); err != nil {
			return nil, false, fmt.Errorf("failed to update last processed ID: %w", err)
		}
		return nil, true, nil
	}

	return contracts, false, nil
}

func (s *Service) updateProgress(
	ctx context.Context,
	contracts []contract.Contract,
	progress *progressTracker,
) (int64, bool, error) {
	count := len(contracts)
	progress.totalSynced += count
	progress.batchSynced += count

	after := contracts[count-1].ID
	if err := s.repo.UpdateLastProcessedID(ctx, directContractsEntityType, after); err != nil {
		return 0, false, fmt.Errorf("failed to update last processed ID: %w", err)
	}

	shouldBreak := count < directContractsFetchLimit
	return after, shouldBreak, nil
}
