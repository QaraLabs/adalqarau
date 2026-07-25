package contract

type RegionBackfillResult struct {
	Scanned    int64
	Resolved   int64
	Updated    int64
	Unresolved int64
}
