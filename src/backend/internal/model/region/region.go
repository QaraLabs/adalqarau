package region

import (
	pb "github.com/DACA-Project/daca/src/backend/internal/pb/shared/v1"
)

// Region represents a Kazakhstan region or city.
type Region pb.Region

const (
	Unspecified     = Region(pb.Region_REGION_UNSPECIFIED)
	Astana          = Region(pb.Region_REGION_ASTANA)
	Almaty          = Region(pb.Region_REGION_ALMATY)
	Shymkent        = Region(pb.Region_REGION_SHYMKENT)
	Abai            = Region(pb.Region_REGION_ABAI)
	Akmola          = Region(pb.Region_REGION_AKMOLA)
	Aktobe          = Region(pb.Region_REGION_AKTOBE)
	AlmatyRegion    = Region(pb.Region_REGION_ALMATY_REGION)
	Atyrau          = Region(pb.Region_REGION_ATYRAU)
	EastKazakhstan  = Region(pb.Region_REGION_EAST_KAZAKHSTAN)
	Zhambyl         = Region(pb.Region_REGION_ZHAMBYL)
	Jetisu          = Region(pb.Region_REGION_JETISU)
	WestKazakhstan  = Region(pb.Region_REGION_WEST_KAZAKHSTAN)
	Karaganda       = Region(pb.Region_REGION_KARAGANDA)
	Kostanay        = Region(pb.Region_REGION_KOSTANAY)
	Kyzylorda       = Region(pb.Region_REGION_KYZYLORDA)
	Mangystau       = Region(pb.Region_REGION_MANGYSTAU)
	Pavlodar        = Region(pb.Region_REGION_PAVLODAR)
	NorthKazakhstan = Region(pb.Region_REGION_NORTH_KAZAKHSTAN)
	Turkestan       = Region(pb.Region_REGION_TURKESTAN)
	Ulytau          = Region(pb.Region_REGION_ULYTAU)
)

// GetAllRegionsIDs returns all Region IDs.
func GetAllRegionsIDs() []int32 {
	return []int32{
		int32(Unspecified),
		int32(Astana),
		int32(Almaty),
		int32(Shymkent),
		int32(Abai),
		int32(Akmola),
		int32(Aktobe),
		int32(AlmatyRegion),
		int32(Atyrau),
		int32(EastKazakhstan),
		int32(Zhambyl),
		int32(Jetisu),
		int32(WestKazakhstan),
		int32(Karaganda),
		int32(Kostanay),
		int32(Kyzylorda),
		int32(Mangystau),
		int32(Pavlodar),
		int32(NorthKazakhstan),
		int32(Turkestan),
		int32(Ulytau),
	}
}

// regionNames maps Region enum values to their Russian names.
var regionNames = map[Region]string{ //nolint:gochecknoglobals // игнорируем, так как мапа для поиска по регионам
	Unspecified:     "REGION_UNSPECIFIED",
	Astana:          "Астана",
	Almaty:          "Алматы",
	Shymkent:        "Шымкент",
	Abai:            "Абайская область",
	Akmola:          "Акмолинская область",
	Aktobe:          "Актюбинская область",
	AlmatyRegion:    "Алматинская область",
	Atyrau:          "Атырауская область",
	EastKazakhstan:  "Восточно-Казахстанская область",
	Zhambyl:         "Жамбылская область",
	Jetisu:          "Жетысуская область",
	WestKazakhstan:  "Западно-Казахстанская область",
	Karaganda:       "Карагандинская область",
	Kostanay:        "Костанайская область",
	Kyzylorda:       "Кызылординская область",
	Mangystau:       "Мангистауская область",
	Pavlodar:        "Павлодарская область",
	NorthKazakhstan: "Северо-Казахстанская область",
	Turkestan:       "Туркестанская область",
	Ulytau:          "Улытауская область",
}

// String returns the Russian name of the region.
func (r Region) String() string {
	if name, ok := regionNames[r]; ok {
		return name
	}
	return "Неизвестный регион"
}

// IsValid checks if the region is a valid enum value.
func (r Region) IsValid() bool {
	_, ok := regionNames[r]
	return ok
}

// FromProto converts protobuf Region to model Region.
func FromProto(pbRegion pb.Region) Region {
	return Region(pbRegion)
}

// ToProto converts model Region to protobuf Region.
func (r Region) ToProto() pb.Region {
	return pb.Region(r)
}

// FromInt32 converts int32 to Region for backward compatibility.
func FromInt32(value int32) Region {
	return Region(value)
}

// ToInt32 converts Region to int32 for database storage.
func (r Region) ToInt32() int32 {
	return int32(r)
}

// Regions represents a collection of regions.
type Regions []Region

// HasRegion checks if the collection contains a specific region.
func (regions Regions) HasRegion(region Region) bool {
	for _, r := range regions {
		if r == region {
			return true
		}
	}
	return false
}

// Strings returns the string representations of all regions.
func (regions Regions) Strings() []string {
	result := make([]string, len(regions))
	for i, region := range regions {
		result[i] = region.String()
	}
	return result
}

// ToInt32s converts regions to int32 slice for database storage.
func (regions Regions) ToInt32s() []int32 {
	result := make([]int32, len(regions))
	for i, region := range regions {
		result[i] = region.ToInt32()
	}
	return result
}

// ToProto converts regions to protobuf format.
func (regions Regions) ToProto() []pb.Region {
	result := make([]pb.Region, len(regions))
	for i, region := range regions {
		result[i] = region.ToProto()
	}
	return result
}

// FromInt32s creates Regions from int32 slice.
func FromInt32s(values []int32) Regions {
	regions := make(Regions, len(values))
	for i, value := range values {
		regions[i] = FromInt32(value)
	}
	return regions
}

// FromProtoSlice creates Regions from protobuf slice.
func FromProtoSlice(pbRegions []pb.Region) Regions {
	regions := make(Regions, len(pbRegions))
	for i, pbRegion := range pbRegions {
		regions[i] = FromProto(pbRegion)
	}
	return regions
}
