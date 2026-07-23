package export

type AccessScope struct {
	UserID        int32
	Login         string
	AdminOverride bool
	AllRegions    bool
	RegionIDs     []int32
	E2ERunID      string
}
