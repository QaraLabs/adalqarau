import type { SortCriteriaInput } from "@/lib/api/proto";
import { SortOrder } from "@/lib/api/proto";
import { PRODUCT_INDICATORS } from "@/lib/product-catalog";

export function buildSortCriteria(
  sort: string,
  indicator: number,
): SortCriteriaInput | undefined {
  if (!sort) return undefined;
  const [field, order] = sort.split("::");
  return {
    sortField: field,
    indicator,
    sortOrder: order === "ASC" ? SortOrder.ASC : SortOrder.DESC,
  };
}

/**
 * The sort of an indicator table for its export. The two enums number the
 * indicators differently, so the export value is translated here.
 */
export function buildExportSort(
  sort: string,
  unloadIndicator: number,
): SortCriteriaInput | undefined {
  const indicator = PRODUCT_INDICATORS.find(
    (item) => item.unloadIndicator === unloadIndicator,
  );
  return indicator && buildSortCriteria(sort, indicator.sortIndicator);
}
