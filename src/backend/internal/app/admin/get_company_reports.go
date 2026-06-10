package admin

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/admin/v1"
	sharedpb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/admin"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

func (impl *Implementation) GetCompanyReports(
	ctx context.Context,
	req *connect.Request[pb.GetCompanyReportsRequest],
) (*connect.Response[pb.GetCompanyReportsResponse], error) {
	const op = "admin.Implementation.GetCompanyReports"

	filter := admin.CompanyReportsFilter{
		Bin: req.Msg.GetBin(),
	}
	if req.Msg.GetPagination() != nil {
		filter.Page = req.Msg.GetPagination().GetPage()
		filter.Limit = req.Msg.GetPagination().GetLimit()
	}
	isDeletedField := req.Msg.ProtoReflect().Descriptor().Fields().ByName("is_deleted")
	if isDeletedField != nil && req.Msg.ProtoReflect().Has(isDeletedField) {
		value := req.Msg.GetIsDeleted()
		filter.IsDeleted = &value
	}

	result, err := impl.svc.GetCompanyReports(ctx, filter)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить список отчетов",
			human_error.Internal,
		)
	}

	reports := make([]*pb.CompanyReport, len(result.Reports))
	for idx, report := range result.Reports {
		reports[idx] = &pb.CompanyReport{
			Id:              report.ID,
			Bin:             report.Bin,
			ReportDate:      report.ReportDate.Format("2006-01-02"),
			RegionsScope:    report.RegionsScope,
			IndicatorsScope: report.IndicatorsScope,
			Bucket:          report.Bucket,
			ObjectKey:       report.ObjectKey,
			CreatedBy:       report.CreatedBy,
			CreatedAt:       report.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedAt:       report.UpdatedAt.Format("2006-01-02 15:04:05"),
			IsDeleted:       report.IsDeleted,
		}
	}

	return connect.NewResponse(&pb.GetCompanyReportsResponse{
		Reports: reports,
		Page: &sharedpb.PageDescriptor{
			CurrentPage:  result.CurrentPage,
			TotalPages:   result.TotalPages,
			TotalCount:   int32(result.TotalCount),
			CurrentLimit: result.CurrentLimit,
		},
	}), nil
}
