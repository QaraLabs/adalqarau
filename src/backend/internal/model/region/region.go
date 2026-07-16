package region

import (
	"fmt"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	"github.com/samber/lo"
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

// AllConcreteRegions returns all selectable Kazakhstan regions and cities.
func AllConcreteRegions() Regions {
	return Regions{
		Astana,
		Almaty,
		Shymkent,
		Abai,
		Akmola,
		Aktobe,
		AlmatyRegion,
		Atyrau,
		EastKazakhstan,
		Zhambyl,
		Jetisu,
		WestKazakhstan,
		Karaganda,
		Kostanay,
		Kyzylorda,
		Mangystau,
		Pavlodar,
		NorthKazakhstan,
		Turkestan,
		Ulytau,
	}
}

// String returns the Russian name of the region.
func (r Region) String() string {
	switch r {
	case Unspecified:
		return "REGION_UNSPECIFIED"
	case Astana:
		return "Астана"
	case Almaty:
		return "Алматы"
	case Shymkent:
		return "Шымкент"
	case Abai:
		return "Абайская область"
	case Akmola:
		return "Акмолинская область"
	case Aktobe:
		return "Актюбинская область"
	case AlmatyRegion:
		return "Алматинская область"
	case Atyrau:
		return "Атырауская область"
	case EastKazakhstan:
		return "Восточно-Казахстанская область"
	case Zhambyl:
		return "Жамбылская область"
	case Jetisu:
		return "Жетысуская область"
	case WestKazakhstan:
		return "Западно-Казахстанская область"
	case Karaganda:
		return "Карагандинская область"
	case Kostanay:
		return "Костанайская область"
	case Kyzylorda:
		return "Кызылординская область"
	case Mangystau:
		return "Мангистауская область"
	case Pavlodar:
		return "Павлодарская область"
	case NorthKazakhstan:
		return "Северо-Казахстанская область"
	case Turkestan:
		return "Туркестанская область"
	case Ulytau:
		return "Улытауская область"
	}

	return "Неизвестный регион"
}

// IsValid checks if the region is a valid enum value.
func (r Region) IsValid() bool {
	return r.String() != "Неизвестный регион"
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
	return lo.Contains(regions, region)
}

// Strings returns the string representations of all regions.
func (regions Regions) Strings() []string {
	return lo.Map(regions, func(r Region, _ int) string { return r.String() })
}

// ToInt32s converts regions to int32 slice for database storage.
func (regions Regions) ToInt32s() []int32 {
	return lo.Map(regions, func(r Region, _ int) int32 { return r.ToInt32() })
}

func (regions Regions) ToInt64s() []int64 {
	return lo.Map(regions, func(r Region, _ int) int64 { return int64(r.ToInt32()) })
}

func (regions Regions) AccessFilterInt64s() ([]int64, bool) {
	if len(regions) == 0 || regions.HasRegion(Unspecified) {
		return nil, true
	}

	return regions.ToInt64s(), false
}

func (regions Regions) AccessFilterInt32s() ([]int32, bool) {
	if len(regions) == 0 || regions.HasRegion(Unspecified) {
		return nil, true
	}

	return regions.ToInt32s(), false
}

func (regions Regions) ResolveRequestedInt32s(requested []int32) ([]int, error) {
	const op = "region.Regions.ResolveRequestedInt32s"

	assigned, hasAllAccess := regions.AccessFilterInt32s()
	if len(requested) == 0 {
		return lo.Map(assigned, func(id int32, _ int) int { return int(id) }), nil
	}

	resolved := make([]int, 0, len(requested))
	for _, requestedRegion := range requested {
		requestedValue := FromInt32(requestedRegion)
		if !requestedValue.IsValid() || requestedValue == Unspecified {
			if requestedValue == Unspecified && hasAllAccess && len(requested) == 1 {
				return []int{}, nil
			}
			return nil, fmt.Errorf("%s: region access denied", op)
		}
		if !hasAllAccess && !regions.HasRegion(requestedValue) {
			return nil, fmt.Errorf("%s: region access denied", op)
		}
		resolved = append(resolved, int(requestedRegion))
	}

	return resolved, nil
}

// ToProto converts regions to protobuf format.
func (regions Regions) ToProto() []pb.Region {
	return lo.Map(regions, func(r Region, _ int) pb.Region { return r.ToProto() })
}

func NameByID(id int32) string {
	names := [...]string{
		1:  "г. Астана",
		2:  "г. Алматы",
		3:  "г. Шымкент",
		4:  "Область Абай",
		5:  "Акмолинская обл.",
		6:  "Актюбинская обл.",
		7:  "Алматинская обл.",
		8:  "Атырауская обл.",
		9:  "ВКО",
		10: "Жамбылская обл.",
		11: "Жетісу",
		12: "ЗКО",
		13: "Карагандинская обл.",
		14: "Костанайская обл.",
		15: "Кызылординская обл.",
		16: "Мангистауская обл.",
		17: "Павлодарская обл.",
		18: "СКО",
		19: "Туркестанская обл.",
		20: "Ұлытау",
	}
	if id >= 1 && int(id) < len(names) {
		return names[id]
	}
	return ""
}

// FromInt32s creates Regions from int32 slice.
func FromInt32s(values []int32) Regions {
	return lo.Map(values, func(v int32, _ int) Region { return FromInt32(v) })
}

// FromProtoSlice creates Regions from protobuf slice.
func FromProtoSlice(pbRegions []pb.Region) Regions {
	return lo.Map(pbRegions, func(r pb.Region, _ int) Region { return FromProto(r) })
}
