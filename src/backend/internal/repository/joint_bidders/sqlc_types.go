package jointbidders

import "github.com/QaraLabs/adalqarau/src/backend/internal/tools/sqlcutil"

func stringFromAny(value any) string {
	result := sqlcutil.AnyStringOrNil(value)
	if result == nil {
		return ""
	}

	return *result
}
