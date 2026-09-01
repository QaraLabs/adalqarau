package goszakup

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	contractmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	contractservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract"
)

const graphqlEndpoint = "/v3/graphql"

const graphqlQuery = `
	query Contract($ids: [Int!], $limit: Int, $after: Int, $lastUpdateDate: [String!], $finYear: Int) {
		Contract(filter: { id: $ids, lastUpdateDate: $lastUpdateDate, finYear: $finYear }, limit: $limit, after: $after) {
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
				nameKk: nameKz
				fullNameKk: fullNameKz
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
				nameKk: nameKz
				fullNameKk: fullNameKz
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
				nameKk: nameKz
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
					descKk: descKz
					extraDescKk: extraDescKz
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

const archivalContractsQuery = `
	query ObContract($limit: Int, $after: Int, $finYear: Int) {
		ObContract(filter: { finYear: $finYear }, limit: $limit, after: $after) {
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
				nameKk: nameKz
				fullNameKk: fullNameKz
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
				nameKk: nameKz
				fullNameKk: fullNameKz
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
				nameKk: nameKz
			}
			ContractUnits: ObContractUnits {
				Plans: ObPlans {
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
					descKk: descKz
					extraDescKk: extraDescKz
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

const trdAppQuery = `
	query TrdApp($buyId: Int!, $limit: Int, $after: Int) {
		TrdApp(filter: { buyId: $buyId }, limit: $limit, after: $after) {
			id
			supplierId
			supplierBinIin
			dateApply
			Supplier {
				pid
				bin
				iin
				nameRu
				fullNameRu
			}
		}
	}
`

type ProcurementClient struct {
	httpClient *http.Client
	baseURL    string
	token      string
}

var _ contractservice.ProcurementClient = (*ProcurementClient)(nil)

type graphQLError struct {
	Message string
}

type graphQLResponse struct {
	Data   json.RawMessage
	Errors []graphQLError
}

type contractsResponse struct {
	Contract []contractmodel.Contract
}

type archivalContractsResponse struct {
	ObContract []contractmodel.Contract
}

func NewProcurementClient(baseURL, token string, httpClient *http.Client) *ProcurementClient {
	return &ProcurementClient{
		httpClient: httpClient,
		baseURL:    strings.TrimRight(baseURL, "/"),
		token:      token,
	}
}

func (c *ProcurementClient) FetchContracts(
	ctx context.Context,
	filter contractservice.ProcurementFilter,
) ([]contractmodel.Contract, error) {
	variables := make(map[string]any, 5)
	if len(filter.IDs) > 0 {
		variables["ids"] = filter.IDs
	}
	if filter.Limit > 0 {
		variables["limit"] = filter.Limit
	}
	if filter.After > 0 || len(filter.IDs) == 0 {
		variables["after"] = filter.After
	}
	if len(filter.LastUpdateDate) > 0 {
		variables["lastUpdateDate"] = filter.LastUpdateDate
	}
	if filter.FinYear > 0 {
		variables["finYear"] = filter.FinYear
	}

	var response contractsResponse
	if err := c.runGraphQL(ctx, graphqlQuery, variables, &response); err != nil {
		return nil, fmt.Errorf("fetch data: %w", err)
	}
	return response.Contract, nil
}

func (c *ProcurementClient) FetchArchivalContracts(
	ctx context.Context,
	filter contractservice.ProcurementFilter,
) ([]contractmodel.Contract, error) {
	variables := make(map[string]any, 3)
	if filter.Limit > 0 {
		variables["limit"] = filter.Limit
	}
	if filter.After > 0 {
		variables["after"] = filter.After
	}
	if filter.FinYear > 0 {
		variables["finYear"] = filter.FinYear
	}

	var response archivalContractsResponse
	if err := c.runGraphQL(ctx, archivalContractsQuery, variables, &response); err != nil {
		return nil, fmt.Errorf("fetch archival contracts: %w", err)
	}
	return response.ObContract, nil
}

func (c *ProcurementClient) FetchTenderParticipants(
	ctx context.Context,
	trdBuyID int64,
	limit int,
) ([]contractmodel.TenderParticipant, error) {
	if trdBuyID <= 0 {
		return nil, nil
	}

	var response contractmodel.TrdAppResponse
	if err := c.runGraphQL(ctx, trdAppQuery, map[string]any{
		"buyId": trdBuyID,
		"limit": limit,
	}, &response); err != nil {
		return nil, fmt.Errorf("fetch tender participants: %w", err)
	}
	for i := range response.TrdApp {
		response.TrdApp[i].TrdBuyID = trdBuyID
	}
	return response.TrdApp, nil
}

func (c *ProcurementClient) runGraphQL(
	ctx context.Context,
	query string,
	variables map[string]any,
	result any,
) error {
	if c.httpClient == nil {
		return fmt.Errorf("HTTP client is not configured")
	}

	payload, err := json.Marshal(map[string]any{
		"query":     query,
		"variables": variables,
	})
	if err != nil {
		return fmt.Errorf("marshal request: %w", err)
	}
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.baseURL+graphqlEndpoint,
		bytes.NewReader(payload),
	)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<10))
		return fmt.Errorf("unexpected HTTP status %s: %s", resp.Status, strings.TrimSpace(string(body)))
	}

	var envelope graphQLResponse
	if err = json.NewDecoder(resp.Body).Decode(&envelope); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}
	if len(envelope.Errors) > 0 {
		messages := make([]string, 0, len(envelope.Errors))
		for _, graphQLErr := range envelope.Errors {
			messages = append(messages, graphQLErr.Message)
		}
		return fmt.Errorf("graphql errors: %s", strings.Join(messages, "; "))
	}
	if err = json.Unmarshal(envelope.Data, result); err != nil {
		return fmt.Errorf("decode response data: %w", err)
	}
	return nil
}
