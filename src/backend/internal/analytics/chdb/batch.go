package chdb

import (
	"context"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

// BatchSize is about how many distinct keys, contracts or tenders, one batch
// of a batched statement covers. Statements that hold something for every
// contract they read (the set of an IN, the right side of a hash join, the
// groups of an aggregation) run once per range of contracts, so their memory
// follows the batch and not the history. Two million contracts is about the
// volume of one year today.
const BatchSize = 2_000_000

// KeyRange is an inclusive range of identifiers.
type KeyRange struct {
	From, To int64
}

// KeyRanges cuts the values of an Int64 column into consecutive ranges of
// about batch distinct values each that together cover every Int64. The cuts
// are approximate quantiles, which is enough: a range only bounds memory, and
// every value falls in exactly one range however the cuts land. table is a
// rendered, qualified table name.
func (db *DB) KeyRanges(ctx context.Context, table, column string, batch uint64) ([]KeyRange, error) {
	var distinct uint64
	count := fmt.Sprintf("SELECT uniq(%s) FROM %s", QuoteIdent(column), table)
	if err := db.QueryRow(ctx, count).Scan(&distinct); err != nil {
		return nil, fmt.Errorf("count keys of %s: %w", table, err)
	}
	batches := (distinct + batch - 1) / batch
	if batches <= 1 {
		return []KeyRange{{math.MinInt64, math.MaxInt64}}, nil
	}

	levels := make([]string, 0, batches-1)
	for i := uint64(1); i < batches; i++ {
		levels = append(levels, strconv.FormatFloat(float64(i)/float64(batches), 'f', -1, 64))
	}
	var cuts []int64
	split := fmt.Sprintf("SELECT arrayMap(x -> toInt64(x), quantilesDeterministic(%s)(%[2]s, toUInt64(%[2]s))) FROM %[3]s",
		strings.Join(levels, ", "), QuoteIdent(column), table)
	if err := db.QueryRow(ctx, split).Scan(&cuts); err != nil {
		return nil, fmt.Errorf("split keys of %s: %w", table, err)
	}
	slices.Sort(cuts)
	cuts = slices.Compact(cuts)

	ranges := make([]KeyRange, 0, len(cuts)+1)
	from := int64(math.MinInt64)
	for _, cut := range cuts {
		if cut == math.MinInt64 {
			continue
		}
		ranges = append(ranges, KeyRange{from, cut - 1})
		from = cut
	}
	return append(ranges, KeyRange{from, math.MaxInt64}), nil
}
