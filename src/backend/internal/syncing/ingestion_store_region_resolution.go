package syncing

import (
	"regexp"
	"sort"
	"strings"
)

type regionAliasSet struct {
	regionID int32
	aliases  []string
}

var regionAliasCleanup = regexp.MustCompile(`[^0-9a-zа-яәғқңөұүһіё]+`)

var regionAliasesByID = map[int32][]string{
	1: {
		"г.Астана",
		"г.Нур-Султан",
		"Астана",
		"Г.АСТАНА",
		"Астана қ.",
		"710000000",
	},
	2: {
		"г.Алматы",
		"Г.АЛМАТЫ",
		"Алматы",
		"Алматы қ.",
		"750000000",
	},
	3: {
		"г.Шымкент",
		"Шымкент",
	},
	4: {
		"область Абай",
		"Абайская область",
		"Абай облысы",
		"Семей",
		"Семипалатинск",
		"632810000",
	},
	5: {
		"Акмолинская область",
		"Ақмола облысы",
		"г. Кокшетау",
		"Кокшетау",
		"Көкшетау",
		"г. АТБАСАР",
		"Атбасар",
		"Жаксы",
		"Щучинск",
		"Степногорск",
		"111810000",
	},
	6: {
		"Актюбинская область",
		"Ақтөбе облысы",
		"Актөбе облысы",
		"г. Шубаркудук",
		"Шубаркудук",
		"Шұбарқұдық",
		"Актобе",
		"Ақтөбе",
		"151010000",
	},
	7: {
		"Алматинская область",
		"Алматы облысы",
		"Конаев",
		"Қонаев",
		"Талгар",
		"Есик",
		"Есік",
		"Отеген батыр",
	},
	8: {
		"Атырау",
		"Атырауская область",
		"Атырау облысы",
		"231010000",
	},
	9: {
		"Восточно-Казахстанская область",
		"Шығыс Қазақстан облысы",
		"Самарское",
		"Усть-Каменогорск",
		"Оскемен",
		"Өскемен",
		"Риддер",
		"631010000",
	},
	10: {
		"Жамбылская область",
		"Жамбыл облысы",
		"Тараз",
		"311010000",
	},
	11: {
		"область Жетісу",
		"Жетісу облысы",
		"Жетысуская область",
		"Талдыкорган",
		"Жаркент",
		"191010000",
	},
	12: {
		"Западно-Казахстанская область",
		"Батыс Қазақстан облысы",
		"Уральск",
		"Орал",
		"Подстепный",
		"Подстепное",
		"271010000",
	},
	13: {
		"Карагандинская область",
		"Қарағанды облысы",
		"Караганда",
		"Қарағанды",
		"Темиртау",
		"Балхаш",
		"351010000",
	},
	14: {
		"Костанайская область",
		"Қостанай облысы",
		"Костанай",
		"Қостанай",
		"Рудный",
		"391010000",
	},
	15: {
		"Кызылординская область",
		"Қызылорда облысы",
		"Кызылорда",
		"Қызылорда",
		"431010000",
	},
	16: {
		"Мангистауская область",
		"Маңғыстау облысы",
		"Маңғысыстау облысы",
		"Актау",
		"Ақтау",
		"Жанаозен",
		"471010000",
	},
	17: {
		"Павлодарская область",
		"Павлодар облысы",
		"Павлодар",
		"Аксу",
		"Экибастуз",
		"Щербакты",
		"Шарбакты",
		"551010000",
	},
	18: {
		"Северо-Казахстанская область",
		"Солтүстік Қазақстан облысы",
		"Петропавловск",
		"Петропавл",
		"Тайынша",
		"591010000",
	},
	19: {
		"Туркестанская область",
		"Түркістан облысы",
		"Южно-Казахстанская область",
		"Оңтүстік Қазақстан облысы",
		"Оңтүстік казахстан облысы",
		"Туркестан",
		"Түркістан",
		"Жетысай",
		"Жетісай",
		"Шардара",
		"Ленгер",
		"511010000",
	},
	20: {
		"область Ұлытау",
		"Улытауская область",
		"Ұлытау облысы",
		"Жезказган",
		"Жезқазған",
	},
}

func addCodeRegionAliases(regionMap map[string]int32) {
	for regionID, aliases := range regionAliasesByID {
		for _, alias := range aliases {
			normalizedAlias := normalizeRegionAlias(alias)
			if normalizedAlias != "" {
				regionMap[normalizedAlias] = regionID
			}
		}
	}
}

func (r *IngestionStore) buildSaveContractRegionMap(regions []regionAliasSet) map[string]int32 {
	regionMap := make(map[string]int32)
	for _, region := range regions {
		for _, alias := range region.aliases {
			normalizedAlias := normalizeRegionAlias(alias)
			if normalizedAlias != "" {
				regionMap[normalizedAlias] = region.regionID
			}
		}
	}
	addCodeRegionAliases(regionMap)
	return regionMap
}

func normalizeRegionAlias(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	value = strings.ReplaceAll(value, "ё", "е")
	value = regionAliasCleanup.ReplaceAllString(value, " ")
	return strings.Join(strings.Fields(value), " ")
}

func splitAddressParts(address string) []string {
	rawParts := strings.Split(address, ",")
	parts := make([]string, 0, len(rawParts))
	for _, rawPart := range rawParts {
		part := normalizeAddressPart(rawPart)
		if part != "" && !isNumeric(part) {
			parts = append(parts, part)
		}
	}
	return parts
}

func normalizeAddressPart(value string) string {
	part := normalizeRegionAlias(value)
	for {
		next := stripAddressPartPrefix(part)
		if next == part {
			return part
		}
		part = next
	}
}

func stripAddressPartPrefix(part string) string {
	for _, prefix := range []string{
		"республика казахстан",
		"рк",
		"казахстан",
		"город",
		"г",
	} {
		part = strings.TrimSpace(strings.TrimPrefix(part, prefix+" "))
		if part == prefix {
			return ""
		}
	}
	return part
}

func sortedLongRegionAliases(regionMap map[string]int32) []string {
	type aliasLen struct {
		alias string
		runes int
	}
	items := make([]aliasLen, 0, len(regionMap))
	for alias := range regionMap {
		n := len([]rune(alias))
		if n >= 4 {
			items = append(items, aliasLen{alias: alias, runes: n})
		}
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].runes != items[j].runes {
			return items[i].runes > items[j].runes
		}
		return items[i].alias < items[j].alias
	})
	aliases := make([]string, len(items))
	for i, item := range items {
		aliases[i] = item.alias
	}
	return aliases
}

func findRegionIDInAddressWithAliases(address string, regionMap map[string]int32, aliases []string) int32 {
	paddedAddress := " " + address + " "
	for _, alias := range aliases {
		if strings.Contains(paddedAddress, " "+alias+" ") {
			return regionMap[alias]
		}
	}
	return 0
}
