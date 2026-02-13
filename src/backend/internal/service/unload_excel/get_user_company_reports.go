package unload_excel

import (
	"context"

	pbcompany "github.com/DACA-Project/daca/src/backend/internal/pb/company_indicators/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (s *Service) GetUserCompanyReports(
	ctx context.Context,
	login string,
) ([]*pbcompany.MyCompanyReport, error) {
	if s.companyReportRepo == nil || s.companyReportStorage == nil {
		return nil, nil
	}

	rows, err := s.companyReportRepo.ListUserReports(ctx, login)
	if err != nil {
		return nil, err
	}

	reports := make([]*pbcompany.MyCompanyReport, 0, len(rows))
	for _, row := range rows {
		url, urlErr := s.companyReportStorage.GetPermanentFileURL(row.Bucket, row.ObjectKey)
		if urlErr != nil {
			continue
		}

		reports = append(reports, &pbcompany.MyCompanyReport{
			Id:              row.ID,
			Bin:             row.BIN,
			ReportDate:      timestamppb.New(row.ReportDate),
			IndicatorsScope: row.IndicatorsScope,
			Url:             url,
			CreatedAt:       timestamppb.New(row.CreatedAt),
		})
	}

	return reports, nil
}
