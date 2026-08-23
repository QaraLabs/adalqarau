package contract

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/retry"
)

const (
	goszakupFetchRetries   = 6
	goszakupFetchDelay     = 2 * time.Second
	goszakupFetchMaxDelay  = 30 * time.Second
	archivalFetchBatchSize = 200
)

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

type Filter struct {
	IDs            []int64  `json:"ids,omitempty"`
	Limit          int      `json:"limit,omitempty"`
	After          int64    `json:"after,omitempty"`
	LastUpdateDate []string `json:"lastUpdateDate,omitempty"`
	FinYear        int      `json:"finYear,omitempty"`
}

type GraphQLResponse struct {
	Contract []contract.Contract `json:"Contract"`
}

type archivalContractsResponse struct {
	Contracts []contract.Contract `json:"ObContract"`
}

type SyncPageResult struct {
	Done       bool
	NextCursor int64
	Synced     int
	TrdBuyIDs  []int64
}

type graphQLRequest struct {
	Query     string         `json:"query"`
	Variables map[string]any `json:"variables"`
}

type graphQLError struct {
	Message string `json:"message"`
}

type graphQLResponse struct {
	Data   json.RawMessage `json:"data"`
	Errors []graphQLError  `json:"errors"`
}

func (s *Service) queryContracts(
	ctx context.Context,
	cfg config.Config,
	filter Filter,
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

	var respData GraphQLResponse
	if err := runGraphQL(ctx, cfg, graphqlQuery, variables, &respData); err != nil {
		return nil, fmt.Errorf("fetch data: %w", err)
	}

	return respData.Contract, nil
}

func (s *Service) queryArchivalContracts(
	ctx context.Context,
	cfg config.Config,
	filter Filter,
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

	var respData archivalContractsResponse
	if err := runGraphQL(ctx, cfg, archivalContractsQuery, variables, &respData); err != nil {
		return nil, fmt.Errorf("fetch archival contracts: %w", err)
	}

	return respData.Contracts, nil
}

func runGraphQL(
	ctx context.Context,
	cfg config.Config,
	query string,
	variables map[string]any,
	result any,
) error {
	payload, err := json.Marshal(graphQLRequest{Query: query, Variables: variables})
	if err != nil {
		return fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		cfg.Api.BaseUrl+"/v3/graphql",
		bytes.NewReader(payload),
	)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+cfg.Api.Token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<10))
		return fmt.Errorf("unexpected HTTP status %s: %s", resp.Status, strings.TrimSpace(string(body)))
	}

	var envelope graphQLResponse
	if decodeErr := json.NewDecoder(resp.Body).Decode(&envelope); decodeErr != nil {
		return fmt.Errorf("decode response: %w", decodeErr)
	}
	if len(envelope.Errors) > 0 {
		messages := make([]string, 0, len(envelope.Errors))
		for _, graphQLErr := range envelope.Errors {
			messages = append(messages, graphQLErr.Message)
		}
		return fmt.Errorf("graphql errors: %s", strings.Join(messages, "; "))
	}
	if decodeErr := json.Unmarshal(envelope.Data, result); decodeErr != nil {
		return fmt.Errorf("decode response data: %w", decodeErr)
	}
	return nil
}

const (
	// contractEntityType is the entity type for contracts in cron_info table.
	contractEntityType = "contract"

	// syncBufferDays is the number of days to look back when syncing.
	// This ensures we catch contracts that might have been updated after the last sync.
	syncBufferDays = 3
)

func (s *Service) FetchContracts(ctx context.Context, cfg config.Config) error {
	const op = "contract.Service.FetchContracts"

	logger.Info(ctx, "Fetching contracts by lastUpdateDate...")

	// Get last sync time
	lastSyncTime, err := s.GetLastSyncTime(ctx, contractEntityType)
	if err != nil {
		return fmt.Errorf("get last sync time: %w", err)
	}

	// Apply buffer to catch any missed updates
	syncFrom := lastSyncTime.AddDate(0, 0, -syncBufferDays)
	syncTo := time.Now()

	logger.Info(ctx, "Sync date range",
		slog.String("operation", op),
		slog.String("from", syncFrom.Format("2006-01-02")),
		slog.String("to", syncTo.Format("2006-01-02")))

	progress := s.initProgressTracker(ctx)
	defer close(progress.done)

	// Create date filter for API
	dateFilter := []string{
		syncFrom.Format("2006-01-02"),
		syncTo.Format("2006-01-02"),
	}

	if err = s.fetchContractsByDateLoop(ctx, cfg, dateFilter, progress); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if err = ctx.Err(); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	// Update last sync time on success
	if err = s.UpdateLastSyncTime(ctx, contractEntityType, syncTo); err != nil {
		return fmt.Errorf("update last sync time: %w", err)
	}

	logger.Info(ctx, "Sync completed successfully",
		slog.String("operation", op),
		slog.Int("total_synced", progress.total()))

	return nil
}

func (s *Service) fetchContractsByDateLoop(
	ctx context.Context,
	cfg config.Config,
	dateFilter []string,
	progress *progressTracker,
) error {
	var after int64
	seenCursors := map[int64]struct{}{after: {}}

	for {
		if err := ctx.Err(); err != nil {
			logger.Info(ctx, "Cron job canceled")
			return err
		}

		contracts, err := s.fetchBatchByDate(ctx, cfg, dateFilter, after)
		if err != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return ctxErr
			}
			return err
		}
		if err = ctx.Err(); err != nil {
			return err
		}

		if len(contracts) == 0 {
			logger.Info(ctx, "No more contracts to fetch",
				slog.Int("total_synced", progress.total()))
			return nil
		}

		if err = s.SaveContracts(ctx, cfg, contracts); err != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return ctxErr
			}
			return fmt.Errorf("save contracts: %w", err)
		}
		if err = ctx.Err(); err != nil {
			return err
		}

		count := len(contracts)
		progress.add(count)

		// Move cursor forward for pagination
		nextAfter := contracts[count-1].ID
		if nextAfter == after {
			return fmt.Errorf(
				"pagination cursor did not advance: previous_after=%d, next_after=%d",
				after,
				nextAfter,
			)
		}
		if _, exists := seenCursors[nextAfter]; exists {
			return fmt.Errorf("pagination cursor loop detected: next_after=%d", nextAfter)
		}

		after = nextAfter
		seenCursors[after] = struct{}{}
	}
}

func (s *Service) fetchBatchByDate(
	ctx context.Context,
	cfg config.Config,
	dateFilter []string,
	after int64,
) ([]contract.Contract, error) {
	businessCfg, err := s.configRepo.GetBusinessConfig(ctx)
	if err != nil {
		businessCfg = serviceconfig.DefaultBusinessConfig()
	}

	filter := Filter{
		Limit:          businessCfg.FetchContractsBatchSize,
		After:          after,
		LastUpdateDate: dateFilter,
	}

	retrier := retry.New(retry.Config{
		MaxRetries: goszakupFetchRetries,
		BaseDelay:  goszakupFetchDelay,
		MaxDelay:   goszakupFetchMaxDelay,
		OnRetry: func(n uint, retryErr error) {
			logger.Warn(
				ctx,
				"Retrying Goszakup contract batch fetch",
				slog.Uint64("attempt", uint64(n+1)),
				slog.Int64("after", after),
				logger.WithError(retryErr),
			)
		},
	})

	result, err := retrier.DoWithResult(ctx, func(runCtx context.Context) (any, error) {
		return s.queryContracts(runCtx, cfg, filter)
	})
	if err != nil {
		return nil, fmt.Errorf("query contracts: %w", err)
	}

	contracts, ok := result.([]contract.Contract)
	if !ok {
		return nil, fmt.Errorf("query contracts: unexpected result type %T", result)
	}

	return contracts, nil
}

func (s *Service) fetchBatchByFinYear(
	ctx context.Context,
	cfg config.Config,
	finYear int,
	after int64,
) ([]contract.Contract, error) {
	businessCfg, err := s.configRepo.GetBusinessConfig(ctx)
	if err != nil {
		businessCfg = serviceconfig.DefaultBusinessConfig()
	}

	filter := Filter{
		Limit:   max(businessCfg.FetchContractsBatchSize, archivalFetchBatchSize),
		After:   after,
		FinYear: finYear,
	}

	retrier := retry.New(retry.Config{
		MaxRetries: goszakupFetchRetries,
		BaseDelay:  goszakupFetchDelay,
		MaxDelay:   goszakupFetchMaxDelay,
		OnRetry: func(n uint, retryErr error) {
			logger.Warn(
				ctx,
				"Retrying Goszakup contract fin year fetch",
				slog.Uint64("attempt", uint64(n+1)),
				slog.Int("fin_year", finYear),
				slog.Int64("after", after),
				logger.WithError(retryErr),
			)
		},
	})

	result, err := retrier.DoWithResult(ctx, func(runCtx context.Context) (any, error) {
		return s.queryContracts(runCtx, cfg, filter)
	})
	if err != nil {
		return nil, fmt.Errorf("query contracts: %w", err)
	}

	contracts, ok := result.([]contract.Contract)
	if !ok {
		return nil, fmt.Errorf("query contracts: unexpected result type %T", result)
	}

	return contracts, nil
}

// FetchContractsForDateRange syncs contracts for a specific date range.
// It fetches all contracts updated between syncFrom and syncTo dates.
func (s *Service) FetchContractsForDateRange(
	ctx context.Context,
	cfg config.Config,
	syncFrom time.Time,
	syncTo time.Time,
) error {
	const op = "contract.Service.FetchContractsForDateRange"

	logger.Info(ctx, "Fetching contracts for date range",
		slog.String("operation", op),
		slog.String("from", syncFrom.Format("2006-01-02")),
		slog.String("to", syncTo.Format("2006-01-02")))

	progress := s.initProgressTracker(ctx)
	defer close(progress.done)

	dateFilter := []string{
		syncFrom.Format("2006-01-02"),
		syncTo.Format("2006-01-02"),
	}

	if err := s.fetchContractsByDateLoop(ctx, cfg, dateFilter, progress); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	logger.Info(ctx, "Date range sync completed",
		slog.String("operation", op),
		slog.Int("total_synced", progress.total()))

	return nil
}

func (s *Service) FetchContractsForFinYear(
	ctx context.Context,
	cfg config.Config,
	finYear int,
) error {
	const op = "contract.Service.FetchContractsForFinYear"

	logger.Info(ctx, "Fetching contracts for fin year",
		slog.String("operation", op),
		slog.Int("fin_year", finYear))

	progress := s.initProgressTracker(ctx)
	defer close(progress.done)

	if err := s.fetchContractsByFinYearLoop(ctx, cfg, finYear, progress); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	logger.Info(ctx, "Fin year sync completed",
		slog.String("operation", op),
		slog.Int("fin_year", finYear),
		slog.Int("total_synced", progress.total()))

	return nil
}

func (s *Service) FetchArchivalContractsForFinYear(
	ctx context.Context,
	cfg config.Config,
	finYear int,
) error {
	const op = "contract.Service.FetchArchivalContractsForFinYear"

	logger.Info(ctx, "Fetching archival contracts for fin year",
		slog.String("operation", op),
		slog.Int("fin_year", finYear))

	progress := s.initProgressTracker(ctx)
	defer close(progress.done)

	if err := s.fetchArchivalContractsByFinYearLoop(ctx, cfg, finYear, progress); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	logger.Info(ctx, "Archival fin year sync completed",
		slog.String("operation", op),
		slog.Int("fin_year", finYear),
		slog.Int("total_synced", progress.total()))

	return nil
}

func (s *Service) fetchArchivalContractsByFinYearLoop(
	ctx context.Context,
	cfg config.Config,
	finYear int,
	progress *progressTracker,
) error {
	var after int64
	seenCursors := map[int64]struct{}{after: {}}

	for {
		if err := ctx.Err(); err != nil {
			logger.Info(ctx, "Archival fin year sync canceled", slog.Int("fin_year", finYear))
			return err
		}

		contracts, err := s.fetchArchivalBatchByFinYear(ctx, cfg, finYear, after)
		if err != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return ctxErr
			}
			return err
		}
		if err = ctx.Err(); err != nil {
			return err
		}
		if len(contracts) == 0 {
			logger.Info(ctx, "No more archival contracts to fetch",
				slog.Int("fin_year", finYear),
				slog.Int64("after", after),
				slog.Int("total_synced", progress.total()))
			return nil
		}

		if err = s.SaveContracts(ctx, cfg, contracts); err != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return ctxErr
			}
			return fmt.Errorf("save archival contracts batch: %w", err)
		}
		if err = ctx.Err(); err != nil {
			return err
		}

		count := len(contracts)
		progress.add(count)

		nextAfter := contracts[count-1].ID
		if nextAfter == after {
			return fmt.Errorf(
				"archival pagination cursor did not advance: previous_after=%d, next_after=%d",
				after,
				nextAfter,
			)
		}
		if _, exists := seenCursors[nextAfter]; exists {
			return fmt.Errorf("archival pagination cursor loop detected: next_after=%d", nextAfter)
		}

		after = nextAfter
		seenCursors[after] = struct{}{}
	}
}

func (s *Service) fetchArchivalBatchByFinYear(
	ctx context.Context,
	cfg config.Config,
	finYear int,
	after int64,
) ([]contract.Contract, error) {
	businessCfg, err := s.configRepo.GetBusinessConfig(ctx)
	if err != nil {
		businessCfg = serviceconfig.DefaultBusinessConfig()
	}

	filter := Filter{
		Limit:   businessCfg.FetchContractsBatchSize,
		After:   after,
		FinYear: finYear,
	}

	retrier := retry.New(retry.Config{
		MaxRetries: goszakupFetchRetries,
		BaseDelay:  goszakupFetchDelay,
		MaxDelay:   goszakupFetchMaxDelay,
		OnRetry: func(n uint, retryErr error) {
			logger.Warn(
				ctx,
				"Retrying Goszakup archival contract fin year fetch",
				slog.Uint64("attempt", uint64(n+1)),
				slog.Int("fin_year", finYear),
				slog.Int64("after", after),
				logger.WithError(retryErr),
			)
		},
	})

	result, err := retrier.DoWithResult(ctx, func(runCtx context.Context) (any, error) {
		return s.queryArchivalContracts(runCtx, cfg, filter)
	})
	if err != nil {
		return nil, fmt.Errorf("query archival contracts: %w", err)
	}

	contracts, ok := result.([]contract.Contract)
	if !ok {
		return nil, fmt.Errorf("query archival contracts: unexpected result type %T", result)
	}

	return contracts, nil
}

func (s *Service) fetchContractsByFinYearLoop(
	ctx context.Context,
	cfg config.Config,
	finYear int,
	progress *progressTracker,
) error {
	var after int64
	seenCursors := map[int64]struct{}{after: {}}

	for {
		if err := ctx.Err(); err != nil {
			logger.Info(ctx, "Fin year sync canceled", slog.Int("fin_year", finYear))
			return err
		}

		contracts, err := s.fetchBatchByFinYear(ctx, cfg, finYear, after)
		if err != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return ctxErr
			}
			return err
		}
		if err = ctx.Err(); err != nil {
			return err
		}
		if len(contracts) == 0 {
			logger.Info(ctx, "No more contracts to fetch",
				slog.Int("fin_year", finYear),
				slog.Int("total_synced", progress.total()))
			return nil
		}

		if err = s.SaveContracts(ctx, cfg, contracts); err != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return ctxErr
			}
			return fmt.Errorf("save contracts: %w", err)
		}
		if err = ctx.Err(); err != nil {
			return err
		}

		count := len(contracts)
		progress.add(count)

		nextAfter := contracts[count-1].ID
		if nextAfter == after {
			return fmt.Errorf(
				"pagination cursor did not advance: previous_after=%d, next_after=%d",
				after,
				nextAfter,
			)
		}
		if _, exists := seenCursors[nextAfter]; exists {
			return fmt.Errorf("pagination cursor loop detected: next_after=%d", nextAfter)
		}

		after = nextAfter
		seenCursors[after] = struct{}{}
	}
}

func (s *Service) FetchAndSaveContractsPage(
	ctx context.Context,
	cfg config.Config,
	syncFrom time.Time,
	syncTo time.Time,
	cursorAfter int64,
) (SyncPageResult, error) {
	const op = "contract.Service.FetchAndSaveContractsPage"

	dateFilter := []string{
		syncFrom.Format("2006-01-02"),
		syncTo.Format("2006-01-02"),
	}

	contracts, err := s.fetchBatchByDate(ctx, cfg, dateFilter, cursorAfter)
	if err != nil {
		return SyncPageResult{}, fmt.Errorf("%s: fetch batch: %w", op, err)
	}
	if err = ctx.Err(); err != nil {
		return SyncPageResult{}, fmt.Errorf("%s: fetch batch: %w", op, err)
	}
	if len(contracts) == 0 {
		return SyncPageResult{Done: true}, nil
	}

	if err = s.SaveContracts(ctx, cfg, contracts); err != nil {
		return SyncPageResult{}, fmt.Errorf("%s: save contracts: %w", op, err)
	}
	if err = ctx.Err(); err != nil {
		return SyncPageResult{}, fmt.Errorf("%s: save contracts: %w", op, err)
	}

	nextCursor := contracts[len(contracts)-1].ID
	if nextCursor == cursorAfter {
		return SyncPageResult{}, fmt.Errorf(
			"%s: pagination cursor did not advance: cursor_after=%d",
			op,
			cursorAfter,
		)
	}

	return SyncPageResult{
		NextCursor: nextCursor,
		Synced:     len(contracts),
		TrdBuyIDs:  s.collectUniqueTrdBuyIDs(contracts),
	}, nil
}

func (s *Service) FetchAndSaveArchivalContractsPage(
	ctx context.Context,
	cfg config.Config,
	finYear int,
	cursorAfter int64,
) (SyncPageResult, error) {
	const op = "contract.Service.FetchAndSaveArchivalContractsPage"

	contracts, err := s.fetchArchivalBatchByFinYear(ctx, cfg, finYear, cursorAfter)
	if err != nil {
		return SyncPageResult{}, fmt.Errorf("%s: fetch batch: %w", op, err)
	}
	if err = ctx.Err(); err != nil {
		return SyncPageResult{}, fmt.Errorf("%s: fetch batch: %w", op, err)
	}
	if len(contracts) == 0 {
		return SyncPageResult{Done: true}, nil
	}

	if err = s.SaveContracts(ctx, cfg, contracts); err != nil {
		return SyncPageResult{}, fmt.Errorf("%s: save contracts: %w", op, err)
	}
	if err = ctx.Err(); err != nil {
		return SyncPageResult{}, fmt.Errorf("%s: save contracts: %w", op, err)
	}

	nextCursor := contracts[len(contracts)-1].ID
	if nextCursor == cursorAfter {
		return SyncPageResult{}, fmt.Errorf(
			"%s: pagination cursor did not advance: cursor_after=%d",
			op,
			cursorAfter,
		)
	}

	return SyncPageResult{
		NextCursor: nextCursor,
		Synced:     len(contracts),
		TrdBuyIDs:  s.collectUniqueTrdBuyIDs(contracts),
	}, nil
}

type progressTracker struct {
	mu sync.Mutex

	totalSynced int
	batchSynced int
	done        chan struct{}
}

func (p *progressTracker) add(count int) {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.totalSynced += count
	p.batchSynced += count
}

func (p *progressTracker) total() int {
	p.mu.Lock()
	defer p.mu.Unlock()

	return p.totalSynced
}

func (p *progressTracker) takeBatch() (int, int) {
	p.mu.Lock()
	defer p.mu.Unlock()

	batchSynced := p.batchSynced
	p.batchSynced = 0
	return batchSynced, p.totalSynced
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
				batchSynced, totalSynced := progress.takeBatch()
				if batchSynced > 0 {
					logger.Info(ctx, "Progress update",
						slog.Int("synced_last_minute", batchSynced),
						slog.Int("total_synced", totalSynced))
				}
			case <-progress.done:
				return
			}
		}
	}()

	return progress
}
