package indicator

import "context"

// Processor defines the common interface for all indicator processors.
// Each indicator service implements this interface to process data from
// the contracts database and generate indicator-specific analysis.
type Processor interface {
	Process(ctx context.Context) error
}
