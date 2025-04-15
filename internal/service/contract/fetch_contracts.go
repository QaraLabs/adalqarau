package contract

import (
	"context"
	"fmt"

	"github.com/DACA-Project/daca-api/config"
	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/machinebox/graphql"
	"github.com/rs/zerolog/log"
)

type ContractFilter struct {
	IDs   []int64 `json:"ids,omitempty"`
	Limit int     `json:"limit,omitempty"`
	After int64   `json:"after,omitempty"`
}

type GraphQLResponse struct {
	Contract []models.Contract `json:"Contract"`
}

func (s *Service) queryContracts(ctx context.Context, cfg config.Config, filter ContractFilter) ([]models.Contract, error) {
	client := graphql.NewClient(cfg.API.BaseURL + "/v3/graphql")

	query := `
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
			TrdBuy {
				totalSum
			}
		}
	}`

	req := graphql.NewRequest(query)

	if len(filter.IDs) > 0 {
		req.Var("ids", filter.IDs)
	}
	if filter.Limit > 0 {
		req.Var("limit", filter.Limit)
	}
	if filter.After > 0 || len(filter.IDs) == 0 {
		req.Var("after", filter.After)
	}

	req.Header.Set("Authorization", "Bearer "+cfg.API.Token)
	req.Header.Set("Content-Type", "application/json")

	var respData GraphQLResponse
	if err := client.Run(ctx, req, &respData); err != nil {
		return nil, fmt.Errorf("failed to fetch data: %w", err)
	}

	return respData.Contract, nil
}

func (s *Service) FetchContracts(ctx context.Context, cfg config.Config) error {
	log.Info().Msg("Fetching contracts data...")

	after, err := s.repo.GetLastProcessedID(ctx, "contract")
	if err != nil {
		return fmt.Errorf("failed to get last processed ID: %w", err)
	}

	for {
		select {
		case <-ctx.Done():
			log.Info().Msg("Cron job canceled")
			return nil
		default:
		}

		filter := ContractFilter{
			Limit: cfg.Cron.FetchContractsBatchSize,
			After: after,
		}

		contracts, err := s.queryContracts(ctx, cfg, filter)
		if err != nil {
			return fmt.Errorf("failed to query contracts: %w", err)
		}

		if len(contracts) == 0 {
			if err := s.repo.UpdateLastProcessedID(ctx, "contract", 0); err != nil {
				return fmt.Errorf("failed to update last processed ID: %w", err)
			}
			log.Info().Msg("No more contracts to fetch.")
			break
		}

		if err := s.SaveContracts(ctx, cfg, contracts); err != nil {
			return fmt.Errorf("error saving contracts: %w", err)
		}

		log.Info().Int("count", len(contracts)).Msg("Successfully saved contracts")

		after = contracts[len(contracts)-1].ID
		if err := s.repo.UpdateLastProcessedID(ctx, "contract", after); err != nil {
			return fmt.Errorf("failed to update last processed ID: %w", err)
		}

		if len(contracts) < cfg.Cron.FetchContractsBatchSize {
			log.Info().Msg("Reached the last page of contracts.")
			break
		}
	}

	return nil
}

func (s *Service) ResyncContracts(ctx context.Context, cfg config.Config) error {
	log.Info().Msg("Resyncing contracts data...")

	ids, err := s.repo.GetAllContractIDs(ctx)
	if err != nil {
		return fmt.Errorf("failed to fetch contract IDs: %w", err)
	}

	if len(ids) == 0 {
		log.Info().Msg("No contracts found for resync.")
		return nil
	}

	const batchSize = 50
	for i := 0; i < len(ids); i += batchSize {
		end := i + batchSize
		if end > len(ids) {
			end = len(ids)
		}

		filter := ContractFilter{
			IDs: ids[i:end],
		}

		contracts, err := s.queryContracts(ctx, cfg, filter)
		if err != nil {
			return fmt.Errorf("failed to query contracts: %w", err)
		}

		if err := s.SaveContracts(ctx, cfg, contracts); err != nil {
			return fmt.Errorf("error saving resynced contracts: %w", err)
		}

		log.Info().
			Int("count", len(contracts)).
			Int("progress", i+len(contracts)).
			Int("total", len(ids)).
			Msg("Successfully resynced contracts")
	}

	return nil
}
