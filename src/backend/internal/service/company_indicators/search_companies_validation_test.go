package companyindicators

import (
	"testing"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/company_indicators/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
)

func TestNormalizeCompanySearchPreservesRawQueryCompatibility(t *testing.T) {
	tests := []struct {
		name      string
		query     string
		wantQuery string
		wantErr   bool
	}{
		{name: "surrounding spaces", query: "  Береке  ", wantQuery: "  Береке  "},
		{name: "spaces", query: "   ", wantQuery: "   "},
		{name: "single ASCII byte", query: "a", wantErr: true},
		{name: "single multibyte rune", query: "Қ", wantQuery: "Қ"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := normalizeCompanySearch(&pb.SearchCompaniesRequest{
				CommonFilters: &pbshared.CommonFilters{
					Search: &pbshared.SearchFilter{Customer: tt.query},
				},
			})
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected validation error")
				}
				return
			}
			if err != nil {
				t.Fatalf("normalize search: %v", err)
			}
			if got.query != tt.wantQuery {
				t.Fatalf("query = %q, want %q", got.query, tt.wantQuery)
			}
		})
	}
}

func TestNormalizeCompanySearchUsesOverflowSafeOffset(t *testing.T) {
	const maxInt32 = int32(1<<31 - 1)

	got, err := normalizeCompanySearch(&pb.SearchCompaniesRequest{
		Pagination: &pbshared.PaginationRequest{Page: maxInt32, Limit: 500},
	})
	if err != nil {
		t.Fatalf("normalize search: %v", err)
	}
	wantOffset := uint64(maxInt32-1) * uint64(maxSearchLimit)
	if got.limit != maxSearchLimit || got.offset != wantOffset {
		t.Fatalf("normalized pagination = %+v, want limit=%d offset=%d", got, maxSearchLimit, wantOffset)
	}
}

func TestCompanySearchTotalPagesDoesNotOverflowInt32Addition(t *testing.T) {
	const maxInt32 = int32(1<<31 - 1)

	got := companySearchTotalPages(maxInt32, maxSearchLimit)
	want := int32((int64(maxInt32) + int64(maxSearchLimit) - 1) / int64(maxSearchLimit))
	if got != want {
		t.Fatalf("total pages = %d, want %d", got, want)
	}
}
