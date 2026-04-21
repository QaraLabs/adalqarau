package middleware

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

const publicHTTPCacheTTL = 12 * time.Hour

var publicCacheableHTTPPaths = map[string]bool{
	"/v1/accelerated_payments":                                                   true,
	"/v1/accelerated_payments/fakt_trade_methods":                                true,
	"/v1/accelerated_payments/years":                                             true,
	"/v1/anomalous_prices":                                                       true,
	"/v1/anomalous_prices/years":                                                 true,
	"/v1/contract_fragmentation":                                                 true,
	"/v1/contract_fragmentation/fakt_trade_methods":                              true,
	"/v1/contract_fragmentation/years":                                           true,
	"/v1/contract_sum_increase":                                                  true,
	"/v1/contract_sum_increase/fakt_trade_methods":                               true,
	"/v1/contract_sum_increase/years":                                            true,
	"/v1/joint_bidders":                                                          true,
	"/v1/joint_bidders/years":                                                    true,
	"/v1/minimal_dumping":                                                        true,
	"/v1/minimal_dumping/fakt_trade_methods":                                     true,
	"/v1/minimal_dumping/years":                                                  true,
	"/v1/partnership_intensity":                                                  true,
	"/v1/super_dumping":                                                          true,
	"/v1/super_dumping/fakt_trade_methods":                                       true,
	"/v1/super_dumping/years":                                                    true,
	"/v1/visualization/market-stats":                                             true,
	"/v1/visualization/tender-competition":                                       true,
	"/v1/visualization/indicators-by-region":                                     true,
	"/v1/visualization/indicators-by-year":                                       true,
	"/v1/visualization/regional-trends":                                          true,
	"/v1/visualization/procurement-by-trade-method":                              true,
	"/v1/visualization/indicator-status-distribution":                            true,
	"/accelerated_payments.v1.AcceleratedPaymentsService/GetAcceleratedPayments": true,
	"/accelerated_payments.v1.AcceleratedPaymentsService/GetAcceleratedPaymentsFaktTradeMethods":       true,
	"/accelerated_payments.v1.AcceleratedPaymentsService/GetAcceleratedPaymentsYears":                  true,
	"/anomalous_prices.v1.AnomalousPricesService/GetAnomalousPrices":                                   true,
	"/anomalous_prices.v1.AnomalousPricesService/GetAnomalousPricesYears":                              true,
	"/contract_fragmentation.v1.ContractFragmentationService/GetContractFragmentations":                true,
	"/contract_fragmentation.v1.ContractFragmentationService/GetContractFragmentationFaktTradeMethods": true,
	"/contract_fragmentation.v1.ContractFragmentationService/GetContractFragmentationYears":            true,
	"/contract_sum_increase.v1.ContractSumIncreaseService/GetContractSumIncreases":                     true,
	"/contract_sum_increase.v1.ContractSumIncreaseService/GetContractSumIncreaseFaktTradeMethods":      true,
	"/contract_sum_increase.v1.ContractSumIncreaseService/GetContractSumIncreaseYears":                 true,
	"/joint_bidders.v1.JointBiddersService/GetJointBidders":                                            true,
	"/joint_bidders.v1.JointBiddersService/GetAvailableYears":                                          true,
	"/minimal_dumping.v1.MinimalDumpingService/GetMinimalDumpingContracts":                             true,
	"/minimal_dumping.v1.MinimalDumpingService/GetMinimalDumpingFaktTradeMethods":                      true,
	"/minimal_dumping.v1.MinimalDumpingService/GetMinimalDumpingYears":                                 true,
	"/partnership_intensity.v1.PartnershipIntensityService/GetPartnershipIntensities":                  true,
	"/super_dumping.v1.SuperDumpingService/GetSuperDumpingContracts":                                   true,
	"/super_dumping.v1.SuperDumpingService/GetSuperDumpingFaktTradeMethods":                            true,
	"/super_dumping.v1.SuperDumpingService/GetSuperDumpingYears":                                       true,
	"/visualization.v1.VisualizationService/GetMarketStats":                                            true,
	"/visualization.v1.VisualizationService/GetTenderCompetition":                                      true,
	"/visualization.v1.VisualizationService/GetIndicatorsByRegion":                                     true,
	"/visualization.v1.VisualizationService/GetIndicatorsByYear":                                       true,
	"/visualization.v1.VisualizationService/GetRegionalTrends":                                         true,
	"/visualization.v1.VisualizationService/GetProcurementByTradeMethod":                               true,
	"/visualization.v1.VisualizationService/GetIndicatorStatusDistribution":                            true,
}

type publicHTTPCacheEntry struct {
	statusCode int
	header     http.Header
	body       []byte
	expiresAt  time.Time
}

type publicHTTPCache struct {
	mu    sync.RWMutex
	items map[string]publicHTTPCacheEntry
}

type publicHTTPRecorder struct {
	header     http.Header
	body       bytes.Buffer
	statusCode int
}

func newPublicHTTPCache() *publicHTTPCache {
	return &publicHTTPCache{items: make(map[string]publicHTTPCacheEntry)}
}

func (c *publicHTTPCache) get(key string) (publicHTTPCacheEntry, bool) {
	now := time.Now()

	c.mu.RLock()
	entry, ok := c.items[key]
	c.mu.RUnlock()
	if !ok {
		return publicHTTPCacheEntry{}, false
	}

	if now.After(entry.expiresAt) {
		c.mu.Lock()
		delete(c.items, key)
		c.mu.Unlock()
		return publicHTTPCacheEntry{}, false
	}

	entry.body = bytes.Clone(entry.body)
	entry.header = cloneHTTPHeader(entry.header)
	return entry, true
}

func (c *publicHTTPCache) set(key string, entry publicHTTPCacheEntry) {
	entry.body = bytes.Clone(entry.body)
	entry.header = cloneHTTPHeader(entry.header)
	entry.expiresAt = time.Now().Add(publicHTTPCacheTTL)

	c.mu.Lock()
	c.items[key] = entry
	c.mu.Unlock()
}

func PublicHTTPCacheMiddleware() func(http.Handler) http.Handler {
	cache := newPublicHTTPCache()

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if (r.Method != http.MethodGet && r.Method != http.MethodPost) ||
				r.Header.Get("Authorization") != "" ||
				!publicCacheableHTTPPaths[r.URL.Path] {
				next.ServeHTTP(w, r)
				return
			}

			bodyBytes, err := io.ReadAll(r.Body)
			if err != nil {
				next.ServeHTTP(w, r)
				return
			}
			r.Body = io.NopCloser(bytes.NewReader(bodyBytes))

			cacheKey := buildPublicHTTPCacheKey(r, bodyBytes)
			if entry, found := cache.get(cacheKey); found {
				logger.Debug(r.Context(), "Public HTTP cache hit",
					logger.WithString("path", r.URL.Path),
					logger.WithString("cache_key", cacheKey),
				)
				writeCachedHTTPResponse(w, entry)
				return
			}

			recorder := &publicHTTPRecorder{header: make(http.Header)}
			next.ServeHTTP(recorder, r)

			if recorder.statusCode >= http.StatusOK && recorder.statusCode < http.StatusMultipleChoices {
				cache.set(cacheKey, publicHTTPCacheEntry{
					statusCode: recorder.statusCode,
					header:     recorder.header,
					body:       recorder.body.Bytes(),
				})
				logger.Debug(r.Context(), "Public HTTP cache set",
					logger.WithString("path", r.URL.Path),
					logger.WithString("cache_key", cacheKey),
				)
			}

			writeCachedHTTPResponse(w, publicHTTPCacheEntry{
				statusCode: recorder.statusCode,
				header:     recorder.header,
				body:       recorder.body.Bytes(),
			})
		})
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

func buildPublicHTTPCacheKey(r *http.Request, body []byte) string {
	hash := sha256.New()
	hash.Write([]byte(r.Method))
	hash.Write([]byte("\n"))
	hash.Write([]byte(r.URL.Path))
	hash.Write([]byte("\n"))
	hash.Write([]byte(r.URL.RawQuery))
	hash.Write([]byte("\n"))
	hash.Write([]byte(r.Header.Get("Content-Type")))
	hash.Write([]byte("\n"))
	hash.Write([]byte(r.Header.Get("Accept")))
	hash.Write([]byte("\n"))
	hash.Write([]byte(r.Header.Get("Connect-Protocol-Version")))
	hash.Write([]byte("\n"))
	hash.Write(body)
	return "public-http:" + hex.EncodeToString(hash.Sum(nil))
}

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
