package goszakup

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/logging"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/syncing"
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
			deleted
			refSubjectTypeId
			refContractTypeId
			customerLegalAddress
			supplierLegalAddress
			trdBuyId
			trdBuyNumberAnno
			signDate
			ecEndDate
			planExecDate
			faktExecDate
			contractEndDate
			refContractCancelId
			refCurrencyCode
			exchangeRate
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
				id
				aktDate
				numberAct
				approveDate
				revokeDate
				createDateAct
				statusId
				statusNameRu
				statusNameKz
				isDeleted
				dayOverdue
				sumAvans
				sumBeginning
				sumFine
				sumPreviously
				typeAct
			}
			contractNumberSys
			ContractPayment {
				id
				actId
				createDate
				payDate
				paySum
				currency
				rate
			}
			FaktTradeMethods {
				nameRu
				nameKk: nameKz
			}
			RefContractStatus {
				nameRu
				nameKk: nameKz
			}
			RefContractCancel {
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
			deleted
			refSubjectTypeId
			refContractTypeId
			customerLegalAddress
			supplierLegalAddress
			trdBuyId
			trdBuyNumberAnno
			signDate
			ecEndDate
			planExecDate
			faktExecDate
			contractEndDate
			refContractCancelId
			refCurrencyCode
			exchangeRate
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
				id
				aktDate
				numberAct
				approveDate
				revokeDate
				createDateAct
				statusId
				statusNameRu
				statusNameKz
				isDeleted
				dayOverdue
				sumAvans
				sumBeginning
				sumFine
				sumPreviously
				typeAct
			}
			contractNumberSys
			ContractPayment {
				id
				actId
				createDate
				payDate
				paySum
				currency
				rate
			}
			FaktTradeMethods {
				nameRu
				nameKk: nameKz
			}
			RefContractStatus {
				nameRu
				nameKk: nameKz
			}
			RefContractCancel {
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

// OWS removed isDeleted from TrdApp; requesting it fails the whole query.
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
	logger     *slog.Logger
	httpClient *http.Client
	baseURL    string
	token      string

	activeTendersRetryDelay time.Duration
}

var _ syncing.ProcurementClient = (*ProcurementClient)(nil)

type graphQLError struct {
	Message string
}

type graphQLResponse struct {
	Data       json.RawMessage
	Errors     []graphQLError
	Extensions struct {
		PageInfo *graphQLPageInfo `json:"pageInfo"`
	} `json:"extensions"`
}

// graphQLPageInfo is the pagination summary OWS attaches to every response.
type graphQLPageInfo struct {
	HasNextPage bool `json:"hasNextPage"`
}

// confirmsEnd reports that OWS itself says there is nothing after this page.
// OWS returns a null collection for an empty page, which is indistinguishable
// from a malformed response unless the page info confirms the end.
func (p *graphQLPageInfo) confirmsEnd() bool {
	return p != nil && !p.HasNextPage
}

type contractsResponse struct {
	Contract []contract.Contract
}

type archivalContractsResponse struct {
	ObContract []contract.Contract
}

func NewProcurementClient(logger *slog.Logger, baseURL, token string, httpClient *http.Client) *ProcurementClient {
	return &ProcurementClient{
		logger:     logging.Required(logger),
		httpClient: httpClient,
		baseURL:    strings.TrimRight(baseURL, "/"),
		token:      token,

		activeTendersRetryDelay: activeTendersRetryDelay,
	}
}

func (c *ProcurementClient) FetchContracts(
	ctx context.Context,
	filter syncing.ProcurementFilter,
) ([]contract.Contract, error) {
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
	page, err := c.runGraphQL(ctx, graphqlQuery, variables, &response)
	if err != nil {
		return nil, fmt.Errorf("fetch data: %w", err)
	}
	if response.Contract == nil {
		if page.confirmsEnd() {
			return []contract.Contract{}, nil
		}
		return nil, syncing.NewProcurementError(fmt.Errorf("fetch data: missing Contract collection"), true, 0, false)
	}
	return response.Contract, nil
}

func (c *ProcurementClient) FetchArchivalContracts(
	ctx context.Context,
	filter syncing.ProcurementFilter,
) ([]contract.Contract, error) {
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
	page, err := c.runGraphQL(ctx, archivalContractsQuery, variables, &response)
	if err != nil {
		return nil, fmt.Errorf("fetch archival contracts: %w", err)
	}
	if response.ObContract == nil {
		if page.confirmsEnd() {
			return []contract.Contract{}, nil
		}
		return nil, syncing.NewProcurementError(fmt.Errorf("fetch archival contracts: missing ObContract collection"), true, 0, false)
	}
	return response.ObContract, nil
}

func (c *ProcurementClient) FetchTenderParticipants(
	ctx context.Context,
	trdBuyID int64,
	limit int,
) ([]contract.TenderParticipant, error) {
	if trdBuyID <= 0 {
		return nil, nil
	}

	if limit <= 0 || limit > 200 {
		limit = 200
	}

	var participants []contract.TenderParticipant
	var after int64
	seen := map[int64]struct{}{0: {}}
	for {
		var response contract.TrdAppResponse
		page, err := c.runGraphQL(ctx, trdAppQuery, map[string]any{
			"buyId": trdBuyID,
			"limit": limit,
			"after": after,
		}, &response)
		if err != nil {
			return nil, fmt.Errorf("fetch tender participants: %w", err)
		}
		if response.TrdApp == nil {
			if page.confirmsEnd() {
				return participants, nil
			}
			return nil, syncing.NewProcurementError(fmt.Errorf("fetch tender participants: missing TrdApp collection"), true, 0, false)
		}
		if len(response.TrdApp) == 0 {
			return participants, nil
		}
		for i := range response.TrdApp {
			response.TrdApp[i].TrdBuyID = trdBuyID
		}
		participants = append(participants, response.TrdApp...)
		if page.confirmsEnd() {
			return participants, nil
		}

		next := response.TrdApp[len(response.TrdApp)-1].ID
		if next <= 0 || next == after {
			return nil, fmt.Errorf("fetch tender participants: pagination cursor did not advance: previous_after=%d, next_after=%d", after, next)
		}
		if _, ok := seen[next]; ok {
			return nil, fmt.Errorf("fetch tender participants: pagination cursor loop detected: next_after=%d", next)
		}
		after = next
		seen[after] = struct{}{}
	}
}

func (c *ProcurementClient) runGraphQL(
	ctx context.Context,
	query string,
	variables map[string]any,
	result any,
) (*graphQLPageInfo, error) {
	if c.httpClient == nil {
		return nil, syncing.NewProcurementError(
			fmt.Errorf("HTTP client is not configured"), false, 0, false,
		)
	}

	payload, err := json.Marshal(map[string]any{
		"query":     query,
		"variables": variables,
	})
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.baseURL+graphqlEndpoint,
		bytes.NewReader(payload),
	)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, syncing.NewProcurementError(fmt.Errorf("send request: %w", err), true, 0, false)
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		statusErr := statusError(resp)
		if isAuthRejectedStatus(resp.StatusCode) {
			c.logger.WarnContext(ctx, "Goszakup authentication rejected",
				"status_code", resp.StatusCode, "error", statusErr)
		}
		retryable := resp.StatusCode == http.StatusRequestTimeout ||
			resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= http.StatusInternalServerError
		return nil, syncing.NewProcurementError(
			statusErr,
			retryable,
			parseRetryAfter(resp.Header.Get("Retry-After"), time.Now()),
			isAuthRejectedStatus(resp.StatusCode),
		)
	}

	var envelope graphQLResponse
	if err = json.NewDecoder(resp.Body).Decode(&envelope); err != nil {
		// A body that stalls or breaks off fails here, after Do has succeeded.
		return nil, syncing.NewProcurementError(fmt.Errorf("decode response: %w", err), true, 0, false)
	}
	if len(envelope.Errors) > 0 {
		messages := make([]string, 0, len(envelope.Errors))
		for _, graphQLErr := range envelope.Errors {
			messages = append(messages, graphQLErr.Message)
		}
		message := strings.Join(messages, "; ")
		authRejected := isGraphQLAuthenticationError(message)
		if authRejected {
			c.logger.WarnContext(ctx, "Goszakup GraphQL authentication rejected")
		}
		return nil, syncing.NewProcurementError(
			fmt.Errorf("graphql errors: %s", message),
			!authRejected && !isGraphQLValidationError(message),
			0,
			authRejected,
		)
	}
	if err = json.Unmarshal(envelope.Data, result); err != nil {
		return nil, fmt.Errorf("decode response data: %w", err)
	}
	return envelope.Extensions.PageInfo, nil
}

func isAuthRejectedStatus(status int) bool {
	return status == http.StatusUnauthorized || status == http.StatusForbidden
}

// statusError describes a response that is not a success and consumes its
// body. Goszakup explains a rejected token only in the body ("Access denied"),
// so that reason is kept; other bodies may be an error page and are dropped.
func statusError(resp *http.Response) error {
	err := fmt.Errorf("unexpected HTTP status %s", resp.Status)
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<10))
	if !isAuthRejectedStatus(resp.StatusCode) {
		return err
	}
	var reason struct {
		Message string `json:"message"`
	}
	if json.Unmarshal(body, &reason) != nil {
		return err
	}
	message := strings.TrimSpace(reason.Message)
	if message == "" || len(message) > 200 {
		return err
	}
	return fmt.Errorf("%w: %s", err, message)
}

func isGraphQLAuthenticationError(message string) bool {
	message = strings.ToLower(message)
	return strings.Contains(message, "unauthenticated") ||
		strings.Contains(message, "unauthorized") ||
		strings.Contains(message, "token expired") ||
		strings.Contains(message, "invalid token")
}

func isGraphQLValidationError(message string) bool {
	message = strings.ToLower(message)
	return strings.Contains(message, "cannot query field") ||
		strings.Contains(message, "unknown argument") ||
		strings.Contains(message, "validation") ||
		strings.Contains(message, "variable $")
}

func parseRetryAfter(value string, now time.Time) time.Duration {
	if seconds, err := strconv.Atoi(strings.TrimSpace(value)); err == nil && seconds > 0 {
		return time.Duration(seconds) * time.Second
	}
	if retryAt, err := http.ParseTime(value); err == nil && retryAt.After(now) {
		return retryAt.Sub(now)
	}
	return 0
}
