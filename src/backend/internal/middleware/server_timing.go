package middleware

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"connectrpc.com/connect"
	"github.com/felixge/httpsnoop"
)

const (
	ServerTimingHeader = "Server-Timing"
	SLOClassHeader     = "X-AdalQarau-SLO-Class"
	CacheStatusHeader  = "X-AdalQarau-Cache"
)

type RPCSLOClassifier func(procedure string) (string, bool)
type HTTPSLOClassifier func(path string) (string, bool)

func ServerTimingConnectInterceptor(classify RPCSLOClassifier) connect.UnaryInterceptorFunc {
	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			startedAt := time.Now()
			class, classified := classify(req.Spec().Procedure)
			if !classified {
				connectErr := connect.NewError(
					connect.CodeInternal,
					fmt.Errorf("unclassified RPC procedure %q", req.Spec().Procedure),
				)
				setConnectTimingMetadata(connectErr, time.Since(startedAt), "unclassified")
				return nil, connectErr
			}

			resp, err := next(ctx, req)
			duration := time.Since(startedAt)
			value := serverTimingValue(duration, class)

			if resp != nil && err == nil {
				resp.Header().Set(ServerTimingHeader, value)
				resp.Header().Set(SLOClassHeader, class)
				return resp, nil
			}

			var connectErr *connect.Error
			if errors.As(err, &connectErr) {
				setConnectTimingMetadata(connectErr, duration, class)
			}
			return resp, err
		}
	}
}

func ServerTimingHTTPMiddleware(classify HTTPSLOClassifier) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			startedAt := time.Now()
			wroteHeader := false
			setTiming := func() {
				if wroteHeader {
					return
				}
				wroteHeader = true
				class := w.Header().Get(SLOClassHeader)
				if class == "" && classify != nil {
					if httpClass, ok := classify(r.URL.Path); ok {
						class = httpClass
						w.Header().Set(SLOClassHeader, class)
					}
				}
				description := class
				if cacheStatus := w.Header().Get(CacheStatusHeader); cacheStatus != "" {
					if description != "" {
						description += ","
					}
					description += "cache_" + cacheStatus
				}
				w.Header().Add(
					ServerTimingHeader,
					httpServerTimingValue(time.Since(startedAt), description),
				)
			}

			wrapped := httpsnoop.Wrap(w, httpsnoop.Hooks{
				WriteHeader: func(nextWriteHeader httpsnoop.WriteHeaderFunc) httpsnoop.WriteHeaderFunc {
					return func(statusCode int) {
						setTiming()
						nextWriteHeader(statusCode)
					}
				},
				Write: func(nextWrite httpsnoop.WriteFunc) httpsnoop.WriteFunc {
					return func(body []byte) (int, error) {
						setTiming()
						return nextWrite(body)
					}
				},
				Flush: func(nextFlush httpsnoop.FlushFunc) httpsnoop.FlushFunc {
					return func() {
						setTiming()
						nextFlush()
					}
				},
			})
			next.ServeHTTP(wrapped, r)
			setTiming()
		})
	}
}

func setConnectTimingMetadata(connectErr *connect.Error, duration time.Duration, class string) {
	connectErr.Meta().Set(ServerTimingHeader, serverTimingValue(duration, class))
	connectErr.Meta().Set(SLOClassHeader, class)
}

func serverTimingValue(duration time.Duration, class string) string {
	durationMillis := float64(duration.Microseconds()) / 1000
	return "app;dur=" + strconv.FormatFloat(durationMillis, 'f', 3, 64) +
		`;desc="` + class + `"`
}

func httpServerTimingValue(duration time.Duration, description string) string {
	durationMillis := float64(duration.Microseconds()) / 1000
	value := "http;dur=" + strconv.FormatFloat(durationMillis, 'f', 3, 64)
	if description == "" {
		return value
	}
	return value + `;desc="` + description + `"`
}
