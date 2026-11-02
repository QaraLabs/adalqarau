package goszakup

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestFetchPriceReportEncodesEntruDataOnce(t *testing.T) {
	t.Parallel()

	const (
		enstru   = "12345678"
		unitCode = "796"
		unitName = "Штука"
	)

	var receivedEntruData string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("ParseForm() error = %v", err)
			http.Error(w, "invalid form", http.StatusBadRequest)
			return
		}
		receivedEntruData = r.Form.Get("filter[entru_data][]")
		w.Header().Set("Content-Type", "text/html")
		_, _ = io.WriteString(w, `<html><table id="RepData"></table></html>`)
	}))
	defer server.Close()

	client := NewClient(slog.New(slog.DiscardHandler))
	client.baseURL = server.URL
	client.maxRetries = 1
	client.rateLimit = 0

	report, err := client.FetchPriceReport(context.Background(), enstru, unitCode, unitName, 2025)
	if err != nil {
		t.Fatalf("FetchPriceReport() error = %v", err)
	}

	wantEntruData := enstru + "|" + enstru + "|" + unitCode + "|" + unitName
	if receivedEntruData != wantEntruData {
		t.Fatalf("entru_data = %q, want %q", receivedEntruData, wantEntruData)
	}
	if report.UnitCode != unitCode {
		t.Fatalf("report unit code = %q, want %q", report.UnitCode, unitCode)
	}
	if report.Unit != unitName {
		t.Fatalf("report unit = %q, want %q", report.Unit, unitName)
	}
}

func TestParseHTMLReportExtractsDataRows(t *testing.T) {
	t.Parallel()

	records, err := parseHTMLReport(`<html><body><table id="RepData">
		<tr><th>code</th></tr>
		<tr><td><span> 12&nbsp;34 </span></td><td> Name <b>nested</b></td><td>desc</td><td>unit</td>
		<td>1 234</td><td>1 234,5</td><td>method</td><td>region</td>
		<td>10,5</td><td></td><td>NULL</td><td>20</td><td>30</td><td>40</td></tr>
		<tr><td></td><td>ignored</td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td><td></td></tr>
		<tr><td>short</td></tr>
	</table></body></html>`)

	if err != nil {
		t.Fatalf("parseHTMLReport() error = %v", err)
	}
	if len(records) != 1 {
		t.Fatalf("len(records) = %d, want 1", len(records))
	}
	if records[0].KtruCode != "12\u00a034" || records[0].Name != "Name nested" {
		t.Fatalf("record text fields = %#v", records[0])
	}
	if records[0].PlanItemsCount != 1234 || records[0].PlanItemsSum != 1234.5 {
		t.Fatalf("record numeric fields = %#v", records[0])
	}
}

func TestParseHTMLReportRequiresReportTable(t *testing.T) {
	t.Parallel()

	if _, err := parseHTMLReport(`<table id="other"></table>`); err == nil {
		t.Fatal("parseHTMLReport() error = nil, want missing table error")
	}
}

func TestWaitForContextStopsPromptlyWhenCanceled(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	start := time.Now()
	err := waitForContext(ctx, time.Minute)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("waitForContext() error = %v, want context.Canceled", err)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("waitForContext() took %v after cancellation", elapsed)
	}
}

func TestIsRetryableErrorRetriesEOF(t *testing.T) {
	t.Parallel()

	if !isRetryableError(io.EOF) {
		t.Fatal("isRetryableError(io.EOF) = false, want true")
	}
	if isRetryableError(errors.New("invalid response")) {
		t.Fatal("isRetryableError(non-network error) = true, want false")
	}
}
