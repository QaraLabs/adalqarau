package middleware

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"

	authservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

func AuthInterceptor(
	validateTokenFunc func(ctx context.Context, token string) (bool, auth.User, int64, error),
) grpc.UnaryServerInterceptor {
	const op = "AuthInterceptor"

	publicMethods := map[string]bool{
		"/auth.v1.AuthService/Login":         true,
		"/auth.v1.AuthService/RefreshToken":  true,
		"/auth.v1.AuthService/Register":      false,
		"/auth.v1.AuthService/ValidateToken": true,
	}

	optionalAuthMethods := map[string]bool{
		"/accelerated_payments.v1.AcceleratedPaymentsService/GetAcceleratedPayments":                       true,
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

	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		if publicMethods[info.FullMethod] {
			return handler(ctx, req)
		}

		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			if optionalAuthMethods[info.FullMethod] {
				return handler(handlers.MarkPublicRequest(ctx), req)
			}
			return nil, human_error.Unauthorized(
				fmt.Errorf("%s: missing metadata", op),
				"Отсутствует авторизация",
			)
		}

		authHeader, ok := md["authorization"]
		if !ok || len(authHeader) == 0 {
			if optionalAuthMethods[info.FullMethod] {
				return handler(handlers.MarkPublicRequest(ctx), req)
			}
			return nil, human_error.Unauthorized(
				fmt.Errorf("%s: missing authorization header", op),
				"Отсутствует токен авторизации",
			)
		}

		token := strings.TrimPrefix(authHeader[0], "Bearer ")
		if token == authHeader[0] {
			return nil, human_error.Unauthorized(
				fmt.Errorf("%s: invalid authorization format", op),
				"Неверный формат авторизации",
			)
		}

		valid, user, _, err := validateTokenFunc(ctx, token)
		if err != nil || !valid || user.Username == "" {
			return nil, human_error.Unauthorized(
				fmt.Errorf("%s: %w", op, err),
				"Неверный или истекший токен",
			)
		}

		newCtx := context.WithValue(ctx, context_info.UserIDContextKey, user.ID)
		newCtx = context.WithValue(newCtx, context_info.UsernameContextKey, user.Username)
		newCtx = context.WithValue(newCtx, context_info.RegionsContextKey, user.Regions)
		newCtx = context.WithValue(newCtx, context_info.NameContextKey, user.Name)
		newCtx = context.WithValue(newCtx, context_info.RolesContextKey, user.Roles)

		return handler(newCtx, req)
	}
}

func AuthHTTPInterceptor(next http.Handler, authSvc *authservice.Service) http.Handler {
	const op = "AuthHTTPInterceptor"

	publicRoutes := map[string]bool{
		"/v1/auth/login":    true,
		"/v1/auth/refresh":  true,
		"/v1/auth/register": false,
		"/v1/auth/validate": true,
		"/short_hash":       true,
	}

	optionalAuthRoutes := map[string]bool{
		"/v1/accelerated_payments":                        true,
		"/v1/accelerated_payments/fakt_trade_methods":     true,
		"/v1/accelerated_payments/years":                  true,
		"/v1/anomalous_prices":                            true,
		"/v1/anomalous_prices/years":                      true,
		"/v1/contract_fragmentation":                      true,
		"/v1/contract_fragmentation/fakt_trade_methods":   true,
		"/v1/contract_fragmentation/years":                true,
		"/v1/contract_sum_increase":                       true,
		"/v1/contract_sum_increase/fakt_trade_methods":    true,
		"/v1/contract_sum_increase/years":                 true,
		"/v1/joint_bidders":                               true,
		"/v1/joint_bidders/years":                         true,
		"/v1/minimal_dumping":                             true,
		"/v1/minimal_dumping/fakt_trade_methods":          true,
		"/v1/minimal_dumping/years":                       true,
		"/v1/partnership_intensity":                       true,
		"/v1/super_dumping":                               true,
		"/v1/super_dumping/fakt_trade_methods":            true,
		"/v1/super_dumping/years":                         true,
		"/v1/visualization/market-stats":                  true,
		"/v1/visualization/tender-competition":            true,
		"/v1/visualization/indicators-by-region":          true,
		"/v1/visualization/indicators-by-year":            true,
		"/v1/visualization/regional-trends":               true,
		"/v1/visualization/procurement-by-trade-method":   true,
		"/v1/visualization/indicator-status-distribution": true,
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if publicRoutes[r.URL.Path] {
			next.ServeHTTP(w, r)
			return
		}

		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			if optionalAuthRoutes[r.URL.Path] {
				next.ServeHTTP(w, r.WithContext(handlers.MarkPublicRequest(r.Context())))
				return
			}
			human_error.SetHTTPError(
				w,
				human_error.Unauthorized(
					fmt.Errorf("%s: missing authorization header", op),
					"Отсутствует токен авторизации",
				),
			)
			return
		}

		if !strings.HasPrefix(authHeader, "Bearer ") {
			human_error.SetHTTPError(
				w,
				human_error.Unauthorized(
					fmt.Errorf("%s: invalid authorization format", op),
					"Неверный формат авторизации",
				),
			)
			return
		}

		token := strings.TrimPrefix(authHeader, "Bearer ")

		valid, user, _, err := authSvc.ValidateToken(r.Context(), token)
		if err != nil || !valid || user.Username == "" {
			human_error.SetHTTPError(
				w,
				human_error.Unauthorized(
					fmt.Errorf("%s: %w", op, err),
					"Неверный или истекший токен",
				),
			)
			return
		}

		logger.Infof(
			r.Context(),
			"[AUTH] Authenticated user: %s (ID: %d), roles: %v",
			user.Username,
			user.ID,
			user.Roles.Strings())

		// Add user info to the context
		ctx := context.WithValue(r.Context(), context_info.UserIDContextKey, user.ID)
		ctx = context.WithValue(ctx, context_info.UsernameContextKey, user.Username)
		ctx = context.WithValue(ctx, context_info.RegionsContextKey, user.Regions)
		ctx = context.WithValue(ctx, context_info.NameContextKey, user.Name)
		ctx = context.WithValue(ctx, context_info.RolesContextKey, user.Roles)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
