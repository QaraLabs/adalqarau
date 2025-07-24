package pagination

import "math"

// GetTotalPages calculates the total number of pages for pagination.
func GetTotalPages(totalCount int, limit int32) int {
	return int(math.Ceil(float64(totalCount) / float64(limit)))
}
