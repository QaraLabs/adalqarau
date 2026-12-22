package goszakup

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/rnu"
	"github.com/QaraLabs/adalqarau/src/backend/internal/syncing"
)

const maxRNUPageSize = 200

var organizationBIN = regexp.MustCompile(`^[0-9]{12}$`)

const rnuQuery = `
	query Rnu($limit: Int!, $after: Int) {
		Rnu(limit: $limit, after: $after) {
			id supplierNameRu supplierNameKz supplierBiin systemId startDate endDate indexDate
			supplier: Supplier { bin typeSupplier }
			details: Detail { id refReasonId systemId startDate endDate indexDate }
		}
	}
`

type rnuWire struct {
	ID             int64  `json:"id"`
	SupplierNameRu string `json:"supplierNameRu"`
	SupplierNameKk string `json:"supplierNameKz"`
	SupplierBIN    string `json:"supplierBiin"`
	SystemID       int64  `json:"systemId"`
	StartDate      string `json:"startDate"`
	EndDate        string `json:"endDate"`
	IndexDate      string `json:"indexDate"`
	Supplier       *struct {
		BIN  string `json:"bin"`
		Type int32  `json:"typeSupplier"`
	} `json:"supplier"`
	Details []struct {
		ID        string `json:"id"`
		ReasonID  int64  `json:"refReasonId"`
		SystemID  int64  `json:"systemId"`
		StartDate string `json:"startDate"`
		EndDate   string `json:"endDate"`
		IndexDate string `json:"indexDate"`
	} `json:"details"`
}

// FetchRNUPage requests only public organization fields. Supplier type 1 is the
// OWS legal-entity type; other supplier types may contain personal identifiers.
func (c *ProcurementClient) FetchRNUPage(ctx context.Context, after int64, limit int) ([]rnu.Entry, int64, bool, error) {
	if limit <= 0 || limit > maxRNUPageSize {
		limit = maxRNUPageSize
	}
	var response struct {
		Entries []rnuWire `json:"Rnu"`
	}
	page, err := c.runGraphQL(ctx, rnuQuery, map[string]any{"limit": limit, "after": after}, &response)
	if err != nil {
		return nil, after, false, fmt.Errorf("fetch RNU page: %w", err)
	}
	if response.Entries == nil && !page.confirmsEnd() {
		return nil, after, false, syncing.NewProcurementError(errors.New("fetch RNU page: missing Rnu collection"), true, 0, false)
	}
	if len(response.Entries) == 0 {
		return nil, after, false, nil
	}
	next := response.Entries[len(response.Entries)-1].ID
	if next <= 0 || next == after {
		return nil, after, false, fmt.Errorf("RNU pagination cursor did not advance: previous=%d next=%d", after, next)
	}

	result := make([]rnu.Entry, 0, len(response.Entries))
	for _, source := range response.Entries {
		if source.Supplier == nil || source.Supplier.Type != 1 || source.Supplier.BIN != source.SupplierBIN || !organizationBIN.MatchString(source.SupplierBIN) {
			continue
		}
		if len(source.Details) == 0 {
			entry, entryErr := makeRNUEntry(
				"rnu:"+strconv.FormatInt(source.ID, 10), source.ID, source.SupplierBIN,
				source.SupplierNameRu, source.SupplierNameKk, 0, source.SystemID,
				source.StartDate, source.EndDate, source.IndexDate,
			)
			if entryErr != nil {
				return nil, after, false, entryErr
			}
			result = append(result, entry)
			continue
		}
		for _, detail := range source.Details {
			entry, entryErr := makeRNUEntry(
				detail.ID, source.ID, source.SupplierBIN, source.SupplierNameRu,
				source.SupplierNameKk, detail.ReasonID, detail.SystemID,
				detail.StartDate, detail.EndDate, detail.IndexDate,
			)
			if entryErr != nil {
				return nil, after, false, entryErr
			}
			result = append(result, entry)
		}
	}
	return result, next, len(response.Entries) == limit, nil
}

func makeRNUEntry(
	id string, rnuID int64, bin, nameRu, nameKk string, reasonID, systemID int64,
	start, end, indexed string,
) (rnu.Entry, error) {
	if id == "" {
		return rnu.Entry{}, fmt.Errorf("RNU %d has an empty detail id", rnuID)
	}
	startDate, err := parseOptionalOWSTime(start)
	if err != nil {
		return rnu.Entry{}, fmt.Errorf("RNU %d start date: %w", rnuID, err)
	}
	endDate, err := parseOptionalOWSTime(end)
	if err != nil {
		return rnu.Entry{}, fmt.Errorf("RNU %d end date: %w", rnuID, err)
	}
	indexDate, err := parseOptionalOWSTime(indexed)
	if err != nil {
		return rnu.Entry{}, fmt.Errorf("RNU %d index date: %w", rnuID, err)
	}
	return rnu.Entry{
		SourceEntryID: id, RNUID: rnuID, SupplierBIN: bin,
		SupplierNameRu: nameRu, SupplierNameKk: nameKk, ReasonID: reasonID,
		SourceSystemID: systemID, StartDate: startDate, EndDate: endDate, IndexDate: indexDate,
	}, nil
}

func parseOptionalOWSTime(value string) (*time.Time, error) {
	if value == "" {
		return nil, nil
	}
	parsed, err := parseOWSTime(value)
	if err != nil {
		return nil, err
	}
	return &parsed, nil
}
