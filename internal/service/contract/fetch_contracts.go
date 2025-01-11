package contract

import (
	"context"
	"fmt"
	"log"

	"github.com/DACA-Project/daca-api/config"
	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/machinebox/graphql"
)

func (s *Service) queryContracts(ctx context.Context, cfg config.Config, filter map[string]interface{}) ([]models.Contract, error) {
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
		}
	}`

	variables := filter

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
		return nil, fmt.Errorf("failed to fetch data: %v", err)
	}

	return respData.Contract, nil
}

func (s *Service) FetchContracts(ctx context.Context, cfg config.Config) error {
	log.Println("Fetching contracts data...")

	after, err := s.repo.GetLastProcessedID(ctx, "contract")
	if err != nil {
		return err
	}

	for {
		select {
		case <-ctx.Done():
			log.Println("Cron job canceled")
			return nil
		default:
		}

		contracts, err := s.queryContracts(ctx, cfg, map[string]interface{}{
			"limit": cfg.Cron.FetchContractsBatchSize,
			"after": after,
		})
		if err != nil {
			return err
		}

		if len(contracts) == 0 {
			if err := s.repo.UpdateLastProcessedID(ctx, "contract", 0); err != nil {
				return fmt.Errorf("failed to update last processed ID: %v", err)
			}
			log.Println("No more contracts to fetch.")
			break
		}

		if err := s.SaveContracts(ctx, cfg, contracts); err != nil {
			return fmt.Errorf("error saving contracts: %v", err)
		}

		log.Printf("Successfully saved %d contracts", len(contracts))

		after = contracts[len(contracts)-1].ID
		if err := s.repo.UpdateLastProcessedID(ctx, "contract", after); err != nil {
			return fmt.Errorf("failed to update last processed ID: %v", err)
		}

		if len(contracts) < cfg.Cron.FetchContractsBatchSize {
			log.Println("Reached the last page of contracts.")
			break
		}
	}

	return nil
}

func (s *Service) ResyncContracts(ctx context.Context, cfg config.Config) error {
	log.Println("Resyncing contracts data...")

	ids, err := s.repo.GetAllContractIDs(ctx)
	if err != nil {
		return fmt.Errorf("failed to fetch contract IDs: %v", err)
	}

	if len(ids) == 0 {
		log.Println("No contracts found for resync.")
		return nil
	}

	const batchSize = 50
	for i := 0; i < len(ids); i += batchSize {
		end := i + batchSize
		if end > len(ids) {
			end = len(ids)
		}

		batchIDs := ids[i:end]
		contracts, err := s.queryContracts(ctx, cfg, map[string]interface{}{
			"filter": map[string]interface{}{
				"id": batchIDs,
			},
		})
		if err != nil {
			return err
		}

		if err := s.SaveContracts(ctx, cfg, contracts); err != nil {
			return fmt.Errorf("error saving resynced contracts: %v", err)
		}

		log.Printf("Successfully resynced %d contracts (%d/%d)", len(contracts), i+batchSize, len(ids))
	}

	return nil
}
