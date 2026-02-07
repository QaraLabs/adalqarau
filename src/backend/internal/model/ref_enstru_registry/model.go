package ref_enstru_registry

import "time"

// RefEnstruRegistry represents a unique ENSTRU code in the registry.
type RefEnstruRegistry struct {
	ID            int64
	RefEnstruCode string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}
