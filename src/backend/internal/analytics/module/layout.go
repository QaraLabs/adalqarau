package module

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/chdb"
)

// Outdated reports whether a build lacks a table or column that modules
// declare. Builds outlive the release that computed them, so after a release
// or a rollback the published build can have the layout of other code.
//
// The declarations are compared with what the build holds, so there is no
// version number to maintain. In return, a column whose type or meaning
// changes needs a new name.
func Outdated(ctx context.Context, db *chdb.DB, buildID string, modules []Module) (bool, error) {
	var stored []struct {
		Table  string `ch:"table"`
		Column string `ch:"name"`
	}
	if err := db.Select(ctx, &stored, "SELECT table, name FROM system.columns WHERE database = ?", db.BuildDatabase(buildID)); err != nil {
		return false, fmt.Errorf("read the layout of build %s: %w", buildID, err)
	}
	type column struct{ table, name string }
	present := make(map[column]bool, len(stored))
	for _, row := range stored {
		present[column{row.Table, row.Column}] = true
	}
	for _, m := range modules {
		for _, table := range m.Tables {
			if table.InBase {
				continue
			}
			for _, declared := range table.Columns {
				if !present[column{table.Name, declared.Name}] {
					return true, nil
				}
			}
		}
	}
	return false, nil
}
