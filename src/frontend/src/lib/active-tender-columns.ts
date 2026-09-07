import type { ActiveTenderItem } from "@proto/active_tenders/v1/active_tenders_pb";

export function activeTenderColumns(items: readonly ActiveTenderItem[]) {
  return {
    name:
      items.length === 0 ||
      items.some((item) => item.nameRu.trim() || item.nameKk.trim()),
    enstru: items.length === 0 || items.some((item) => item.enstruCode.trim()),
    averagePrice:
      items.length === 0 ||
      items.some((item) => item.historicalAveragePrice != null),
  };
}
