package goszakup

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	activetenders "github.com/QaraLabs/adalqarau/src/backend/internal/model/active_tenders"
	"github.com/QaraLabs/adalqarau/src/backend/internal/syncing"
)

const (
	activeTendersPageSize = 200
	// activeTendersMinPageSize is the last limit tried for one page. Each tender
	// carries nested lots and plans, so OWS can time out on a page of heavy
	// tenders that it serves at a smaller limit.
	activeTendersMinPageSize = 25
	activeTendersRetryDelay  = 2 * time.Second
)

// OWS v3 /refs/ref_buy_status (complete dictionary checked 2026-09-07):
// 210 published, 220 applications, 230 application additions, 240 price offers.
// Keep this filter aligned with isAcceptingApplicationsStatus when statuses change.
const activeTendersQuery = `
	query ActiveTenders($publishDate: [String!], $limit: Int!, $after: Int) {
		TrdBuy(filter: { publishDate: $publishDate, refBuyStatusId: [210, 220, 230, 240] }, limit: $limit, after: $after) {
			id numberAnno nameRu nameKz totalSum customerBin customerNameRu customerNameKz
			refBuyStatusId publishDate endDate kato
			RefBuyStatus { nameRu nameKz }
			Lots {
				id nameRu nameKz count amount isDeleted
				customerBin customerNameRu customerNameKz
				Plans { id refEnstruCode refUnitsCode count amount nameRu nameKz isActive isDeleted }
			}
		}
	}
`

type activeTenderWire struct {
	ID             int64   `json:"id"`
	Number         string  `json:"numberAnno"`
	NameRu         string  `json:"nameRu"`
	NameKk         string  `json:"nameKz"`
	TotalSum       float64 `json:"totalSum"`
	CustomerBin    string  `json:"customerBin"`
	CustomerNameRu string  `json:"customerNameRu"`
	CustomerNameKk string  `json:"customerNameKz"`
	StatusID       int32   `json:"refBuyStatusId"`
	PublishDate    string  `json:"publishDate"`
	EndDate        string  `json:"endDate"`
	Status         struct {
		NameRu string `json:"nameRu"`
		NameKk string `json:"nameKz"`
	} `json:"RefBuyStatus"`
	Kato []string `json:"kato"`
	Lots []struct {
		ID             int64   `json:"id"`
		NameRu         string  `json:"nameRu"`
		NameKk         string  `json:"nameKz"`
		Count          float64 `json:"count"`
		Amount         float64 `json:"amount"`
		IsDeleted      int32   `json:"isDeleted"`
		CustomerBin    string  `json:"customerBin"`
		CustomerNameRu string  `json:"customerNameRu"`
		CustomerNameKk string  `json:"customerNameKz"`
		Plans          []struct {
			ID         int64   `json:"id"`
			NameRu     string  `json:"nameRu"`
			NameKk     string  `json:"nameKz"`
			EnstruCode string  `json:"refEnstruCode"`
			UnitCode   string  `json:"refUnitsCode"`
			Count      float64 `json:"count"`
			Amount     float64 `json:"amount"`
			IsActive   int32   `json:"isActive"`
			IsDeleted  int32   `json:"isDeleted"`
		} `json:"Plans"`
	} `json:"Lots"`
}

func (c *ProcurementClient) FetchActiveTendersPage(
	ctx context.Context,
	windowStart time.Time,
	windowEnd time.Time,
	after int64,
) (activetenders.Page, error) {
	tenders, limit, fetchErr := c.fetchActiveTenderRecords(ctx, windowStart, windowEnd, after)
	if fetchErr != nil {
		return activetenders.Page{}, fmt.Errorf("fetch active tenders: %w", fetchErr)
	}

	result := make([]activetenders.Tender, 0, len(tenders))
	for _, source := range tenders {
		published, err := parseOWSTime(source.PublishDate)
		if err != nil {
			return activetenders.Page{}, fmt.Errorf("tender %d publish date: %w", source.ID, err)
		}
		deadline, err := parseOWSTime(source.EndDate)
		if err != nil {
			return activetenders.Page{}, fmt.Errorf("tender %d deadline: %w", source.ID, err)
		}
		if published.After(windowEnd) || !deadline.After(windowEnd) || !isAcceptingApplicationsStatus(source.Status.NameRu) {
			continue
		}
		customerBin, customerNameRu, customerNameKk := source.customer()
		tender := activetenders.Tender{
			ID: source.ID, Number: source.Number, NameRu: source.NameRu, NameKk: source.NameKk,
			CustomerBin: customerBin, CustomerNameRu: customerNameRu,
			CustomerNameKk: customerNameKk, PublishedAt: published, Deadline: deadline,
			CustomerRegion: regionFromKato(source.Kato),
			StatusID:       source.StatusID, StatusRu: source.Status.NameRu, StatusKk: source.Status.NameKk,
			TotalSum: source.TotalSum,
		}
		for _, lot := range source.Lots {
			if lot.IsDeleted != 0 {
				continue
			}
			itemsBeforeLot := len(tender.Items)
			for _, plan := range lot.Plans {
				if plan.IsDeleted != 0 || plan.IsActive == 0 {
					continue
				}
				tender.Items = append(tender.Items, activetenders.Item{
					ID: plan.ID, TenderID: source.ID, NameRu: plan.NameRu, NameKk: plan.NameKk,
					EnstruCode: plan.EnstruCode, UnitCode: plan.UnitCode,
					Quantity: plan.Count, Amount: plan.Amount,
				})
			}
			// OWS may expose a valid lot while its referenced plans are unavailable.
			// Keep the lot's published values without inventing classification or prices.
			if len(tender.Items) == itemsBeforeLot {
				tender.Items = append(tender.Items, activetenders.Item{
					ID: lot.ID, LotID: lot.ID, TenderID: source.ID,
					NameRu: lot.NameRu, NameKk: lot.NameKk,
					Quantity: lot.Count, Amount: lot.Amount,
				})
			}
		}
		result = append(result, tender)
	}
	page := activetenders.Page{Tenders: result, HasMore: len(tenders) == limit}
	if len(tenders) != 0 {
		page.NextAfter = tenders[len(tenders)-1].ID
	}
	return page, nil
}

// fetchActiveTenderRecords reads one raw page and returns it with the limit
// that served it. A retryable failure halves the limit and tries the same
// cursor again, so one slow page does not restart the whole sync.
func (c *ProcurementClient) fetchActiveTenderRecords(
	ctx context.Context,
	windowStart time.Time,
	windowEnd time.Time,
	after int64,
) ([]activeTenderWire, int, error) {
	for limit := activeTendersPageSize; ; limit /= 2 {
		var response struct {
			Tenders []activeTenderWire `json:"TrdBuy"`
		}
		page, err := c.runGraphQL(ctx, activeTendersQuery, map[string]any{
			"publishDate": []string{windowStart.Format("2006-01-02"), windowEnd.Format("2006-01-02")},
			"limit":       limit,
			"after":       after,
		}, &response)
		if err == nil && response.Tenders == nil && !page.confirmsEnd() {
			err = syncing.NewProcurementError(errors.New("missing TrdBuy collection"), true, 0, false)
		}
		if err == nil {
			return response.Tenders, limit, nil
		}

		var failure *syncing.ProcurementError
		if !errors.As(err, &failure) || !failure.Retryable() || limit/2 < activeTendersMinPageSize || ctx.Err() != nil {
			return nil, 0, err
		}
		delay := max(c.activeTendersRetryDelay, failure.RetryAfter())
		// A wait that outlasts the job would hide this failure and its
		// Retry-After behind a deadline error, so hand it to the job's retry.
		if deadline, ok := ctx.Deadline(); ok && time.Now().Add(delay).After(deadline) {
			return nil, 0, err
		}
		c.logger.WarnContext(ctx, "Retrying active tenders page with a smaller limit",
			"after", after, "limit", limit/2, "error", err)
		if err = waitForContext(ctx, delay); err != nil {
			return nil, 0, fmt.Errorf("wait before retry: %w", err)
		}
	}
}

func (s activeTenderWire) customer() (string, string, string) {
	bin, nameRu, nameKk := s.CustomerBin, s.CustomerNameRu, s.CustomerNameKk
	// OWS leaves announcement customer fields empty. Use lot data only when
	// all nondeleted lots identify the same customer; organizers are not buyers.
	for _, lot := range s.Lots {
		if lot.IsDeleted != 0 {
			continue
		}
		if lot.CustomerBin == "" || (bin != "" && bin != lot.CustomerBin) {
			return s.CustomerBin, s.CustomerNameRu, s.CustomerNameKk
		}
		bin = lot.CustomerBin
		if nameRu == "" {
			nameRu = lot.CustomerNameRu
		}
		if nameKk == "" {
			nameKk = lot.CustomerNameKk
		}
	}
	return bin, nameRu, nameKk
}

func isAcceptingApplicationsStatus(nameRu string) bool {
	switch strings.TrimSpace(nameRu) {
	case "Опубликовано",
		"Опубликовано (прием заявок)",
		"Опубликовано (прием ценовых предложений)",
		"Опубликовано (дополнение заявок)":
		return true
	default:
		return false
	}
}

var regionByKatoPrefix = map[string]int32{
	"10": 4, "11": 5, "15": 6, "19": 7, "23": 8,
	"63": 9, "31": 10, "33": 11, "27": 12, "35": 13,
	"39": 14, "43": 15, "47": 16, "55": 17, "59": 18,
	"61": 19, "62": 20, "71": 1, "75": 2, "79": 3,
}

func regionFromKato(codes []string) int32 {
	for _, code := range codes {
		if len(code) >= 2 {
			if regionID := regionByKatoPrefix[code[:2]]; regionID != 0 {
				return regionID
			}
		}
	}
	return 0
}

var (
	owsLocationOnce sync.Once
	owsLocation     *time.Location
	owsLocationErr  error
)

func loadOWSLocation() (*time.Location, error) {
	owsLocationOnce.Do(func() {
		owsLocation, owsLocationErr = time.LoadLocation("Asia/Almaty")
	})
	return owsLocation, owsLocationErr
}

func parseOWSTime(value string) (time.Time, error) {
	parsed, parseErr := time.Parse(time.RFC3339, value)
	if parseErr == nil {
		return parsed, nil
	}
	location, err := loadOWSLocation()
	if err != nil {
		return time.Time{}, fmt.Errorf("load OWS timezone: %w", err)
	}
	for _, layout := range []string{"2006-01-02 15:04:05", "2006-01-02T15:04:05"} {
		parsed, parseErr = time.ParseInLocation(layout, value, location)
		if parseErr == nil {
			return parsed, nil
		}
	}
	return time.Time{}, fmt.Errorf("unsupported OWS date %q", value)
}
