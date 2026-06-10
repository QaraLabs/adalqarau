package companyindicators

import (
	"context"
	"fmt"
	"strings"

	"google.golang.org/protobuf/types/known/timestamppb"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/company_indicators/v1"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

func (s *Service) ListMyCompanyReports(
	ctx context.Context,
	_ *pb.ListMyCompanyReportsRequest,
) (*pb.ListMyCompanyReportsResponse, error) {
	const op = "company_indicators.Service.ListMyCompanyReports"

	if s.reportCacheRepo == nil || s.reportStorage == nil {
		return &pb.ListMyCompanyReportsResponse{}, nil
	}

	info, err := context_info.GetContextInfo(ctx)
	if err != nil || strings.TrimSpace(info.Username) == "" {
		return nil, human_error.Unauthorized(err, "Пользователь не авторизован")
	}

	rows, err := s.reportCacheRepo.ListUserReports(ctx, info.Username)
	if err != nil {
		return nil, human_error.Internal(
			fmt.Errorf("%s: %w", op, err),
			"Не удалось получить список отчетов",
		)
	}

	reports := make([]*pb.MyCompanyReport, 0, len(rows))
	for _, row := range rows {
		url, urlErr := s.reportStorage.GetPermanentFileURL(row.Bucket, row.ObjectKey)
		if urlErr != nil {
			logger.Warn(
				ctx,
				"Failed to generate URL for user report",
				logger.WithError(urlErr),
				logger.WithSafeString("bin", row.BIN),
				logger.WithOperation(op),
			)

			continue
		}

		reports = append(reports, &pb.MyCompanyReport{
			Id:              row.ID,
			Bin:             row.BIN,
			ReportDate:      timestamppb.New(row.ReportDate),
			IndicatorsScope: row.IndicatorsScope,
			Url:             appendCreatedAtUnix(url, row.CreatedAt),
			CreatedAt:       timestamppb.New(row.CreatedAt),
		})
	}

	return &pb.ListMyCompanyReportsResponse{Reports: reports}, nil
}
