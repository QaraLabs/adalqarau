package goszakup

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/logging"
	enstru_price_data "github.com/QaraLabs/adalqarau/src/backend/internal/model/enstru_price_data"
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

var nonNumericPriceCharacters = regexp.MustCompile(`[^\d.,-]`)

// Client is an HTTP client for fetching price data from goszakup.gov.kz.
type Client struct {
	logger          *slog.Logger
	httpClient      *http.Client
	baseURL         string
	maxRetries      int
	retryDelay      time.Duration
	lastRequestTime time.Time
	rateLimit       time.Duration
}

// NewClient creates a new goszakup HTTP client.
func NewClient(logger *slog.Logger) *Client {
	return &Client{
		logger: logging.Required(logger),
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
) (*enstru_price_data.PriceReport, error) {
	const op = "goszakup.Client.FetchPriceReport"

	var lastErr error

	for attempt := range c.maxRetries {
		if attempt > 0 {
			c.logger.WarnContext(ctx, "Retrying fetch price report",
				"operation", op,
				"attempt", attempt+1,
				"max_attempts", c.maxRetries,
				"enstru", enstru,
				"year", year,
			)
			if err := waitForContext(ctx, c.retryDelay*time.Duration(attempt)); err != nil {
				return nil, fmt.Errorf("%s: %w", op, err)
			}
		}

		// Rate limiting: ensure minimum time between requests
		if !c.lastRequestTime.IsZero() {
			elapsed := time.Since(c.lastRequestTime)
			if elapsed < c.rateLimit {
				waitTime := c.rateLimit - elapsed
				c.logger.DebugContext(ctx, "Rate limiting", "operation", op, "wait_time", waitTime)
				if err := waitForContext(ctx, waitTime); err != nil {
					return nil, fmt.Errorf("%s: %w", op, err)
				}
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
) (*enstru_price_data.PriceReport, error) {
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

	return &enstru_price_data.PriceReport{
		Year:     year,
		Enstru:   enstru,
		UnitCode: unitCode,
		Unit:     unitName,
		Records:  records,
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

	// Format: enstru|enstru Name|mkei_code|unit_name
	entruData := fmt.Sprintf("%s|%s|%s|%s", enstru, enstru, unitCode, unitName)
	data.Add("filter[entru_data][]", entruData)

	data.Set("excel", "Y")

	return data
}

func parseHTMLReport(htmlContent string) ([]enstru_price_data.PriceRecord, error) {
	doc, err := html.Parse(strings.NewReader(htmlContent))
	if err != nil {
		return nil, err
	}
	table := findElementByID(doc, "table", "RepData")
	if table == nil {
		return nil, errors.New("table with id='RepData' not found")
	}

	var records []enstru_price_data.PriceRecord
	for _, row := range tableDataRows(table) {
		if record, ok := priceRecordFromCells(getCells(row)); ok {
			records = append(records, record)
		}
	}
	return records, nil
}

func findElementByID(root *html.Node, element, id string) *html.Node {
	if root.Type == html.ElementNode && root.Data == element {
		for _, attr := range root.Attr {
			if attr.Key == "id" && attr.Val == id {
				return root
			}
		}
	}
	for child := root.FirstChild; child != nil; child = child.NextSibling {
		if found := findElementByID(child, element, id); found != nil {
			return found
		}
	}
	return nil
}

func tableDataRows(table *html.Node) []*html.Node {
	var rows []*html.Node
	var visit func(*html.Node)
	visit = func(node *html.Node) {
		if node.Type == html.ElementNode && node.Data == "tr" && !rowHasHeader(node) {
			rows = append(rows, node)
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			visit(child)
		}
	}
	visit(table)
	return rows
}

func rowHasHeader(row *html.Node) bool {
	for child := row.FirstChild; child != nil; child = child.NextSibling {
		if child.Type == html.ElementNode && child.Data == "th" {
			return true
		}
	}
	return false
}

func priceRecordFromCells(cells []string) (enstru_price_data.PriceRecord, bool) {
	if len(cells) < expectedCellCount {
		return enstru_price_data.PriceRecord{}, false
	}
	record := enstru_price_data.PriceRecord{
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
	return record, record.KtruCode != ""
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
	s = nonNumericPriceCharacters.ReplaceAllString(s, "")

	// Handle comma as decimal separator
	s = strings.ReplaceAll(s, ",", ".")

	val, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return nil
	}
	return &val
}

func waitForContext(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func isRetryableError(err error) bool {
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		return true
	}

	if _, ok := errors.AsType[net.Error](err); ok {
		return true
	}

	errText := strings.ToLower(err.Error())

	if strings.Contains(errText, "timeout") || strings.Contains(errText, "deadline exceeded") {
		return true
	}

	if strings.Contains(errText, "status code: 5") {
		return true
	}

	if strings.Contains(errText, "connection") ||
		strings.Contains(errText, "server misbehaving") ||
		strings.Contains(errText, "temporary failure") {
		return true
	}

	return false
}
