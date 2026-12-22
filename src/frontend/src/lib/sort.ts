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
 * indicators differently, and the export service ignores a sort that names
 * another indicator, so the export value is translated here. The service has
 * no sortable fields for the signals of the shared list page and rejects any
 * sort of them; those exports use the server order.
 */
export function buildExportSort(
  sort: string,
  unloadIndicator: number,
): SortCriteriaInput | undefined {
  const indicator = PRODUCT_INDICATORS.find(
    (item) => item.unloadIndicator === unloadIndicator,
  );
  if (!indicator || indicator.route === "/indicators/roadmap-signals") {
    return undefined;
  }
  return buildSortCriteria(sort, indicator.sortIndicator);
}
