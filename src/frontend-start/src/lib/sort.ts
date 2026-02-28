import { SortOrder } from "@/gen/shared/v1/shared_pb";

export function buildSortCriteria(sort: string, indicator: number) {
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
