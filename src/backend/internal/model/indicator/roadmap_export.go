package indicator

type RoadmapExportRow struct {
	ID           int64
	EvidenceKey  string
	Evidence     string
	CustomerBIN  string
	SupplierBIN  string
	Year         int32
	RegionID     int32
	CalculatedAt string
}
