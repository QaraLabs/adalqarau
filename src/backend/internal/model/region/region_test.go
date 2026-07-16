package region_test

import (
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	"github.com/stretchr/testify/assert"
)

func TestRegion_String_And_IsValid(t *testing.T) {
	t.Parallel()

	// Known region
	assert.Equal(t, "Астана", region.Astana.String())
	assert.True(t, region.Astana.IsValid())

	// Unknown region value
	unknown := region.Region(9999)
	assert.Equal(t, "Неизвестный регион", unknown.String())
	assert.False(t, unknown.IsValid())
}

func TestRegion_ProtoConversions(t *testing.T) {
	t.Parallel()
	r := region.Almaty
	pr := r.ToProto()
	assert.Equal(t, pb.Region_REGION_ALMATY, pr)
	r2 := region.FromProto(pr)
	assert.Equal(t, r, r2)
}

func TestRegion_Int32Conversions(t *testing.T) {
	t.Parallel()
	r := region.Karaganda
	i := r.ToInt32()
	assert.Equal(t, int32(r), i)
	r2 := region.FromInt32(i)
	assert.Equal(t, r, r2)
}

func TestRegions_Helpers(t *testing.T) {
	t.Parallel()
	regs := region.Regions{region.Astana, region.Almaty, region.Shymkent}
	assert.True(t, regs.HasRegion(region.Almaty))
	assert.False(t, regs.HasRegion(region.Aktobe))

	strs := regs.Strings()
	assert.Contains(t, strs, region.Almaty.String())

	ints := regs.ToInt32s()
	assert.Equal(
		t,
		[]int32{int32(region.Astana), int32(region.Almaty), int32(region.Shymkent)},
		ints,
	)
	assert.Equal(t, []int64{1, 2, 3}, regs.ToInt64s())

	filterIDs, hasAllAccess := regs.AccessFilterInt64s()
	assert.False(t, hasAllAccess)
	assert.Equal(t, []int64{1, 2, 3}, filterIDs)

	filterIDs, hasAllAccess = region.Regions{region.Unspecified}.AccessFilterInt64s()
	assert.True(t, hasAllAccess)
	assert.Nil(t, filterIDs)

	filterIDs, hasAllAccess = region.Regions{}.AccessFilterInt64s()
	assert.True(t, hasAllAccess)
	assert.Nil(t, filterIDs)

	filterIDs32, hasAllAccess := regs.AccessFilterInt32s()
	assert.False(t, hasAllAccess)
	assert.Equal(t, []int32{1, 2, 3}, filterIDs32)

	filterIDs32, hasAllAccess = region.Regions{region.Unspecified}.AccessFilterInt32s()
	assert.True(t, hasAllAccess)
	assert.Nil(t, filterIDs32)

	filterIDs32, hasAllAccess = region.Regions{}.AccessFilterInt32s()
	assert.True(t, hasAllAccess)
	assert.Nil(t, filterIDs32)

	resolved, err := regs.ResolveRequestedInt32s([]int32{1, 3})
	assert.NoError(t, err)
	assert.Equal(t, []int{1, 3}, resolved)

	resolved, err = regs.ResolveRequestedInt32s(nil)
	assert.NoError(t, err)
	assert.Equal(t, []int{1, 2, 3}, resolved)

	_, err = regs.ResolveRequestedInt32s([]int32{6})
	assert.Error(t, err)

	resolved, err = region.Regions{region.Unspecified}.ResolveRequestedInt32s([]int32{1, 3})
	assert.NoError(t, err)
	assert.Equal(t, []int{1, 3}, resolved)

	resolved, err = region.Regions{region.Unspecified}.ResolveRequestedInt32s([]int32{0})
	assert.NoError(t, err)
	assert.Empty(t, resolved)

	_, err = regs.ResolveRequestedInt32s([]int32{0})
	assert.Error(t, err)
	_, err = region.Regions{region.Unspecified}.ResolveRequestedInt32s([]int32{999})
	assert.Error(t, err)

	// FromInt32s
	back := region.FromInt32s(ints)
	assert.Equal(t, regs, back)

	// ToProto and FromProtoSlice
	prs := regs.ToProto()
	back2 := region.FromProtoSlice(prs)
	assert.Equal(t, regs, back2)
}
