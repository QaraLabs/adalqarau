package jointbidders

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/samber/lo"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/sqlcutil"
)

const (
	participantCountDefault = 2
	participantCountTriple  = 3
)

func (r *Repository) List(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]analysis.FrequentCobidder, int64, error) {
	return r.getFrequentCobidders(ctx, filter)
}

func (r *Repository) ListExportBatch(
	ctx context.Context,
	filter export.GetIndicatorFilter,
	afterID int64,
	limit int32,
) ([]analysis.FrequentCobidder, error) {
	participantCount := filter.ParticipantCount
	if participantCount == 0 {
		participantCount = participantCountDefault
	}
	if participantCount == participantCountTriple {
		params := buildJointBiddersTriplesParams(filter)
		rows, err := r.queries.ListJointBiddersTriplesExportBatch(ctx, db.ListJointBiddersTriplesExportBatchParams{
			AfterID: afterID, Status: params.Status, IncludeHidden: params.IncludeHidden,
			RegionIds: params.RegionIds, Year: params.Year, CustomerSearch: params.CustomerSearch,
			SupplierSearch: params.SupplierSearch, IDSearchID: params.IDSearchID,
			IDSearchText: params.IDSearchText, LimitCount: limit,
		})
		if err != nil {
			return nil, fmt.Errorf("list joint bidder triples export batch: %w", err)
		}
		items := make([]analysis.FrequentCobidder, 0, len(rows))
		for _, row := range rows {
			items = append(items, mapJointBiddersTriples([]db.GetJointBiddersTriplesRow{db.GetJointBiddersTriplesRow(row)})[0])
		}
		return items, nil
	}
	params := buildJointBiddersPairsParams(filter)
	rows, err := r.queries.ListJointBiddersPairsExportBatch(ctx, db.ListJointBiddersPairsExportBatchParams{
		AfterID: afterID, Status: params.Status, IncludeHidden: params.IncludeHidden,
		RegionIds: params.RegionIds, Year: params.Year, FilterBinsCount: params.FilterBinsCount,
		FilterBins: params.FilterBins, CustomerSearch: params.CustomerSearch,
		SupplierSearch: params.SupplierSearch, IDSearchID: params.IDSearchID,
		IDSearchText: params.IDSearchText, LimitCount: limit,
	})
	if err != nil {
		return nil, fmt.Errorf("list joint bidder pairs export batch: %w", err)
	}
	items := make([]analysis.FrequentCobidder, 0, len(rows))
	for _, row := range rows {
		items = append(items, mapJointBiddersPairs([]db.GetJointBiddersPairsRow{db.GetJointBiddersPairsRow(row)})[0])
	}
	return items, nil
}

// GetAvailableYears returns the list of years with available data.
func (r *Repository) GetAvailableYears(ctx context.Context) ([]int32, error) {
	const op = "joint_bidders.Service.GetAvailableYears"

	years, err := r.queries.ListJointBiddersYears(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return years, nil
}

func (r *Repository) GetLastUpdatedAt(ctx context.Context) (*time.Time, error) {
	const op = "joint_bidders.Service.GetLastUpdatedAt"

	analyticsUpdatedAt, err := r.queries.GetIndicatorAnalyticsLastUpdatedAt(ctx, "JOINT_BIDDERS")
	if err != nil {
		return nil, fmt.Errorf("%s: analytics last updated: %w", op, err)
	}
	if value := sqlcutil.TimestamptzPtr(analyticsUpdatedAt); value != nil {
		return value, nil
	}

	lastUpdatedAt, err := r.queries.GetJointBiddersLastUpdatedAt(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return sqlcutil.TimestamptzPtr(lastUpdatedAt), nil
}

func (r *Repository) getFrequentCobidders(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]analysis.FrequentCobidder, int64, error) {
	participantCount := filter.ParticipantCount
	if participantCount == 0 {
		participantCount = participantCountDefault
	}

	if participantCount == participantCountTriple {
		return r.getFrequentCobiddersTriples(ctx, filter)
	}

	return r.getFrequentCobiddersPairs(ctx, filter)
}

func (r *Repository) getFrequentCobiddersPairs(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]analysis.FrequentCobidder, int64, error) {
	const op = "joint_bidders.Service.getFrequentCobiddersPairs"

	params := buildJointBiddersPairsParams(filter)
	if filter.IsFetchAll {
		rows, err := r.queries.GetJointBiddersPairsAll(ctx, db.GetJointBiddersPairsAllParams{
			Status:          params.Status,
			IncludeHidden:   params.IncludeHidden,
			RegionIds:       params.RegionIds,
			Year:            params.Year,
			FilterBinsCount: params.FilterBinsCount,
			FilterBins:      params.FilterBins,
			CustomerSearch:  params.CustomerSearch,
			SupplierSearch:  params.SupplierSearch,
			IDSearchID:      params.IDSearchID,
			IDSearchText:    params.IDSearchText,
		})
		if err != nil {
			return nil, 0, fmt.Errorf("%s: list pairs: %w", op, err)
		}

		count, err := r.countJointBiddersPairs(ctx, params, op)
		if err != nil {
			return nil, 0, err
		}

		return mapJointBiddersPairsAll(rows), count, nil
	}

	rows, err := r.queries.GetJointBiddersPairs(ctx, params)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: list pairs: %w", op, err)
	}

	count, err := r.countJointBiddersPairs(ctx, params, op)
	if err != nil {
		return nil, 0, err
	}

	return mapJointBiddersPairs(rows), count, nil
}

func (r *Repository) countJointBiddersPairs(
	ctx context.Context,
	params db.GetJointBiddersPairsParams,
	op string,
) (int64, error) {
	count, err := r.queries.CountJointBiddersPairs(ctx, db.CountJointBiddersPairsParams{
		Status:          params.Status,
		IncludeHidden:   params.IncludeHidden,
		RegionIds:       params.RegionIds,
		Year:            params.Year,
		FilterBinsCount: params.FilterBinsCount,
		FilterBins:      params.FilterBins,
		CustomerSearch:  params.CustomerSearch,
		SupplierSearch:  params.SupplierSearch,
		IDSearchID:      params.IDSearchID,
		IDSearchText:    params.IDSearchText,
	})
	if err != nil {
		return 0, fmt.Errorf("%s: count pairs: %w", op, err)
	}

	return count, nil
}

func (r *Repository) getFrequentCobiddersTriples(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]analysis.FrequentCobidder, int64, error) {
	const op = "joint_bidders.Service.getFrequentCobiddersTriples"

	params := buildJointBiddersTriplesParams(filter)
	if filter.IsFetchAll {
		rows, err := r.queries.GetJointBiddersTriplesAll(ctx, db.GetJointBiddersTriplesAllParams{
			Status:         params.Status,
			IncludeHidden:  params.IncludeHidden,
			RegionIds:      params.RegionIds,
			Year:           params.Year,
			CustomerSearch: params.CustomerSearch,
			SupplierSearch: params.SupplierSearch,
			IDSearchID:     params.IDSearchID,
			IDSearchText:   params.IDSearchText,
		})
		if err != nil {
			return nil, 0, fmt.Errorf("%s: list triples: %w", op, err)
		}

		count, err := r.countJointBiddersTriples(ctx, params, op)
		if err != nil {
			return nil, 0, err
		}

		return mapJointBiddersTriplesAll(rows), count, nil
	}

	rows, err := r.queries.GetJointBiddersTriples(ctx, params)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: list triples: %w", op, err)
	}

	count, err := r.countJointBiddersTriples(ctx, params, op)
	if err != nil {
		return nil, 0, err
	}

	return mapJointBiddersTriples(rows), count, nil
}

func (r *Repository) countJointBiddersTriples(
	ctx context.Context,
	params db.GetJointBiddersTriplesParams,
	op string,
) (int64, error) {
	count, err := r.queries.CountJointBiddersTriples(ctx, db.CountJointBiddersTriplesParams{
		Status:         params.Status,
		IncludeHidden:  params.IncludeHidden,
		RegionIds:      params.RegionIds,
		Year:           params.Year,
		CustomerSearch: params.CustomerSearch,
		SupplierSearch: params.SupplierSearch,
		IDSearchID:     params.IDSearchID,
		IDSearchText:   params.IDSearchText,
	})
	if err != nil {
		return 0, fmt.Errorf("%s: count triples: %w", op, err)
	}

	return count, nil
}

func buildJointBiddersPairsParams(filter export.GetIndicatorFilter) db.GetJointBiddersPairsParams {
	sortField, sortAsc := selectJointBiddersSort(filter.SortCriteria)
	idSearchID, idSearchText := parseIDSearch(filter.SearchText.ID)

	return db.GetJointBiddersPairsParams{
		Status:          lo.EmptyableToPtr(filter.Status),
		IncludeHidden:   filter.Hidden,
		RegionIds:       filter.Regions.ToInt32s(),
		Year:            filter.Year,
		FilterBinsCount: int32(len(filter.FilterBINs)),
		FilterBins:      filter.FilterBINs,
		CustomerSearch:  lo.EmptyableToPtr(filter.SearchText.Customer),
		SupplierSearch:  lo.EmptyableToPtr(filter.SearchText.Supplier),
		IDSearchID:      idSearchID,
		IDSearchText:    idSearchText,
		SortField:       sortField,
		SortAsc:         sortAsc,
		LimitCount:      filter.Limit,
		OffsetCount:     filter.Offset,
	}
}

func buildJointBiddersTriplesParams(
	filter export.GetIndicatorFilter,
) db.GetJointBiddersTriplesParams {
	sortField, sortAsc := selectJointBiddersSort(filter.SortCriteria)
	idSearchID, idSearchText := parseIDSearch(filter.SearchText.ID)

	return db.GetJointBiddersTriplesParams{
		Status:         lo.EmptyableToPtr(filter.Status),
		IncludeHidden:  filter.Hidden,
		RegionIds:      filter.Regions.ToInt32s(),
		Year:           filter.Year,
		CustomerSearch: lo.EmptyableToPtr(filter.SearchText.Customer),
		SupplierSearch: lo.EmptyableToPtr(filter.SearchText.Supplier),
		IDSearchID:     idSearchID,
		IDSearchText:   idSearchText,
		SortField:      sortField,
		SortAsc:        sortAsc,
		LimitCount:     filter.Limit,
		OffsetCount:    filter.Offset,
	}
}

func selectJointBiddersSort(criteria []string) (*string, *bool) {
	return sqlcutil.SelectSort(criteria, map[string]string{
		"id":                       "id",
		"joint_tender_count":       "joint_tender_count",
		"participant_1_total":      "participant_1_total",
		"participant_2_total":      "participant_2_total",
		"participant_3_total":      "participant_3_total",
		"participant_1_percentage": "participant_1_percentage",
		"participant_2_percentage": "participant_2_percentage",
		"participant_3_percentage": "participant_3_percentage",
		"max_percentage":           "max_percentage",
		"region_id":                "region_id",
		"year":                     "year",
		"status":                   "status",
	})
}

func parseIDSearch(search string) (*int64, *string) {
	search = strings.TrimSpace(search)
	if search == "" {
		return nil, nil
	}

	if id, err := strconv.ParseInt(search, 10, 64); err == nil {
		return lo.ToPtr(id), nil
	}

	return nil, lo.ToPtr(search)
}

func mapJointBiddersPairs(rows []db.GetJointBiddersPairsRow) []analysis.FrequentCobidder {
	cobidders := make([]analysis.FrequentCobidder, 0, len(rows))
	for _, row := range rows {
		cobidders = append(cobidders, analysis.FrequentCobidder{
			ID:                     row.ID,
			ParticipantBIN1:        row.ParticipantBin1,
			ParticipantBIN2:        row.ParticipantBin2,
			JointTenderCount:       int(row.JointTenderCount),
			Participant1Total:      int(row.Participant1Total),
			Participant2Total:      int(row.Participant2Total),
			Participant1Percentage: row.Participant1Percentage,
			Participant2Percentage: row.Participant2Percentage,
			MaxPercentage:          row.MaxPercentage,
			RegionID:               row.RegionID,
			Year:                   row.Year,
			Status:                 common.IndicatorStatus(row.Status),
			Reason:                 row.Reason,
			AssignedTo:             row.AssignedTo,
			AssignedToName:         row.AssignedToName,
			Hidden:                 row.Hidden,
		})
	}

	return cobidders
}

func mapJointBiddersPairsAll(rows []db.GetJointBiddersPairsAllRow) []analysis.FrequentCobidder {
	cobidders := make([]analysis.FrequentCobidder, 0, len(rows))
	for _, row := range rows {
		cobidders = append(cobidders, analysis.FrequentCobidder{
			ID:                     row.ID,
			ParticipantBIN1:        row.ParticipantBin1,
			ParticipantBIN2:        row.ParticipantBin2,
			JointTenderCount:       int(row.JointTenderCount),
			Participant1Total:      int(row.Participant1Total),
			Participant2Total:      int(row.Participant2Total),
			Participant1Percentage: row.Participant1Percentage,
			Participant2Percentage: row.Participant2Percentage,
			MaxPercentage:          row.MaxPercentage,
			RegionID:               row.RegionID,
			Year:                   row.Year,
			Status:                 common.IndicatorStatus(row.Status),
			Reason:                 row.Reason,
			AssignedTo:             row.AssignedTo,
			AssignedToName:         row.AssignedToName,
			Hidden:                 row.Hidden,
		})
	}

	return cobidders
}

func mapJointBiddersTriples(rows []db.GetJointBiddersTriplesRow) []analysis.FrequentCobidder {
	cobidders := make([]analysis.FrequentCobidder, 0, len(rows))
	for _, row := range rows {
		bin3 := row.ParticipantBin3
		total3 := int(row.Participant3Total)
		percentage3 := row.Participant3Percentage
		cobidders = append(cobidders, analysis.FrequentCobidder{
			ID:                     row.ID,
			ParticipantBIN1:        row.ParticipantBin1,
			ParticipantBIN2:        row.ParticipantBin2,
			ParticipantBIN3:        &bin3,
			JointTenderCount:       int(row.JointTenderCount),
			Participant1Total:      int(row.Participant1Total),
			Participant2Total:      int(row.Participant2Total),
			Participant3Total:      &total3,
			Participant1Percentage: row.Participant1Percentage,
			Participant2Percentage: row.Participant2Percentage,
			Participant3Percentage: &percentage3,
			MaxPercentage:          row.MaxPercentage,
			RegionID:               row.RegionID,
			Year:                   row.Year,
			Status:                 common.IndicatorStatus(row.Status),
			Reason:                 row.Reason,
			AssignedTo:             row.AssignedTo,
			AssignedToName:         row.AssignedToName,
			Hidden:                 row.Hidden,
		})
	}

	return cobidders
}

func mapJointBiddersTriplesAll(rows []db.GetJointBiddersTriplesAllRow) []analysis.FrequentCobidder {
	cobidders := make([]analysis.FrequentCobidder, 0, len(rows))
	for _, row := range rows {
		bin3 := row.ParticipantBin3
		total3 := int(row.Participant3Total)
		percentage3 := row.Participant3Percentage
		cobidders = append(cobidders, analysis.FrequentCobidder{
			ID:                     row.ID,
			ParticipantBIN1:        row.ParticipantBin1,
			ParticipantBIN2:        row.ParticipantBin2,
			ParticipantBIN3:        &bin3,
			JointTenderCount:       int(row.JointTenderCount),
			Participant1Total:      int(row.Participant1Total),
			Participant2Total:      int(row.Participant2Total),
			Participant3Total:      &total3,
			Participant1Percentage: row.Participant1Percentage,
			Participant2Percentage: row.Participant2Percentage,
			Participant3Percentage: &percentage3,
			MaxPercentage:          row.MaxPercentage,
			RegionID:               row.RegionID,
			Year:                   row.Year,
			Status:                 common.IndicatorStatus(row.Status),
			Reason:                 row.Reason,
			AssignedTo:             row.AssignedTo,
			AssignedToName:         row.AssignedToName,
			Hidden:                 row.Hidden,
		})
	}

	return cobidders
}
