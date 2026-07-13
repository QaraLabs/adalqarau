package goszakup

import (
	"context"
	"errors"
	"io"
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

	client := NewClient()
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
