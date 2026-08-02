package clickhouse

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	anomalousprices "github.com/QaraLabs/adalqarau/src/backend/internal/service/anomalous_prices"
)

const anomalousPricesFilter = `
FROM anomalous_prices_generations
WHERE generation_id = {generation_id:UUID}
  AND (empty({years:Array(Int32)}) OR year IN {years:Array(Int32)})
  AND (empty({months:Array(Int32)}) OR month IN {months:Array(Int32)})
  AND (empty({regions:Array(Int32)}) OR region_id IN {regions:Array(Int32)})
  AND (empty({trade_methods:Array(String)}) OR trade_method_name IN {trade_methods:Array(String)})
  AND ({deviation_type:Int32} = 0
    OR ({deviation_type:Int32} = 1 AND ifNull(compared_price, actual_price) >=
      multiIf(compared_to_source = 'goszakup', goszakup_median_price,
        compared_to_source = 'enstru', enstru_median_price,
        coalesce(goszakup_median_price, enstru_median_price)))
    OR ({deviation_type:Int32} = 2 AND ifNull(compared_price, actual_price) <
      multiIf(compared_to_source = 'goszakup', goszakup_median_price,
        compared_to_source = 'enstru', enstru_median_price,
        coalesce(goszakup_median_price, enstru_median_price))))
  AND ({customer_search_set:UInt8} = 0
    OR positionCaseInsensitiveUTF8(customer_bin, {customer_search:String}) > 0
    OR positionCaseInsensitiveUTF8(customer_name, {customer_search:String}) > 0)
  AND ({customer_bin_set:UInt8} = 0
    OR positionCaseInsensitiveUTF8(customer_bin, {customer_bin:String}) > 0)
  AND ({supplier_search_set:UInt8} = 0
    OR positionCaseInsensitiveUTF8(supplier_bin, {supplier_search:String}) > 0
    OR positionCaseInsensitiveUTF8(supplier_name, {supplier_search:String}) > 0)
  AND ({supplier_bin_set:UInt8} = 0
    OR positionCaseInsensitiveUTF8(supplier_bin, {supplier_bin:String}) > 0)
  AND ({id_search_set:UInt8} = 0 OR id = {id_search:Int64})
  AND ({id_text_search_set:UInt8} = 0
    OR position(toString(id), {id_text_search:String}) > 0)
  AND ({contract_id_search_set:UInt8} = 0
    OR position(toString(contract_id), {contract_id_search:String}) > 0)
  AND ({tru_code_set:UInt8} = 0
    OR positionCaseInsensitiveUTF8(ref_enstru_code, {tru_code:String}) = 1)
  AND ({min_deviation_set:UInt8} = 0 OR ifNull(multiIf(
    compared_to_source = 'goszakup', goszakup_deviation_pct,
    compared_to_source = 'enstru', enstru_deviation_pct,
    coalesce(goszakup_deviation_pct, enstru_deviation_pct)), 0) >= {min_deviation:Float64})
  AND ({max_deviation_set:UInt8} = 0 OR ifNull(multiIf(
    compared_to_source = 'goszakup', goszakup_deviation_pct,
    compared_to_source = 'enstru', enstru_deviation_pct,
    coalesce(goszakup_deviation_pct, enstru_deviation_pct)), 0) <= {max_deviation:Float64})`

const anomalousPriceTuple = `CAST((
  id, contract_id, contract_plan_id, ref_enstru_code, ref_enstru_name, ref_units_code,
  toFloat64(actual_price), toFloat64(compared_price), compared_unit_code,
  compared_to_source, compared_to, toFloat64(enstru_median_price),
  toFloat64(enstru_deviation_pct), toFloat64(goszakup_median_price),
  toFloat64(goszakup_deviation_pct), customer_bin, supplier_bin, region_id, year
), 'Tuple(
  id Int64, contract_id Int64, contract_plan_id Int64, ref_enstru_code String,
  ref_enstru_name Nullable(String), ref_units_code String, actual_price Float64,
  compared_price Nullable(Float64), compared_unit_code String,
  compared_to_source Nullable(String), compared_to Nullable(String),
  enstru_median_price Nullable(Float64), enstru_deviation_pct Nullable(Float64),
  goszakup_median_price Nullable(Float64), goszakup_deviation_pct Nullable(Float64),
  customer_bin String, supplier_bin String, region_id Int32, year Int32
)')`

type Client struct {
	httpClient *http.Client
	endpoint   *url.URL
	database   string
	user       string
	password   string
}

type anomalousPricesIndexResponse struct {
	Total string `json:"total"`
	ID    int64  `json:"id"`
}

type anomalousPricesCountResponse struct {
	Total string `json:"total"`
}

type anomalousPricesPayloadResponse struct {
	Payload string `json:"payload"`
}

type anomalousPriceRow struct {
	ID                   int64    `json:"id"`
	ContractID           int64    `json:"contract_id"`
	ContractPlanID       int64    `json:"contract_plan_id"`
	RefEnstruCode        string   `json:"ref_enstru_code"`
	RefEnstruName        *string  `json:"ref_enstru_name"`
	RefUnitsCode         string   `json:"ref_units_code"`
	ActualPrice          float64  `json:"actual_price"`
	ComparedPrice        *float64 `json:"compared_price"`
	ComparedUnitCode     string   `json:"compared_unit_code"`
	ComparedToSource     *string  `json:"compared_to_source"`
	ComparedTo           *string  `json:"compared_to"`
	EnstruMedianPrice    *float64 `json:"enstru_median_price"`
	EnstruDeviationPct   *float64 `json:"enstru_deviation_pct"`
	GoszakupMedianPrice  *float64 `json:"goszakup_median_price"`
	GoszakupDeviationPct *float64 `json:"goszakup_deviation_pct"`
	CustomerBin          string   `json:"customer_bin"`
	SupplierBin          string   `json:"supplier_bin"`
	RegionID             int      `json:"region_id"`
	Year                 int      `json:"year"`
}

func New(settings config.ClickHouseSettings) (*Client, error) {
	endpoint, err := url.Parse(settings.Endpoint)
	if err != nil {
		return nil, fmt.Errorf("parse ClickHouse endpoint: %w", err)
	}
	return &Client{
		httpClient: &http.Client{Timeout: settings.QueryTimeout},
		endpoint:   endpoint,
		database:   settings.Database,
		user:       settings.User,
		password:   settings.Password,
	}, nil
}

func (c *Client) ListGeneration(
	ctx context.Context,
	generationID string,
	params anomalousprices.GetParams,
) ([]anomalousprices.AnomalousPrice, int, error) {
	queryParams := c.queryParams(generationID, params)
	body, err := c.query(ctx, queryParams, anomalousPricesQuery(params))
	if err != nil {
		return nil, 0, err
	}
	ids, total, err := decodeAnomalousPricesIndex(bytes.NewReader(body))
	if err != nil {
		return nil, 0, err
	}
	if len(ids) == 0 {
		if params.Page <= 1 {
			return []anomalousprices.AnomalousPrice{}, 0, nil
		}
		body, err = c.query(ctx, queryParams, anomalousPricesCountQuery())
		if err != nil {
			return nil, 0, err
		}
		total, err = decodeAnomalousPricesCount(bytes.NewReader(body))
		return []anomalousprices.AnomalousPrice{}, total, err
	}

	queryParams.Set("param_ids", int64Array(ids))
	body, err = c.query(ctx, queryParams, anomalousPricesHydrationQuery())
	if err != nil {
		return nil, 0, err
	}
	rows, err := decodeAnomalousPricesPayload(bytes.NewReader(body))
	if err != nil {
		return nil, 0, err
	}
	items := make([]anomalousprices.AnomalousPrice, 0, len(ids))
	for _, id := range ids {
		row, ok := rows[id]
		if !ok {
			return nil, 0, fmt.Errorf("hydrate ClickHouse anomalous price %d: row not found", id)
		}
		items = append(items, row.model())
	}
	return items, total, nil
}

func (c *Client) query(ctx context.Context, queryParams url.Values, query string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.queryURL(queryParams), strings.NewReader(query))
	if err != nil {
		return nil, fmt.Errorf("create ClickHouse request: %w", err)
	}
	req.Header.Set("Content-Type", "text/plain; charset=utf-8")
	if c.user != "" {
		req.SetBasicAuth(c.user, c.password)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, fmt.Errorf("query ClickHouse: %w", ctxErr)
		}
		if errors.Is(err, context.DeadlineExceeded) {
			return nil, fmt.Errorf("query ClickHouse: %w", context.DeadlineExceeded)
		}
		return nil, errors.New("query ClickHouse request failed")
	}
	defer func() {
		_ = resp.Body.Close()
	}()
	if resp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return nil, fmt.Errorf("query ClickHouse: status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, fmt.Errorf("read ClickHouse response: %w", err)
	}
	return body, nil
}

func (c *Client) queryURL(params url.Values) string {
	endpoint := *c.endpoint
	values := endpoint.Query()
	for key, entries := range params {
		for _, entry := range entries {
			values.Add(key, entry)
		}
	}
	values.Set("database", c.database)
	values.Set("default_format", "JSONEachRow")
	values.Set("output_format_json_named_tuples_as_objects", "1")
	values.Set("output_format_json_quote_64bit_integers", "0")
	values.Set("readonly", "1")
	endpoint.RawQuery = values.Encode()
	return endpoint.String()
}

func (c *Client) queryParams(generationID string, params anomalousprices.GetParams) url.Values {
	years := params.Years
	if len(years) == 0 && params.Year != nil {
		years = []int32{int32(*params.Year)}
	}

	values := url.Values{}
	values.Set("param_generation_id", generationID)
	values.Set("param_years", int32Array(years))
	values.Set("param_months", int32Array(params.Months))
	values.Set("param_regions", intArray(params.Regions))
	values.Set("param_trade_methods", stringArray(params.TradeMethods))
	values.Set("param_deviation_type", strconv.Itoa(intValue(params.DeviationType)))
	values.Set("param_limit", strconv.Itoa(max(params.Limit, 1)))
	values.Set("param_offset", strconv.Itoa((max(params.Page, 1)-1)*max(params.Limit, 1)))
	setOptionalFloat(values, "min_deviation", params.MinDeviation)
	setOptionalFloat(values, "max_deviation", params.MaxDeviation)
	setSearchParams(values, params)
	return values
}

func anomalousPricesQuery(params anomalousprices.GetParams) string {
	orderBy := anomalousPricesOrder(params.SortField, params.SortOrder)
	return `SELECT
  toString(count() OVER ()) AS total,
  id
` + anomalousPricesFilter + `
ORDER BY ` + orderBy + `
LIMIT {limit:UInt32} OFFSET {offset:UInt64}`
}

func anomalousPricesHydrationQuery() string {
	return `SELECT toJSONString(` + anomalousPriceTuple + `) AS payload
FROM anomalous_prices_generations
PREWHERE generation_id = {generation_id:UUID}
  AND id IN {ids:Array(Int64)}
  AND (empty({years:Array(Int32)}) OR year IN {years:Array(Int32)})`
}

func anomalousPricesCountQuery() string {
	return `SELECT toString(count()) AS total ` + anomalousPricesFilter
}

func anomalousPricesOrder(sortField *string, sortOrder *string) string {
	field := `multiIf(compared_to_source = 'goszakup', goszakup_deviation_pct,
    compared_to_source = 'enstru', enstru_deviation_pct,
    coalesce(goszakup_deviation_pct, enstru_deviation_pct))`
	if sortField == nil || *sortField == "DEVIATION_PERCENTAGE" {
		if sortOrder == nil || *sortOrder != "ASC" {
			return "deviation_sort_is_null ASC, deviation_sort ASC, id ASC"
		}
	}
	if sortField != nil {
		fields := map[string]string{
			"DEVIATION_PERCENTAGE":          field,
			"ENSTRU_DEVIATION_PERCENTAGE":   "enstru_deviation_pct",
			"GOSZAKUP_DEVIATION_PERCENTAGE": "goszakup_deviation_pct",
			"ACTUAL_PRICE":                  "actual_price",
			"ENSTRU_MEDIAN_PRICE":           "enstru_median_price",
			"GOSZAKUP_MEDIAN_PRICE":         "goszakup_median_price",
			"ID":                            "contract_id",
		}
		if supported, ok := fields[*sortField]; ok {
			field = supported
		}
	}
	direction := "DESC"
	if sortOrder != nil && *sortOrder == "ASC" {
		direction = "ASC"
	}
	return field + " " + direction + " NULLS LAST, id ASC"
}

func decodeAnomalousPricesIndex(reader io.Reader) ([]int64, int, error) {
	var ids []int64
	total := 0
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		var response anomalousPricesIndexResponse
		if err := json.Unmarshal(scanner.Bytes(), &response); err != nil {
			return nil, 0, fmt.Errorf("decode ClickHouse response: %w", err)
		}
		rowTotal, err := strconv.Atoi(response.Total)
		if err != nil {
			return nil, 0, fmt.Errorf("decode ClickHouse count: %w", err)
		}
		total = rowTotal
		ids = append(ids, response.ID)
	}
	if err := scanner.Err(); err != nil {
		return nil, 0, fmt.Errorf("decode ClickHouse response: %w", err)
	}
	return ids, total, nil
}

func decodeAnomalousPricesPayload(reader io.Reader) (map[int64]anomalousPriceRow, error) {
	rows := make(map[int64]anomalousPriceRow)
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		var response anomalousPricesPayloadResponse
		if err := json.Unmarshal(scanner.Bytes(), &response); err != nil {
			return nil, fmt.Errorf("decode ClickHouse payload response: %w", err)
		}
		var row anomalousPriceRow
		if err := json.Unmarshal([]byte(response.Payload), &row); err != nil {
			return nil, fmt.Errorf("decode ClickHouse anomalous price: %w", err)
		}
		rows[row.ID] = row
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("decode ClickHouse payload response: %w", err)
	}
	return rows, nil
}

func decodeAnomalousPricesCount(reader io.Reader) (int, error) {
	var response anomalousPricesCountResponse
	if err := json.NewDecoder(reader).Decode(&response); err != nil {
		return 0, fmt.Errorf("decode ClickHouse count response: %w", err)
	}
	total, err := strconv.Atoi(response.Total)
	if err != nil {
		return 0, fmt.Errorf("decode ClickHouse count: %w", err)
	}
	return total, nil
}

func (r anomalousPriceRow) model() anomalousprices.AnomalousPrice {
	return anomalousprices.AnomalousPrice{
		ID: r.ID, ContractID: r.ContractID, ContractPlanID: r.ContractPlanID,
		RefEnstruCode: r.RefEnstruCode, RefEnstruName: r.RefEnstruName, RefUnitsCode: r.RefUnitsCode,
		ActualPrice: r.ActualPrice, ComparedPrice: r.ComparedPrice, ComparedUnitCode: r.ComparedUnitCode,
		ComparedToSource: r.ComparedToSource, ComparedTo: r.ComparedTo,
		EnstruMedianPrice: r.EnstruMedianPrice, EnstruDeviationPct: r.EnstruDeviationPct,
		GoszakupMedianPrice: r.GoszakupMedianPrice, GoszakupDeviationPct: r.GoszakupDeviationPct,
		CustomerBin: r.CustomerBin, SupplierBin: r.SupplierBin, RegionID: r.RegionID, Year: r.Year,
	}
}

func setSearchParams(values url.Values, params anomalousprices.GetParams) {
	customerSearch := strings.TrimSpace(params.CustomerSearch)
	setOptionalString(values, "customer_search", customerSearch, customerSearch != "")
	customerBIN := strings.TrimSpace(params.CustomerBIN)
	setOptionalString(values, "customer_bin", customerBIN, customerBIN != "")
	supplierSearch := strings.TrimSpace(params.SupplierSearch)
	setOptionalString(values, "supplier_search", supplierSearch, supplierSearch != "")
	supplierBIN := strings.TrimSpace(params.SupplierBIN)
	setOptionalString(values, "supplier_bin", supplierBIN, supplierBIN != "")
	idSearch := strings.TrimSpace(params.IDSearch)
	setOptionalString(values, "id_text_search", idSearch, false)
	values.Set("param_id_search", "0")
	values.Set("param_id_search_set", "0")
	if idSearch != "" {
		if id, err := strconv.ParseInt(idSearch, 10, 64); err == nil {
			values.Set("param_id_search", strconv.FormatInt(id, 10))
			values.Set("param_id_search_set", "1")
		} else {
			setOptionalString(values, "id_text_search", idSearch, true)
		}
	}
	contractID := strings.TrimSpace(params.ContractID)
	setOptionalString(values, "contract_id_search", contractID, contractID != "")
	truCode := strings.TrimSpace(stringValue(params.TruCode))
	setOptionalString(values, "tru_code", truCode, truCode != "")
}

func setOptionalString(values url.Values, name, value string, set bool) {
	values.Set("param_"+name, value)
	values.Set("param_"+name+"_set", strconv.Itoa(boolInt(set)))
}

func setOptionalFloat(values url.Values, name string, value *float64) {
	values.Set("param_"+name, strconv.FormatFloat(floatValue(value), 'f', -1, 64))
	values.Set("param_"+name+"_set", strconv.Itoa(boolInt(value != nil)))
}

func int32Array(values []int32) string {
	items := make([]string, 0, len(values))
	for _, value := range values {
		items = append(items, strconv.FormatInt(int64(value), 10))
	}
	return "[" + strings.Join(items, ",") + "]"
}

func intArray(values []int) string {
	items := make([]string, 0, len(values))
	for _, value := range values {
		items = append(items, strconv.Itoa(value))
	}
	return "[" + strings.Join(items, ",") + "]"
}

func int64Array(values []int64) string {
	items := make([]string, 0, len(values))
	for _, value := range values {
		items = append(items, strconv.FormatInt(value, 10))
	}
	return "[" + strings.Join(items, ",") + "]"
}

func stringArray(values []string) string {
	items := make([]string, 0, len(values))
	for _, value := range values {
		escaped := strings.ReplaceAll(strings.ReplaceAll(value, `\`, `\\`), `'`, `\'`)
		items = append(items, "'"+escaped+"'")
	}
	return "[" + strings.Join(items, ",") + "]"
}

func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

func intValue(value *int) int {
	if value == nil {
		return 0
	}
	return *value
}

func floatValue(value *float64) float64 {
	if value == nil {
		return 0
	}
	return *value
}

func stringValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
