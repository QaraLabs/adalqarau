package export

import (
	"errors"
	"fmt"
	"math"
)

// Pagination constants.
const (
	// DefaultLimit is the default number of items per page when none is specified.
	DefaultLimit = 20
	// MaxLimit is the maximum allowed items per page to protect database performance.
	MaxLimit = 1000
	// MinLimit is the minimum allowed items per page.
	MinLimit = 1
	// DefaultPage is the default page number when none is specified.
	DefaultPage = 1
)

var ErrPaginationOffsetOverflow = errors.New("pagination offset exceeds database limit")

// Pagination contains normalized, database-safe list pagination values.
type Pagination struct {
	Page   int32
	Limit  int32
	Offset int32
}

// NormalizePagination applies the public pagination contract and calculates the
// offset with a wider integer before converting it to the database parameter.
func NormalizePagination(page, limit int32) (Pagination, error) {
	if page < DefaultPage {
		page = DefaultPage
	}
	if limit < MinLimit {
		limit = DefaultLimit
	} else if limit > MaxLimit {
		limit = MaxLimit
	}

	offset, err := CalculateOffset(page, limit)
	if err != nil {
		return Pagination{}, err
	}

	return Pagination{Page: page, Limit: limit, Offset: offset}, nil
}

// CalculateOffset computes a database-safe offset for an already normalized
// page and limit. It is also used by export endpoints with a larger limit cap.
func CalculateOffset(page, limit int32) (int32, error) {
	offset := int64(page-1) * int64(limit)
	if offset > math.MaxInt32 {
		return 0, fmt.Errorf(
			"%w: page=%d limit=%d offset=%d",
			ErrPaginationOffsetOverflow,
			page,
			limit,
			offset,
		)
	}
	return int32(offset), nil
}
