package syncing

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNormalizeAddressPart(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "leading Kazakhstan", in: "Республика Казахстан", want: ""},
		{name: "city abbreviation with dot", in: "г. Алматы", want: "алматы"},
		{name: "city abbreviation without dot", in: "г Алматы", want: "алматы"},
		{name: "city word", in: "город Астана", want: "астана"},
		{name: "Kazakh oblast", in: "Алматы облысы", want: "алматы облысы"},
		{
			name: "punctuation",
			in:   "Восточно-Казахстанская область",
			want: "восточно казахстанская область",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, normalizeAddressPart(tt.in))
		})
	}
}

func TestBuildSaveContractRegionMap(t *testing.T) {
	t.Parallel()

	repository := &IngestionStore{}
	regionMap := repository.buildSaveContractRegionMap([]regionAliasSet{
		{
			regionID: 42,
			aliases:  []string{" г. Тестовый регион "},
		},
	})

	assert.Equal(t, int32(42), regionMap[normalizeRegionAlias("г. Тестовый регион")])
	assert.Equal(t, int32(1), regionMap[normalizeRegionAlias("Астана қ.")])
}

func TestDetermineRegionID(t *testing.T) {
	t.Parallel()

	regionMap := testRegionMap()
	repository := &IngestionStore{}

	tests := []struct {
		name    string
		address string
		want    int32
	}{
		{
			name:    "leading Kazakhstan and city abbreviation",
			address: "Казахстан, г. Алматы, проспект Достык, 10",
			want:    2,
		},
		{name: "city word", address: "Республика Казахстан, город Астана, район Есиль", want: 1},
		{
			name:    "Kazakh oblast form",
			address: "Қазақстан Республикасы, Алматы облысы, Талғар қаласы",
			want:    7,
		},
		{
			name:    "full address substring",
			address: "050000, Республика Казахстан, Карагандинская область, г. Караганда, ул. Абая",
			want:    13,
		},
		{name: "KATO code only", address: "710000000", want: 1},
		{
			name:    "KATO code in address",
			address: "Казахстан, 631010000, Усть-Каменогорск, Кабанбай батыра",
			want:    9,
		},
		{name: "numeric only", address: "123456", want: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, repository.determineRegionID(tt.address, regionMap))
		})
	}
}

func TestDetermineRegionIDLocalityAliases(t *testing.T) {
	t.Parallel()

	regionMap := testRegionMap()
	repository := &IngestionStore{}

	tests := []struct {
		name    string
		address string
		want    int32
	}{
		{name: "Semey", address: "Казахстан, г. Семей, ул. Кабанбай батыра", want: 4},
		{name: "Kokshetau", address: "Казахстан, город Кокшетау, ул. Абая", want: 5},
		{name: "Taldykorgan", address: "Казахстан, Талдыкорган, мкр. Жастар", want: 11},
		{name: "Uralsk", address: "РК, г. Уральск, пр. Евразия", want: 12},
		{
			name:    "Petropavlovsk",
			address: "Казахстан, Петропавловск, ул. Конституции Казахстана",
			want:    18,
		},
		{name: "Zhezkazgan", address: "Қазақстан, Жезқазған қаласы, Алаш алаңы", want: 20},
		{name: "Jarkent", address: "Казахстан, г. Жаркент, Головацкого, 2", want: 11},
		{name: "Shubarkuduk", address: "Казахстан, Шубаркудук, Желтоксан, 5", want: 6},
		{
			name:    "South Kazakhstan old name",
			address: "Оңтүстік қазақстан облысы, ЖЕТЫСАЙ, М.Ауезова, 20",
			want:    19,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, repository.determineRegionID(tt.address, regionMap))
		})
	}
}

func testRegionMap() map[string]int32 {
	regionMap := map[string]int32{
		normalizeRegionAlias("г.Астана"):                       1,
		normalizeRegionAlias("г.Алматы"):                       2,
		normalizeRegionAlias("г.Шымкент"):                      3,
		normalizeRegionAlias("область Абай"):                   4,
		normalizeRegionAlias("Акмолинская область"):            5,
		normalizeRegionAlias("Актюбинская область"):            6,
		normalizeRegionAlias("Алматинская область"):            7,
		normalizeRegionAlias("Атырауская область"):             8,
		normalizeRegionAlias("Восточно-Казахстанская область"): 9,
		normalizeRegionAlias("Жамбылская область"):             10,
		normalizeRegionAlias("область Жетісу"):                 11,
		normalizeRegionAlias("Западно-Казахстанская область"):  12,
		normalizeRegionAlias("Карагандинская область"):         13,
		normalizeRegionAlias("Костанайская область"):           14,
		normalizeRegionAlias("Кызылординская область"):         15,
		normalizeRegionAlias("Мангистауская область"):          16,
		normalizeRegionAlias("Павлодарская область"):           17,
		normalizeRegionAlias("Северо-Казахстанская область"):   18,
		normalizeRegionAlias("Туркестанская область"):          19,
		normalizeRegionAlias("область Ұлытау"):                 20,
	}
	addCodeRegionAliases(regionMap)
	return regionMap
}
