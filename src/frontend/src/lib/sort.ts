import type { SortCriteriaInput } from "@/lib/api/proto";
import { SortOrder } from "@/lib/api/proto";

export function buildSortCriteria(
  sort: string,
  indicator: number,
): SortCriteriaInput[] | undefined {
  if (!sort) return undefined;
  const [field, order] = sort.split("::");
  return [
    {
      sortField: field,
      indicator,
      sortOrder: order === "ASC" ? SortOrder.ASC : SortOrder.DESC,
    },
  ];
}
