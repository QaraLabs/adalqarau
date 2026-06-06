package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/machinebox/graphql"
)

const contractsQuery = `
query Contract($limit: Int, $after: Int, $lastUpdateDate: [String!]) {
	Contract(filter: { lastUpdateDate: $lastUpdateDate }, limit: $limit, after: $after) {
		id
		lastUpdateDate
	}
}
`

type contractRow struct {
	ID             int64  `json:"id"`
	LastUpdateDate string `json:"lastUpdateDate"`
}

type contractsResponse struct {
	Contract []contractRow `json:"Contract"`
}

func main() {
	if err := run(); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	var (
		fromDate = flag.String(
			"from",
			time.Now().UTC().Format("2006-01-02"),
			"from date (YYYY-MM-DD)",
		)
		toDate  = flag.String("to", time.Now().UTC().Format("2006-01-02"), "to date (YYYY-MM-DD)")
		limit   = flag.Int("limit", 200, "graphql page size")
		timeout = flag.Duration("timeout", 5*time.Minute, "overall timeout")
	)
	flag.Parse()

	if *limit <= 0 {
		return errors.New("limit must be > 0")
	}

	cfg, err := config.LoadConfig()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	if cfg.Api.BaseUrl == "" || cfg.Api.Token == "" {
		return errors.New("api.base_url or api.token is empty in config/.env")
	}

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()

	client := graphql.NewClient(cfg.Api.BaseUrl + "/v3/graphql")
	after := int64(0)
	seenCursors := map[int64]struct{}{after: {}}
	pages := 0
	total := 0
	duplicates := 0
	seen := make(map[int64]struct{})

	for {
		rows, pageErr := fetchPage(ctx, client, cfg.Api.Token, *fromDate, *toDate, *limit, after)
		if pageErr != nil {
			return fmt.Errorf("fetch page %d: %w", pages+1, pageErr)
		}

		if len(rows) == 0 {
			break
		}

		pages++
		total += len(rows)

		for _, row := range rows {
			if _, exists := seen[row.ID]; exists {
				duplicates++
				continue
			}
			seen[row.ID] = struct{}{}
		}

		nextAfter := rows[len(rows)-1].ID
		if nextAfter == after {
			return fmt.Errorf(
				"pagination cursor did not advance: previous_after=%d, next_after=%d",
				after,
				nextAfter,
			)
		}
		if _, exists := seenCursors[nextAfter]; exists {
			return fmt.Errorf("pagination cursor loop detected: next_after=%d", nextAfter)
		}

		_, _ = fmt.Fprintf(
			os.Stdout,
			"page=%d count=%d after=%d next_after=%d\n",
			pages,
			len(rows),
			after,
			nextAfter,
		)
		after = nextAfter
		seenCursors[after] = struct{}{}
	}

	_, _ = fmt.Fprintf(
		os.Stdout,
		"done: from=%s to=%s pages=%d total=%d unique=%d duplicates=%d\n",
		*fromDate,
		*toDate,
		pages,
		total,
		len(seen),
		duplicates,
	)

	return nil
}

func fetchPage(
	ctx context.Context,
	client *graphql.Client,
	token string,
	fromDate string,
	toDate string,
	limit int,
	after int64,
) ([]contractRow, error) {
	req := graphql.NewRequest(contractsQuery)
	req.Var("limit", limit)
	req.Var("after", after)
	req.Var("lastUpdateDate", []string{fromDate, toDate})
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	var resp contractsResponse
	if err := client.Run(ctx, req, &resp); err != nil {
		return nil, err
	}

	return resp.Contract, nil
}
