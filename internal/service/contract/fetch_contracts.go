package contract

import (
	"context"
	"fmt"
	"log"

	"github.com/RomanVassilchenko/DACA/config"
	"github.com/RomanVassilchenko/DACA/internal/models"
	"github.com/machinebox/graphql"
)

func (s *Service) FetchContracts(ctx context.Context, cfg config.Config) error {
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

		if len(respData.Contract) < cfg.Cron.FetchContractsBatchSize {
			log.Println("Reached the last page of contracts.")
			break
		}
	}

	return nil
}
