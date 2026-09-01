import type { DataTableColumnDef } from "@/components/ui/data-table";
import { m } from "@/paraglide/messages.js";
import { SortableHeader } from "./sortable-header";

type DimensionRow = {
  year?: number;
  regionId?: number;
};

interface IndicatorDimensionColumnOptions {
  year?: number;
  region?: number;
  sort: string;
  onSortChange: (sort: string) => void;
  regionLabels: Record<number, string>;
}

export function getIndicatorDimensionMode(year?: number, region?: number) {
  if (year && region) return "hidden";
  if (year) return "region";
  if (region) return "year";
  return "year-region";
}

export function buildIndicatorDimensionColumns<TItem extends DimensionRow>({
  year,
  region,
  sort,
  onSortChange,
  regionLabels,
}: IndicatorDimensionColumnOptions): DataTableColumnDef<TItem>[] {
  const mode = getIndicatorDimensionMode(year, region);
  if (mode === "hidden") return [];

  const sortable = (field: string, label: string) => (
    <SortableHeader field={field} sort={sort} onSort={onSortChange}>
      {label}
    </SortableHeader>
  );

  if (mode === "region") {
    return [
      {
        id: "dimension",
        header: () => sortable("REGION", m.suspicious_contracts_region()),
        cell: ({ row }) => regionLabels[row.original.regionId ?? 0] ?? "—",
        meta: {
          headerClassName: "min-w-40",
          cellClassName: "max-w-56 whitespace-normal",
        },
      },
    ];
  }

  if (mode === "year") {
    return [
      {
        id: "dimension",
        header: () => sortable("YEAR", m.indicator_layout_year()),
        cell: ({ row }) => row.original.year || "—",
        meta: {
          headerClassName: "w-24",
          cellClassName: "whitespace-nowrap",
        },
      },
    ];
  }

  return [
    {
      id: "year",
      header: () => sortable("YEAR", m.indicator_layout_year()),
      cell: ({ row }) => row.original.year || "—",
      meta: {
        headerClassName: "w-24",
        cellClassName: "whitespace-nowrap",
      },
    },
    {
      id: "region",
      header: () => sortable("REGION", m.suspicious_contracts_region()),
      cell: ({ row }) => regionLabels[row.original.regionId ?? 0] ?? "—",
      meta: {
        headerClassName: "min-w-40",
        cellClassName: "max-w-56 whitespace-normal",
      },
    },
  ];
}
