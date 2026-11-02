package protomapping

import (
	"math"

	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
)

// PageDescriptor builds the public page metadata for total matching rows. Counts
// stay int64 up to here because the descriptor's fields are int32: a count past
// MaxInt32 saturates there rather than wrapping into a negative number.
func PageDescriptor(page, limit int32, total int64) *pbshared.PageDescriptor {
	return &pbshared.PageDescriptor{
		CurrentPage:  page,
		TotalPages:   saturateInt32(totalPages(total, limit)),
		TotalCount:   saturateInt32(total),
		CurrentLimit: limit,
	}
}

func totalPages(total int64, limit int32) int64 {
	if total <= 0 || limit <= 0 {
		return 0
	}
	pages := total / int64(limit)
	if total%int64(limit) != 0 {
		pages++
	}
	return pages
}

func saturateInt32(value int64) int32 {
	return int32(min(value, math.MaxInt32))
}
