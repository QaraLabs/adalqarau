package goszakup

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/logging"
	owsjournalshadow "github.com/QaraLabs/adalqarau/src/backend/internal/service/owsjournalshadow"
	"github.com/QaraLabs/adalqarau/src/backend/internal/syncing"
)

const (
	journalEndpoint    = "/v3/journal"
	journalMaxBodySize = 8 << 20
	journalMaxAttempts = 4
)

type JournalClient struct {
	logger     *slog.Logger
	httpClient *http.Client
	baseURL    *url.URL
	token      string
}

type journalResponse struct {
	Total    int64                    `json:"total"`
	NextPage string                   `json:"next_page"`
	Items    []owsjournalshadow.Event `json:"items"`
}

func NewJournalClient(logger *slog.Logger, baseURL, token string, httpClient *http.Client) (*JournalClient, error) {
	parsed, err := url.Parse(strings.TrimRight(baseURL, "/"))
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return nil, fmt.Errorf("invalid OWS base URL")
	}
	return &JournalClient{logger: logging.Required(logger), httpClient: httpClient, baseURL: parsed, token: token}, nil
}

func (c *JournalClient) Fetch(
	ctx context.Context,
	from, to time.Time,
	maxPages int,
) ([]owsjournalshadow.Event, owsjournalshadow.FetchStats, error) {
	if c.httpClient == nil || maxPages <= 0 || to.Before(from) || to.Sub(from) >= 24*time.Hour {
		return nil, owsjournalshadow.FetchStats{}, fmt.Errorf("invalid journal request bounds")
	}
	requestURL := c.baseURL.ResolveReference(&url.URL{Path: journalEndpoint})
	query := requestURL.Query()
	query.Set("date_from", from.Format(time.DateOnly))
	query.Set("date_to", to.Format(time.DateOnly))
	requestURL.RawQuery = query.Encode()

	var events []owsjournalshadow.Event
	var stats owsjournalshadow.FetchStats
	seenPages := map[string]struct{}{requestURL.String(): {}}
	for stats.Pages < maxPages {
		page, retries, err := c.fetchPage(ctx, requestURL)
		stats.NetworkRetries += retries.NetworkRetries
		stats.TimeoutRetries += retries.TimeoutRetries
		stats.RateLimitRetries += retries.RateLimitRetries
		stats.ServerRetries += retries.ServerRetries
		stats.DecodeRetries += retries.DecodeRetries
		if err != nil {
			return nil, stats, err
		}
		stats.Pages++
		stats.Events += int64(len(page.Items))
		events = append(events, page.Items...)
		if page.NextPage == "" {
			if page.Total > stats.Events {
				return nil, stats, fmt.Errorf("journal pagination ended at %d of %d events", stats.Events, page.Total)
			}
			return events, stats, nil
		}
		next, err := c.nextPageURL(page.NextPage, from, to)
		if err != nil {
			return nil, stats, err
		}
		if _, seen := seenPages[next.String()]; seen {
			return nil, stats, fmt.Errorf("journal next_page cursor did not advance")
		}
		seenPages[next.String()] = struct{}{}
		requestURL = next
	}
	return nil, stats, fmt.Errorf("journal exceeds configured page limit %d", maxPages)
}

func (c *JournalClient) fetchPage(
	ctx context.Context,
	requestURL *url.URL,
) (journalResponse, owsjournalshadow.FetchStats, error) {
	var stats owsjournalshadow.FetchStats
	for attempt := 1; attempt <= journalMaxAttempts; attempt++ {
		page, response, err := c.fetchPageOnce(ctx, requestURL)
		if err == nil {
			return page, stats, nil
		}
		class, retryable := journalErrorClass(response, err)
		if !retryable || attempt == journalMaxAttempts || ctx.Err() != nil {
			// Classified like the GraphQL source, so a rejected token is
			// reported at once instead of being retried.
			authRejected := response != nil && isAuthRejectedStatus(response.StatusCode)
			return journalResponse{}, stats, fmt.Errorf("journal request failed (%s): %w", class,
				syncing.NewProcurementError(err, retryable, 0, authRejected))
		}
		incrementRetry(&stats, class)
		delay := time.Second << (attempt - 1)
		if response != nil {
			delay = retryAfter(response.Header.Get("Retry-After"), delay)
		}
		c.logger.WarnContext(ctx, "Retrying OWS journal request",
			slog.String("error_class", class),
			slog.Int("attempt", attempt+1),
			slog.Duration("delay", delay),
		)
		select {
		case <-ctx.Done():
			return journalResponse{}, stats, ctx.Err()
		case <-time.After(delay):
		}
	}
	return journalResponse{}, stats, fmt.Errorf("journal attempts exhausted")
}

func (c *JournalClient) fetchPageOnce(
	ctx context.Context,
	requestURL *url.URL,
) (journalResponse, *http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL.String(), nil)
	if err != nil {
		return journalResponse{}, nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Accept", "application/json")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return journalResponse{}, nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return journalResponse{}, resp, statusError(resp)
	}
	var page journalResponse
	decoder := json.NewDecoder(io.LimitReader(resp.Body, journalMaxBodySize+1))
	if err = decoder.Decode(&page); err != nil {
		return journalResponse{}, resp, fmt.Errorf("decode journal response: %w", err)
	}
	return page, resp, nil
}

func (c *JournalClient) nextPageURL(value string, from, to time.Time) (*url.URL, error) {
	next, err := url.Parse(value)
	if err != nil {
		return nil, fmt.Errorf("parse journal next_page: %w", err)
	}
	next = c.baseURL.ResolveReference(next)
	if !strings.EqualFold(next.Scheme, c.baseURL.Scheme) || !strings.EqualFold(next.Host, c.baseURL.Host) || next.Path != journalEndpoint {
		return nil, fmt.Errorf("journal next_page escaped configured endpoint")
	}
	query := next.Query()
	if query.Get("page") != "next" || query.Get("search_after") == "" {
		return nil, fmt.Errorf("journal next_page has no cursor")
	}
	query.Set("date_from", from.Format(time.DateOnly))
	query.Set("date_to", to.Format(time.DateOnly))
	next.RawQuery = query.Encode()
	return next, nil
}

func journalErrorClass(response *http.Response, err error) (string, bool) {
	if response != nil {
		switch {
		case response.StatusCode >= http.StatusOK && response.StatusCode < http.StatusMultipleChoices:
			return "decode", true
		case response.StatusCode == http.StatusRequestTimeout:
			return "timeout", true
		case response.StatusCode == http.StatusTooManyRequests:
			return "rate_limit", true
		case response.StatusCode >= http.StatusInternalServerError:
			return "server", true
		default:
			return "permanent_http", false
		}
	}
	var networkError net.Error
	if errors.As(err, &networkError) && networkError.Timeout() {
		return "timeout", true
	}
	return "network", true
}

func incrementRetry(stats *owsjournalshadow.FetchStats, class string) {
	switch class {
	case "timeout":
		stats.TimeoutRetries++
	case "rate_limit":
		stats.RateLimitRetries++
	case "server":
		stats.ServerRetries++
	case "decode":
		stats.DecodeRetries++
	default:
		stats.NetworkRetries++
	}
}

func retryAfter(value string, fallback time.Duration) time.Duration {
	if seconds, err := strconv.Atoi(strings.TrimSpace(value)); err == nil && seconds >= 0 {
		return time.Duration(seconds) * time.Second
	}
	if at, err := http.ParseTime(value); err == nil {
		return max(time.Until(at), 0)
	}
	return fallback
}
