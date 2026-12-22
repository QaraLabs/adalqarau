package goszakup

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/syncing"
)

func TestParseOWSTimeUsesKazakhstanTimezone(t *testing.T) {
	for _, value := range []string{"2026-09-04 18:00:00", "2026-09-04T18:00:00", "2026-09-04T13:00:00Z"} {
		parsed, err := parseOWSTime(value)
		if err != nil {
			t.Fatal(err)
		}
		want := time.Date(2026, 9, 4, 13, 0, 0, 0, time.UTC)
		if !parsed.Equal(want) {
			t.Fatalf("parsed OWS time %q = %s", value, parsed)
		}
	}
	if _, err := parseOWSTime("not-a-date"); err == nil {
		t.Fatal("malformed date accepted")
	}
}

func TestRegionFromKato(t *testing.T) {
	for code, want := range map[string]int32{"710000000": 1, "101010000": 4, "631010000": 9} {
		if got := regionFromKato([]string{code}); got != want {
			t.Fatalf("regionFromKato(%q) = %d, want %d", code, got, want)
		}
	}
}

func TestAcceptingApplicationsStatusFailsClosed(t *testing.T) {
	for _, name := range []string{
		"Опубликовано",
		"Опубликовано (прием заявок)",
		"Опубликовано (прием ценовых предложений)",
		"Опубликовано (дополнение заявок)",
	} {
		if !isAcceptingApplicationsStatus(name) {
			t.Fatalf("status %q must be active", name)
		}
	}
	for _, name := range []string{"Черновик", "Отменено", "Приостановлено", "Опубликовано (ожидание проведения аукциона)"} {
		if isAcceptingApplicationsStatus(name) {
			t.Fatalf("status %q must not be active", name)
		}
	}
}

func TestActiveTendersPageCursorUsesRawRecords(t *testing.T) {
	now := time.Date(2026, 9, 6, 12, 0, 0, 0, time.UTC)
	rows := make([]activeTenderWire, activeTendersPageSize)
	for i := range rows {
		rows[i].ID = int64(i + 1)
		rows[i].PublishDate = now.Add(-time.Hour).Format(time.RFC3339)
		rows[i].EndDate = now.Add(time.Hour).Format(time.RFC3339)
		rows[i].Status.NameRu = "Завершено"
	}
	rows[0].Status.NameRu = "Опубликовано"
	rows[0].Kato = []string{"710000000"}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Query     string `json:"query"`
			Variables struct {
				After int64 `json:"after"`
			} `json:"variables"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Error(err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if request.Variables.After != 0 {
			t.Errorf("first cursor = %d", request.Variables.After)
		}
		if !strings.Contains(request.Query, "refBuyStatusId: [210, 220, 230, 240]") {
			t.Error("accepted statuses must be filtered upstream before pagination")
		}
		if err := json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"TrdBuy": rows}}); err != nil {
			t.Error(err)
		}
	}))
	t.Cleanup(server.Close)
	page, err := NewProcurementClient(slog.New(slog.DiscardHandler), server.URL, "test-token", server.Client()).FetchActiveTendersPage(t.Context(), now.AddDate(-1, 0, 0), now, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !page.HasMore || page.NextAfter != 200 || len(page.Tenders) != 1 || page.Tenders[0].ID != 1 || page.Tenders[0].CustomerRegion != 1 {
		t.Fatalf("filtered page = %+v", page)
	}
}

func TestActiveTenderKeepsLotsWhenPlansAreUnavailable(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"data":{"TrdBuy":[{
			"id":1,"publishDate":"2026-09-06T10:00:00Z","endDate":"2026-09-08T10:00:00Z",
			"RefBuyStatus":{"nameRu":"Опубликовано"},
			"Lots":[
				{"id":10,"Plans":[
					{"id":99,"nameRu":"Plan","refEnstruCode":"123","refUnitsCode":"796","count":2,"amount":30,"isActive":1},
					{"id":100,"nameRu":"Second plan","count":1,"amount":20,"isActive":1}
				]},
				{"id":99,"nameRu":"Lot","nameKz":"Лот","count":3,"amount":45,"Plans":[]},
				{"id":20,"nameRu":"Unavailable plans","count":4,"amount":60,"Plans":[
					{"id":101,"isActive":0},{"id":102,"isActive":1,"isDeleted":1}
				]},
				{"id":30,"isDeleted":1,"Plans":[]}
			]
		}]}}`))
	}))
	t.Cleanup(server.Close)
	now := time.Date(2026, 9, 7, 12, 0, 0, 0, time.UTC)
	page, err := NewProcurementClient(slog.New(slog.DiscardHandler), server.URL, "test-token", server.Client()).FetchActiveTendersPage(t.Context(), now.AddDate(-1, 0, 0), now, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Tenders) != 1 || len(page.Tenders[0].Items) != 4 {
		t.Fatalf("plans and missing-plan lots must be preserved: %+v", page)
	}
	items := page.Tenders[0].Items
	if items[0].ID != 99 || items[0].LotID != 0 || items[1].ID != 100 || items[1].LotID != 0 {
		t.Fatalf("original plan identities changed: %+v", items[:2])
	}
	lot := items[2]
	if lot.ID != 99 || lot.LotID != 99 || lot.NameRu != "Lot" || lot.NameKk != "Лот" || lot.Quantity != 3 || lot.Amount != 45 {
		t.Fatalf("lot identity or published values lost: %+v", lot)
	}
	if lot.EnstruCode != "" || lot.UnitCode != "" || lot.HistoricalAveragePrice != nil {
		t.Fatalf("unavailable lot classification or historical price invented: %+v", lot)
	}
	if items[3].ID != 20 || items[3].LotID != 20 || items[3].Quantity != 4 || items[3].Amount != 60 {
		t.Fatalf("lot with unusable plans lost: %+v", items[3])
	}
}

func TestActiveTenderCustomerUsesOnlyUnambiguousLotData(t *testing.T) {
	for _, tc := range []struct {
		name   string
		wire   string
		bin    string
		nameRu string
		nameKk string
	}{
		{"single customer", `{"Lots":[{"customerBin":"123","customerNameRu":"Buyer","customerNameKz":"Сатып алушы"}]}`, "123", "Buyer", "Сатып алушы"},
		{"same customer across lots", `{"Lots":[{"customerBin":"123"},{"customerBin":"123","customerNameRu":"Buyer"}]}`, "123", "Buyer", ""},
		{"multiple customers", `{"Lots":[{"customerBin":"123","customerNameRu":"First"},{"customerBin":"456","customerNameRu":"Second"}]}`, "", "", ""},
		{"unknown lot customer", `{"Lots":[{"customerBin":"123","customerNameRu":"Buyer"},{}]}`, "", "", ""},
		{"deleted lot ignored", `{"Lots":[{"customerBin":"123","customerNameRu":"Buyer"},{"customerBin":"456","isDeleted":1}]}`, "123", "Buyer", ""},
		{"explicit source preserved", `{"customerBin":"123","customerNameRu":"Original","Lots":[{"customerBin":"456","customerNameRu":"Different"}]}`, "123", "Original", ""},
		{"missing name enriched", `{"customerBin":"123","Lots":[{"customerBin":"123","customerNameRu":"Buyer"}]}`, "123", "Buyer", ""},
		{"no lots", `{}`, "", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var source activeTenderWire
			if err := json.Unmarshal([]byte(tc.wire), &source); err != nil {
				t.Fatal(err)
			}
			bin, nameRu, nameKk := source.customer()
			if bin != tc.bin || nameRu != tc.nameRu || nameKk != tc.nameKk {
				t.Fatalf("customer = (%q, %q, %q), want (%q, %q, %q)", bin, nameRu, nameKk, tc.bin, tc.nameRu, tc.nameKk)
			}
		})
	}
}

func TestActiveTendersPageRetriesASlowPageWithSmallerLimits(t *testing.T) {
	now := time.Date(2026, 9, 6, 12, 0, 0, 0, time.UTC)
	var limits []int
	release := make(chan struct{})
	t.Cleanup(func() { close(release) })
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Variables struct {
				Limit int   `json:"limit"`
				After int64 `json:"after"`
			} `json:"variables"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Error(err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		limits = append(limits, request.Variables.Limit)
		if request.Variables.After != 7 {
			t.Errorf("retry cursor = %d", request.Variables.After)
		}
		if request.Variables.Limit > 50 {
			// Hold the response past the client timeout, as a heavy OWS page does.
			select {
			case <-release:
			case <-r.Context().Done():
			}
			return
		}
		rows := make([]activeTenderWire, request.Variables.Limit)
		for i := range rows {
			rows[i].ID = int64(100 + i)
			rows[i].PublishDate = now.Add(-time.Hour).Format(time.RFC3339)
			rows[i].EndDate = now.Add(time.Hour).Format(time.RFC3339)
			rows[i].Status.NameRu = "Опубликовано"
		}
		if err := json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"TrdBuy": rows}}); err != nil {
			t.Error(err)
		}
	}))
	t.Cleanup(server.Close)
	httpClient := server.Client()
	httpClient.Timeout = 50 * time.Millisecond
	client := NewProcurementClient(slog.New(slog.DiscardHandler), server.URL, "test-token", httpClient)
	client.activeTendersRetryDelay = 0

	page, err := client.FetchActiveTendersPage(t.Context(), now.AddDate(-1, 0, 0), now, 7)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(limits, []int{200, 100, 50}) {
		t.Fatalf("limits = %v", limits)
	}
	if !page.HasMore || page.NextAfter != 149 || len(page.Tenders) != 50 {
		t.Fatalf("a full smaller page must continue from its last record: %+v", page)
	}
}

func TestActiveTendersPageStopsRetryingAfterTheSmallestLimit(t *testing.T) {
	var limits []int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Variables struct {
				Limit int `json:"limit"`
			} `json:"variables"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Error(err)
		}
		limits = append(limits, request.Variables.Limit)
		w.WriteHeader(http.StatusBadGateway)
	}))
	t.Cleanup(server.Close)
	client := NewProcurementClient(slog.New(slog.DiscardHandler), server.URL, "test-token", server.Client())
	client.activeTendersRetryDelay = 0
	now := time.Date(2026, 9, 6, 12, 0, 0, 0, time.UTC)

	if _, err := client.FetchActiveTendersPage(t.Context(), now.AddDate(-1, 0, 0), now, 0); err == nil {
		t.Fatal("a page that always fails must fail the sync")
	}
	if !slices.Equal(limits, []int{200, 100, 50, 25}) {
		t.Fatalf("limits = %v", limits)
	}
}

func TestActiveTendersPageDoesNotRetryRejectedCredentials(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests++
		w.WriteHeader(http.StatusUnauthorized)
	}))
	t.Cleanup(server.Close)
	client := NewProcurementClient(slog.New(slog.DiscardHandler), server.URL, "test-token", server.Client())
	now := time.Date(2026, 9, 6, 12, 0, 0, 0, time.UTC)

	if _, err := client.FetchActiveTendersPage(t.Context(), now.AddDate(-1, 0, 0), now, 0); err == nil {
		t.Fatal("rejected credentials must fail")
	}
	if requests != 1 {
		t.Fatalf("requests = %d", requests)
	}
}

func TestActiveTendersPageRetriesABodyThatBreaksOff(t *testing.T) {
	now := time.Date(2026, 9, 6, 12, 0, 0, 0, time.UTC)
	var limits []int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Variables struct {
				Limit int `json:"limit"`
			} `json:"variables"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Error(err)
		}
		limits = append(limits, request.Variables.Limit)
		if request.Variables.Limit == activeTendersPageSize {
			_, _ = w.Write([]byte(`{"data":{"TrdBuy":[`))
			return
		}
		_, _ = w.Write([]byte(`{"data":{"TrdBuy":[]}}`))
	}))
	t.Cleanup(server.Close)
	client := NewProcurementClient(slog.New(slog.DiscardHandler), server.URL, "test-token", server.Client())
	client.activeTendersRetryDelay = 0

	page, err := client.FetchActiveTendersPage(t.Context(), now.AddDate(-1, 0, 0), now, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(limits, []int{200, 100}) || page.HasMore {
		t.Fatalf("limits = %v, page = %+v", limits, page)
	}
}

func TestActiveTendersPageLeavesARetryAfterPastTheDeadlineToTheJob(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests++
		w.Header().Set("Retry-After", "2400")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	t.Cleanup(server.Close)
	client := NewProcurementClient(slog.New(slog.DiscardHandler), server.URL, "test-token", server.Client())
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	now := time.Date(2026, 9, 6, 12, 0, 0, 0, time.UTC)

	_, err := client.FetchActiveTendersPage(ctx, now.AddDate(-1, 0, 0), now, 0)
	if err == nil {
		t.Fatal("expected the rate limit to surface")
	}
	if requests != 1 || syncing.ProcurementRetryAfter(err) != 2400*time.Second {
		t.Fatalf("requests = %d, retry after = %s", requests, syncing.ProcurementRetryAfter(err))
	}
}

func TestActiveTendersPageRejectsAMissingCollection(t *testing.T) {
	for _, body := range []string{
		`{"data":{}}`,
		`{"data":{"TrdBuy":null}}`,
		`{"data":{"TrdBuy":null},"extensions":{"pageInfo":{"hasNextPage":true}}}`,
	} {
		t.Run(body, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				_, _ = w.Write([]byte(body))
			}))
			t.Cleanup(server.Close)
			client := NewProcurementClient(slog.New(slog.DiscardHandler), server.URL, "test-token", server.Client())
			client.activeTendersRetryDelay = 0
			now := time.Date(2026, 9, 6, 12, 0, 0, 0, time.UTC)

			page, err := client.FetchActiveTendersPage(t.Context(), now.AddDate(-1, 0, 0), now, 7)
			if err == nil {
				t.Fatalf("a missing collection must not end the listing: %+v", page)
			}
			if !syncing.IsProcurementRetryable(err) || !strings.Contains(err.Error(), "missing TrdBuy collection") {
				t.Fatalf("error = %v", err)
			}
		})
	}
}

func TestActiveTendersPageTreatsAConfirmedNullCollectionAsTheEnd(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"data":{"TrdBuy":null},"extensions":{"pageInfo":{"hasNextPage":false}}}`))
	}))
	t.Cleanup(server.Close)
	now := time.Date(2026, 9, 6, 12, 0, 0, 0, time.UTC)

	page, err := NewProcurementClient(slog.New(slog.DiscardHandler), server.URL, "test-token", server.Client()).FetchActiveTendersPage(t.Context(), now.AddDate(-1, 0, 0), now, 7)
	if err != nil {
		t.Fatal(err)
	}
	if page.HasMore || len(page.Tenders) != 0 {
		t.Fatalf("page = %+v", page)
	}
}
