package goszakup

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"golang.org/x/net/html"
)

const (
	defaultBaseURL    = "https://v3bl.goszakup.gov.kz"
	defaultTimeout    = 30 * time.Second
	defaultRetries    = 3
	defaultRetryDelay = 2 * time.Second
	defaultRateLimit  = 2 * time.Second
	reportEndpoint    = "/ru/reports/price_module/report_purchase_prices/report_methods/egz_report"
	expectedCellCount = 14 // Expected number of cells in price report table row
)

// Client is an HTTP client for fetching price data from goszakup.gov.kz.
type Client struct {
	httpClient      *http.Client
	baseURL         string
	maxRetries      int
	retryDelay      time.Duration
	lastRequestTime time.Time
	rateLimit       time.Duration
}

// PriceRecord represents a single row from the price report.
type PriceRecord struct {
	KtruCode         string   `json:"ktru_code"`
	Name             string   `json:"name"`
	Description      string   `json:"description"`
	Unit             string   `json:"unit"`
	PlanItemsCount   int      `json:"plan_items_count"`
	PlanItemsSum     float64  `json:"plan_items_sum"`
	PurchaseMethod   string   `json:"purchase_method"`
	CustomerRegion   string   `json:"customer_region"`
	MinPrice         *float64 `json:"min_price"`
	MaxPrice         *float64 `json:"max_price"`
	AvgPricePlan     *float64 `json:"avg_price_plan"`
	AvgPriceSupplier *float64 `json:"avg_price_supplier"`
	AvgPriceContract *float64 `json:"avg_price_contract"`
	ForecastPrice    *float64 `json:"forecast_price"`
}

// PriceReport represents the full report response.
type PriceReport struct {
	Year    int           `json:"year"`
	Enstru  string        `json:"enstru"`
	Unit    string        `json:"unit"`
	Records []PriceRecord `json:"records"`
}

// NewClient creates a new goszakup HTTP client.
func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: defaultTimeout,
		},
		baseURL:    defaultBaseURL,
		maxRetries: defaultRetries,
		retryDelay: defaultRetryDelay,
		rateLimit:  defaultRateLimit,
	}
}

// FetchPriceReport fetches price report for a given ENSTRU code, unit, and year.
func (c *Client) FetchPriceReport(
	ctx context.Context,
	enstru, unitCode, unitName string,
	year int,
) (*PriceReport, error) {
	const op = "goszakup.Client.FetchPriceReport"

	var lastErr error

	for attempt := range c.maxRetries {
		if attempt > 0 {
			logger.Warn(ctx, "Retrying fetch price report",
				"operation", op,
				"attempt", attempt+1,
				"max_retries", c.maxRetries,
				"enstru", enstru,
				"year", year,
			)
			time.Sleep(c.retryDelay * time.Duration(attempt))
		}

		// Rate limiting: ensure minimum time between requests
		if !c.lastRequestTime.IsZero() {
			elapsed := time.Since(c.lastRequestTime)
			if elapsed < c.rateLimit {
				waitTime := c.rateLimit - elapsed
				logger.Debug(ctx, "Rate limiting", "operation", op, "wait_time", waitTime)
				time.Sleep(waitTime)
			}
		}

		report, err := c.fetchPriceReportOnce(ctx, enstru, unitCode, unitName, year)
		c.lastRequestTime = time.Now()

		if err == nil {
			return report, nil
		}

		lastErr = err

		// Don't retry on context cancellation
		if ctx.Err() != nil {
			return nil, fmt.Errorf("%s: %w", op, ctx.Err())
		}

		// Check if error is retryable (5xx or timeout)
		if !isRetryableError(err) {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
	}

	return nil, fmt.Errorf("%s: failed after %d attempts: %w", op, c.maxRetries, lastErr)
}

func (c *Client) fetchPriceReportOnce(
	ctx context.Context,
	enstru, unitCode, unitName string,
	year int,
) (*PriceReport, error) {
	formData := c.buildFormData(enstru, unitCode, unitName, year)

	reqURL := c.baseURL + reportEndpoint
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		reqURL,
		strings.NewReader(formData.Encode()),
	)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Language", "ru,en;q=0.7")
	req.Header.Set(
		"User-Agent",
		"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/143.0.0.0 Safari/537.36",
	)
	req.Header.Set("Origin", c.baseURL)
	req.Header.Set("Referer", c.baseURL+reportEndpoint)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("making request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	records, err := parseHTMLReport(string(body))
	if err != nil {
		return nil, fmt.Errorf("parsing HTML: %w", err)
	}

	return &PriceReport{
		Year:    year,
		Enstru:  enstru,
		Unit:    unitName,
		Records: records,
	}, nil
}

func (c *Client) buildFormData(enstru, unitCode, unitName string, year int) url.Values {
	data := url.Values{}
	data.Set("filter[fin_years]", strconv.Itoa(year))

	// Add all regions in Kazakhstan.
	allRegions := []string{
		"", "10", "11", "15", "19", "23", "27", "31", "33", "35",
		"39", "43", "47", "55", "59", "61", "62", "63", "71", "75", "79",
	}
	for _, region := range allRegions {
		data.Add("filter[customer_region][]", region)
	}

	data.Set("filter[customer_bin]", "")
	data.Set("filter[entru]", enstru)
	data.Set("filter[mkei]", unitName)
	data.Set("all_mkei_h", "")

	// Build entru_data with encoded values
	// Format: enstru|enstru Name|mkei_code|unit_name
	entruData := fmt.Sprintf("%s|%s|%s|%s", enstru, enstru, unitCode, unitName)
	encodedEntruData := url.QueryEscape(entruData)
	data.Add("filter[entru_data][]", encodedEntruData)

	data.Set("excel", "Y")

	return data
}

func parseHTMLReport(htmlContent string) ([]PriceRecord, error) {
	doc, err := html.Parse(strings.NewReader(htmlContent))
	if err != nil {
		return nil, err
	}

	var records []PriceRecord
	var table *html.Node

	// Find the table with id="RepData"
	var findTable func(*html.Node)
	findTable = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "table" {
			for _, attr := range n.Attr {
				if attr.Key == "id" && attr.Val == "RepData" {
					table = n
					return
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			findTable(c)
		}
	}
	findTable(doc)

	if table == nil {
		return nil, errors.New("table with id='RepData' not found")
	}

	// Find all rows in the table
	var rows []*html.Node
	var findRows func(*html.Node)
	findRows = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "tr" {
			rows = append(rows, n)
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			findRows(c)
		}
	}
	findRows(table)

	// Skip header rows (rows with th elements)
	for _, row := range rows {
		// Check if this row contains th elements (header row)
		hasHeader := false
		for c := row.FirstChild; c != nil; c = c.NextSibling {
			if c.Type == html.ElementNode && c.Data == "th" {
				hasHeader = true
				break
			}
		}
		if hasHeader {
			continue
		}

		// Parse data row
		cells := getCells(row)
		if len(cells) < expectedCellCount {
			continue
		}

		record := PriceRecord{
			KtruCode:         strings.TrimSpace(cells[0]),
			Name:             strings.TrimSpace(cells[1]),
			Description:      strings.TrimSpace(cells[2]),
			Unit:             strings.TrimSpace(cells[3]),
			PlanItemsCount:   parseIntValue(cells[4]),
			PlanItemsSum:     parseFloatValue(cells[5]),
			PurchaseMethod:   strings.TrimSpace(cells[6]),
			CustomerRegion:   strings.TrimSpace(cells[7]),
			MinPrice:         parseNullableFloat(cells[8]),
			MaxPrice:         parseNullableFloat(cells[9]),
			AvgPricePlan:     parseNullableFloat(cells[10]),
			AvgPriceSupplier: parseNullableFloat(cells[11]),
			AvgPriceContract: parseNullableFloat(cells[12]),
			ForecastPrice:    parseNullableFloat(cells[13]),
		}

		// Only add records with valid KTRU code
		if record.KtruCode != "" {
			records = append(records, record)
		}
	}

	return records, nil
}

func getCells(row *html.Node) []string {
	var cells []string
	for c := row.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode && c.Data == "td" {
			cells = append(cells, getTextContent(c))
		}
	}
	return cells
}

func getTextContent(n *html.Node) string {
	var text strings.Builder
	var extract func(*html.Node)
	extract = func(node *html.Node) {
		if node.Type == html.TextNode {
			text.WriteString(node.Data)
		}
		for c := node.FirstChild; c != nil; c = c.NextSibling {
			extract(c)
		}
	}
	extract(n)
	return text.String()
}

func parseIntValue(s string) int {
	// Remove spaces and non-breaking spaces
	s = strings.ReplaceAll(s, " ", "")
	s = strings.ReplaceAll(s, "\u00a0", "")
	s = strings.TrimSpace(s)

	val, _ := strconv.Atoi(s)
	return val
}

func parseFloatValue(s string) float64 {
	val := parseNullableFloat(s)
	if val == nil {
		return 0
	}
	return *val
}

func parseNullableFloat(s string) *float64 {
	// Remove spaces, non-breaking spaces, and thousands separators
	s = strings.ReplaceAll(s, " ", "")
	s = strings.ReplaceAll(s, "\u00a0", "")
	s = strings.TrimSpace(s)

	if s == "" {
		return nil
	}

	// Remove any non-numeric characters except digits, dot, comma, and minus
	re := regexp.MustCompile(`[^\d.,-]`)
	s = re.ReplaceAllString(s, "")

	// Handle comma as decimal separator
	s = strings.ReplaceAll(s, ",", ".")

	val, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return nil
	}
	return &val
}

func isRetryableError(err error) bool {
	// Check for timeout errors
	if strings.Contains(err.Error(), "timeout") {
		return true
	}

	// Check for 5xx status codes
	if strings.Contains(err.Error(), "status code: 5") {
		return true
	}

	// Check for connection errors
	if strings.Contains(err.Error(), "connection") {
		return true
	}

	return false
}
