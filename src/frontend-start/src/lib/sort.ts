import type { SortCriteriaInput } from "@/shared/api/proto";
import { SortOrder } from "@/shared/api/proto";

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
