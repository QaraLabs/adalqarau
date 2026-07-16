package middleware

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

const (
	_indicatorResponseCacheTTL = 48 * time.Hour
	_publicCacheKeyVersion     = "v2"
)

var _volatileCachedResponseHeaders = map[string]struct{}{
	strings.ToLower(ServerTimingHeader):  {},
	strings.ToLower(SLOClassHeader):      {},
	strings.ToLower(CacheStatusHeader):   {},
	strings.ToLower(RequestIDHeader):     {},
	strings.ToLower(CorrelationIDHeader): {},
	"set-cookie":                         {},
	"baggage":                            {},
	"grpc-trace-bin":                     {},
	"traceparent":                        {},
	"tracestate":                         {},
	"x-b3-flags":                         {},
	"x-b3-parentspanid":                  {},
	"x-b3-sampled":                       {},
	"x-b3-spanid":                        {},
	"x-b3-traceid":                       {},
	"x-cloud-trace-context":              {},
}

var _publicCacheableHTTPPaths = map[string]string{
	"/v1/accelerated_payments":                                                   "accelerated_payments",
	"/v1/accelerated_payments/fakt_trade_methods":                                "accelerated_payments",
	"/v1/accelerated_payments/years":                                             "accelerated_payments",
	"/v1/contract_sum_increase":                                                  "contract_sum_increase",
	"/v1/contract_sum_increase/fakt_trade_methods":                               "contract_sum_increase",
	"/v1/contract_sum_increase/years":                                            "contract_sum_increase",
	"/v1/minimal_dumping":                                                        "minimal_dumping",
	"/v1/minimal_dumping/fakt_trade_methods":                                     "minimal_dumping",
	"/v1/minimal_dumping/years":                                                  "minimal_dumping",
	"/v1/super_dumping":                                                          "super_dumping",
	"/v1/super_dumping/fakt_trade_methods":                                       "super_dumping",
	"/v1/super_dumping/years":                                                    "super_dumping",
	"/v1/anomalous_prices":                                                       "anomalous_prices",
	"/v1/anomalous_prices/comparison":                                            "anomalous_prices",
	"/v1/anomalous_prices/years":                                                 "anomalous_prices",
	"/v1/contract_fragmentation":                                                 "contract_fragmentation",
	"/v1/contract_fragmentation/fakt_trade_methods":                              "contract_fragmentation",
	"/v1/contract_fragmentation/years":                                           "contract_fragmentation",
	"/v1/partnership_intensity":                                                  "partnership_intensity",
	"/v1/partnership_intensity/contracts":                                        "partnership_intensity",
	"/v1/joint_bidders":                                                          "joint_bidders",
	"/v1/joint_bidders/contracts":                                                "joint_bidders",
	"/v1/joint_bidders/years":                                                    "joint_bidders",
	"/v1/visualization/market-stats":                                             "visualization",
	"/v1/visualization/tender-competition":                                       "visualization",
	"/v1/visualization/tender-distribution":                                      "visualization",
	"/v1/visualization/procurement-by-trade-method":                              "visualization",
	"/v1/visualization/high-risk-cobidders":                                      "visualization",
	"/accelerated_payments.v1.AcceleratedPaymentsService/GetAcceleratedPayments": "accelerated_payments",
	"/accelerated_payments.v1.AcceleratedPaymentsService/GetAcceleratedPaymentsFaktTradeMethods":       "accelerated_payments",
	"/accelerated_payments.v1.AcceleratedPaymentsService/GetAcceleratedPaymentsYears":                  "accelerated_payments",
	"/contract_sum_increase.v1.ContractSumIncreaseService/GetContractSumIncreases":                     "contract_sum_increase",
	"/contract_sum_increase.v1.ContractSumIncreaseService/GetContractSumIncreaseFaktTradeMethods":      "contract_sum_increase",
	"/contract_sum_increase.v1.ContractSumIncreaseService/GetContractSumIncreaseYears":                 "contract_sum_increase",
	"/minimal_dumping.v1.MinimalDumpingService/GetMinimalDumpingContracts":                             "minimal_dumping",
	"/minimal_dumping.v1.MinimalDumpingService/GetMinimalDumpingFaktTradeMethods":                      "minimal_dumping",
	"/minimal_dumping.v1.MinimalDumpingService/GetMinimalDumpingYears":                                 "minimal_dumping",
	"/super_dumping.v1.SuperDumpingService/GetSuperDumpingContracts":                                   "super_dumping",
	"/super_dumping.v1.SuperDumpingService/GetSuperDumpingFaktTradeMethods":                            "super_dumping",
	"/super_dumping.v1.SuperDumpingService/GetSuperDumpingYears":                                       "super_dumping",
	"/anomalous_prices.v1.AnomalousPricesService/GetAnomalousPrices":                                   "anomalous_prices",
	"/anomalous_prices.v1.AnomalousPricesService/GetAnomalousPriceComparison":                          "anomalous_prices",
	"/anomalous_prices.v1.AnomalousPricesService/GetAnomalousPricesYears":                              "anomalous_prices",
	"/contract_fragmentation.v1.ContractFragmentationService/GetContractFragmentations":                "contract_fragmentation",
	"/contract_fragmentation.v1.ContractFragmentationService/GetContractFragmentationFaktTradeMethods": "contract_fragmentation",
	"/contract_fragmentation.v1.ContractFragmentationService/GetContractFragmentationYears":            "contract_fragmentation",
	"/partnership_intensity.v1.PartnershipIntensityService/GetPartnershipIntensities":                  "partnership_intensity",
	"/partnership_intensity.v1.PartnershipIntensityService/GetPartnershipContracts":                    "partnership_intensity",
	"/joint_bidders.v1.JointBiddersService/GetJointBidders":                                            "joint_bidders",
	"/joint_bidders.v1.JointBiddersService/GetJointBidderContracts":                                    "joint_bidders",
	"/joint_bidders.v1.JointBiddersService/GetAvailableYears":                                          "joint_bidders",
	"/visualization.v1.VisualizationService/GetMarketStats":                                            "visualization",
	"/visualization.v1.VisualizationService/GetTenderCompetition":                                      "visualization",
	"/visualization.v1.VisualizationService/GetTenderDistribution":                                     "visualization",
	"/visualization.v1.VisualizationService/GetProcurementByTradeMethod":                               "visualization",
	"/visualization.v1.VisualizationService/GetHighRiskCobidders":                                      "visualization",
}

type publicHTTPCacheEntry struct {
	statusCode int
	header     http.Header
	body       []byte
}

type publicCacheRequestMetadata struct {
	indicator     string
	endpoint      string
	cacheKey      string
	requestHash   string
	canonicalJSON []byte
}

type publicHTTPRecorder struct {
	header     http.Header
	body       bytes.Buffer
	statusCode int
}

type cachedHTTPResponse struct {
	StatusCode int                 `json:"statusCode"`
	Header     map[string][]string `json:"header"`
	Body       string              `json:"body"`
}

type PublicHTTPCacheQueries interface {
	GetIndicatorResponseCache(context.Context, string) (db.IndicatorResponseCache, error)
	UpsertIndicatorResponseCache(context.Context, db.UpsertIndicatorResponseCacheParams) error
}

func PublicHTTPCacheMiddleware(queries PublicHTTPCacheQueries) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			metadata, eligible := publicCacheRequest(r, queries != nil)
			if !eligible {
				w.Header().Set(CacheStatusHeader, "bypass")
				next.ServeHTTP(w, r)
				return
			}

			if entry, ok := loadPublicCacheEntry(r.Context(), queries, metadata); ok {
				w.Header().Set(CacheStatusHeader, "hit")
				w.Header().Set(SLOClassHeader, "interactive")
				writeCachedHTTPResponse(w, entry)
				return
			}

			recorder := &publicHTTPRecorder{header: make(http.Header)}
			next.ServeHTTP(recorder, r)
			storePublicCacheEntry(r.Context(), queries, metadata, recorder)
			w.Header().Set(CacheStatusHeader, "miss")
			writeCachedHTTPResponse(w, recorder.entry())
		})
	}
}

func publicCacheRequest(r *http.Request, storeAvailable bool) (publicCacheRequestMetadata, bool) {
	indicator, cacheable := _publicCacheableHTTPPaths[r.URL.Path]
	if (r.Method != http.MethodGet && r.Method != http.MethodPost) ||
		r.Header.Get("Authorization") != "" || r.Header.Get("Cookie") != "" ||
		!cacheable || !storeAvailable {
		return publicCacheRequestMetadata{}, false
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		return publicCacheRequestMetadata{}, false
	}
	r.Body = io.NopCloser(bytes.NewReader(body))

	requestJSON := canonicalPublicHTTPRequest(r, body)
	requestHash := sha256.Sum256(requestJSON)
	requestHashText := hex.EncodeToString(requestHash[:])
	endpoint := r.URL.Path
	return publicCacheRequestMetadata{
		indicator:     indicator,
		endpoint:      endpoint,
		cacheKey:      _publicCacheKeyVersion + ":" + indicator + ":" + endpoint + ":" + requestHashText,
		requestHash:   requestHashText,
		canonicalJSON: requestJSON,
	}, true
}

func loadPublicCacheEntry(
	ctx context.Context,
	queries PublicHTTPCacheQueries,
	metadata publicCacheRequestMetadata,
) (publicHTTPCacheEntry, bool) {
	const op = "middleware.PublicHTTPCacheMiddleware"

	cached, err := queries.GetIndicatorResponseCache(ctx, metadata.cacheKey)
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			logger.Warn(ctx, "Public HTTP cache lookup failed",
				slog.String("operation", op),
				slog.String("path", metadata.endpoint),
				logger.WithError(err),
			)
		}
		return publicHTTPCacheEntry{}, false
	}

	entry, err := decodeCachedHTTPResponse(cached.Response)
	if err != nil {
		logger.Warn(ctx, "Public HTTP cache decode failed",
			slog.String("operation", op),
			slog.String("path", metadata.endpoint),
			logger.WithError(err),
		)
		return publicHTTPCacheEntry{}, false
	}
	logger.Debug(ctx, "Public HTTP cache hit",
		slog.String("operation", op),
		slog.String("path", metadata.endpoint),
		slog.String("cache_key", metadata.cacheKey),
	)
	entry.header = cacheSafeResponseHeader(entry.header)
	return entry, true
}

func storePublicCacheEntry(
	ctx context.Context,
	queries PublicHTTPCacheQueries,
	metadata publicCacheRequestMetadata,
	recorder *publicHTTPRecorder,
) {
	const op = "middleware.PublicHTTPCacheMiddleware"

	if recorder.statusCode < http.StatusOK || recorder.statusCode >= http.StatusMultipleChoices {
		return
	}
	responseJSON, err := encodeCachedHTTPResponse(recorder.entry())
	if err == nil {
		err = queries.UpsertIndicatorResponseCache(ctx, db.UpsertIndicatorResponseCacheParams{
			CacheKey:    metadata.cacheKey,
			Indicator:   metadata.indicator,
			Endpoint:    metadata.endpoint,
			RequestHash: metadata.requestHash,
			Request:     metadata.canonicalJSON,
			Response:    responseJSON,
			ExpiresAt: pgtype.Timestamptz{
				Time:  time.Now().UTC().Add(_indicatorResponseCacheTTL),
				Valid: true,
			},
		})
		if err != nil {
			logger.Warn(ctx, "Public HTTP cache set failed",
				slog.String("operation", op),
				slog.String("path", metadata.endpoint),
				logger.WithError(err),
			)
		}
	}
	logger.Debug(ctx, "Public HTTP cache set",
		slog.String("operation", op),
		slog.String("path", metadata.endpoint),
		slog.String("cache_key", metadata.cacheKey),
	)
}

func (r *publicHTTPRecorder) entry() publicHTTPCacheEntry {
	return publicHTTPCacheEntry{
		statusCode: r.statusCode,
		header:     cloneHTTPHeader(r.header),
		body:       r.body.Bytes(),
	}
}

func (r *publicHTTPRecorder) Header() http.Header {
	return r.header
}

func (r *publicHTTPRecorder) WriteHeader(statusCode int) {
	if r.statusCode != 0 {
		return
	}
	r.statusCode = statusCode
}

func (r *publicHTTPRecorder) Write(data []byte) (int, error) {
	if r.statusCode == 0 {
		r.statusCode = http.StatusOK
	}
	return r.body.Write(data)
}

func (r *publicHTTPRecorder) Flush() {}

func writeCachedHTTPResponse(w http.ResponseWriter, entry publicHTTPCacheEntry) {
	for key, values := range entry.header {
		if strings.EqualFold(key, "Content-Length") {
			continue
		}
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}
	if entry.statusCode != 0 {
		w.WriteHeader(entry.statusCode)
	}
	_, _ = w.Write(entry.body)
}

func cacheSafeResponseHeader(src http.Header) http.Header {
	dst := make(http.Header, len(src))
	for key, values := range src {
		lowerKey := strings.ToLower(key)
		if _, volatile := _volatileCachedResponseHeaders[lowerKey]; volatile ||
			strings.HasPrefix(lowerKey, "x-b3-") {
			continue
		}
		dst[key] = append([]string(nil), values...)
	}
	return dst
}

func cloneHTTPHeader(src http.Header) http.Header {
	if src == nil {
		return make(http.Header)
	}

	dst := make(http.Header, len(src))
	for key, values := range src {
		dst[key] = append([]string(nil), values...)
	}
	return dst
}

func canonicalPublicHTTPRequest(r *http.Request, body []byte) []byte {
	payload := struct {
		Method                 string              `json:"method"`
		Path                   string              `json:"path"`
		Query                  map[string][]string `json:"query"`
		ContentType            string              `json:"contentType"`
		Accept                 string              `json:"accept"`
		ConnectProtocolVersion string              `json:"connectProtocolVersion"`
		Body                   any                 `json:"body"`
	}{
		Method:                 r.Method,
		Path:                   r.URL.Path,
		Query:                  canonicalQuery(r.URL.Query()),
		ContentType:            r.Header.Get("Content-Type"),
		Accept:                 r.Header.Get("Accept"),
		ConnectProtocolVersion: r.Header.Get("Connect-Protocol-Version"),
		Body:                   canonicalBody(body),
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return body
	}
	return data
}

func canonicalQuery(values url.Values) map[string][]string {
	query := make(map[string][]string, len(values))
	for key, value := range values {
		query[key] = append([]string(nil), value...)
	}
	return query
}

func canonicalBody(body []byte) any {
	if len(body) == 0 {
		return nil
	}
	var decoded any
	if err := json.Unmarshal(body, &decoded); err == nil {
		return decoded
	}
	return base64.StdEncoding.EncodeToString(body)
}

func encodeCachedHTTPResponse(entry publicHTTPCacheEntry) ([]byte, error) {
	return json.Marshal(cachedHTTPResponse{
		StatusCode: entry.statusCode,
		Header:     map[string][]string(cacheSafeResponseHeader(entry.header)),
		Body:       base64.StdEncoding.EncodeToString(entry.body),
	})
}

func decodeCachedHTTPResponse(data []byte) (publicHTTPCacheEntry, error) {
	var cached cachedHTTPResponse
	if err := json.Unmarshal(data, &cached); err != nil {
		return publicHTTPCacheEntry{}, err
	}
	body, err := base64.StdEncoding.DecodeString(cached.Body)
	if err != nil {
		return publicHTTPCacheEntry{}, err
	}
	return publicHTTPCacheEntry{
		statusCode: cached.StatusCode,
		header:     http.Header(cached.Header),
		body:       body,
	}, nil
}
