package unloadexcel

import (
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	indicators "github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1"
	shared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/unload_excel/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func sortCriteriaFromProto(criteria *shared.SortCriteria) (*export.SortCriteria, error) {
	if criteria == nil {
		return nil, nil
	}
	if criteria.GetSortField() == "" {
		return nil, fmt.Errorf("sort field cannot be empty")
	}
	return &export.SortCriteria{
		SortField: criteria.GetSortField(),
		SortOrder: export.SortOrder(criteria.GetSortOrder()),
		Indicator: export.SortIndicator(criteria.GetIndicator()),
	}, nil
}

func sortCriteriaToProto(criteria *export.SortCriteria) *shared.SortCriteria {
	if criteria == nil {
		return nil
	}
	return &shared.SortCriteria{
		SortField: criteria.SortField,
		SortOrder: shared.SortOrder(criteria.SortOrder),
		Indicator: shared.SortIndicator(criteria.Indicator),
	}
}

func requestToProto(filter export.GetIndicatorFilter) *pb.Request {
	regions := make([]shared.Region, 0, len(filter.Regions))
	for _, value := range filter.Regions {
		regions = append(regions, shared.Region(value))
	}
	years := append([]int32(nil), filter.Years...)
	if len(years) == 0 && filter.Year > 0 {
		years = []int32{filter.Year}
	}
	tradeMethods := append([]string(nil), filter.TradeMethods...)
	if len(tradeMethods) == 0 && filter.FaktTradeMethod != "" {
		tradeMethods = []string{filter.FaktTradeMethod}
	}
	var suspiciousUpdatedFrom, suspiciousUpdatedThrough *string
	if filter.SuspiciousFromDate != nil {
		date := filter.SuspiciousFromDate.Format(time.DateOnly)
		suspiciousUpdatedFrom = &date
	}
	if filter.SuspiciousToDate != nil {
		// Stored upper bounds are exclusive; subtract a calendar day in the
		// persisted local offset before returning the inclusive API date.
		date := filter.SuspiciousToDate.AddDate(0, 0, -1).Format(time.DateOnly)
		suspiciousUpdatedThrough = &date
	}
	return &pb.Request{
		IsFetchAll: filter.IsFetchAll,
		Sort:       sortCriteriaToProto(filter.Sort),
		Pagination: &shared.PaginationRequest{Page: filter.Page, Limit: filter.Limit},
		CommonFilters: &shared.CommonFilters{
			Years: years, Months: append([]int32(nil), filter.Months...), Regions: regions, TradeMethods: tradeMethods,
			Search: &shared.SearchFilter{
				Customer: filter.SearchText.Customer, CustomerBin: filter.SearchText.CustomerBIN,
				Supplier: filter.SearchText.Supplier, SupplierBin: filter.SearchText.SupplierBIN,
				Id: filter.SearchText.ID, ContractId: filter.SearchText.ContractID, TenderId: filter.SearchText.TenderID,
			},
		},
		ExactId:                  filter.ExactID,
		TruCode:                  filter.TruCode,
		ParticipantCount:         filter.ParticipantCount,
		ParticipantBins:          append([]string(nil), filter.FilterBINs...),
		MinimumJointTenderCount:  filter.MinimumJointTenderCount,
		DeviationType:            indicators.DeviationType(filter.DeviationType),
		MinDeviation:             filter.MinDeviation,
		MaxDeviation:             filter.MaxDeviation,
		MinRiskScore:             filter.MinRiskScore,
		MaxRiskScore:             filter.MaxRiskScore,
		SuspiciousUpdatedFrom:    suspiciousUpdatedFrom,
		SuspiciousUpdatedThrough: suspiciousUpdatedThrough,
		SuspiciousContractStatusIds: append(
			[]int64(nil), filter.SuspiciousStatusIDs...,
		),
	}
}

func unloadToProto(unload export.Unload, now time.Time) *pb.UnloadInfo {
	result := &pb.UnloadInfo{
		UnloadId:          unload.ID,
		Author:            unload.Author,
		Request:           requestToProto(unload.Request),
		Status:            pb.UnloadStatus(unload.Status),
		CreatedAt:         timestamppb.New(unload.CreatedAt),
		UpdatedAt:         timestamppb.New(unload.UpdatedAt),
		Indicator:         pb.Indicator(unload.Indicator),
		DownloadAvailable: unload.OutputKey != "" && unload.OutputExpiresAt != nil && unload.OutputExpiresAt.After(now),
	}
	if unload.OutputExpiresAt != nil {
		result.ExpiresAt = timestamppb.New(*unload.OutputExpiresAt)
	}
	return result
}
