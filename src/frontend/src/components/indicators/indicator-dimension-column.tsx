import type { ColumnDef } from "@tanstack/react-table";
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

export function buildIndicatorDimensionColumn<TItem extends DimensionRow>({
  year,
  region,
  sort,
  onSortChange,
  regionLabels,
}: IndicatorDimensionColumnOptions): ColumnDef<TItem> | undefined {
  const mode = getIndicatorDimensionMode(year, region);
  if (mode === "hidden") return undefined;

  const sortable = (field: string, label: string) => (
    <SortableHeader field={field} sort={sort} onSort={onSortChange}>
      {label}
    </SortableHeader>
  );

  if (mode === "region") {
    return {
      id: "dimension",
      header: () => sortable("REGION", m.suspicious_contracts_region()),
      cell: ({ row }) => regionLabels[row.original.regionId ?? 0] ?? "—",
    };
  }

  if (mode === "year") {
    return {
      id: "dimension",
      header: () => sortable("YEAR", m.indicator_layout_year()),
      cell: ({ row }) => row.original.year || "—",
    };
  }

  return {
    id: "dimension",
    header: () => (
      <div className="flex items-center gap-1 whitespace-nowrap">
        {sortable("YEAR", m.indicator_layout_year())}
        <span>/</span>
        {sortable("REGION", m.suspicious_contracts_region())}
      </div>
    ),
    cell: ({ row }) => (
      <div className="whitespace-nowrap">
        <p>{row.original.year || "—"}</p>
        <p className="text-xs text-muted-foreground">
          {regionLabels[row.original.regionId ?? 0] ?? "—"}
        </p>
      </div>
    ),
  };
}
