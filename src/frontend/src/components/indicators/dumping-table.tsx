import type { MinimalDumpingContract } from "@proto/indicators/v1/minimal_dumping_pb";
import type { SuperDumpingContract } from "@proto/indicators/v1/super_dumping_pb";
import { formatCurrency } from "@/lib/formatters";
import { localizedName, localizedTradeMethod } from "@/lib/localized-domain";
import { getLocale } from "@/paraglide/runtime.js";
import type { DataTableColumnDef } from "../ui/data-table";
import { DataTable } from "../ui/data-table";
import { BinLabel } from "./bin-label";
import { ContractLink } from "./contract-link";
import { useIndicatorCopy } from "./indicator-copy";
import { buildIndicatorDimensionColumns } from "./indicator-dimension-column";
import { SortableHeader } from "./sortable-header";

type DumpingContract = MinimalDumpingContract | SuperDumpingContract;

export function DumpingTable({
  items,
  year,
  region,
  sort,
  regionLabels,
  onSortChange,
}: {
  items: DumpingContract[];
  year: number | "all" | undefined;
  region: number | undefined;
  sort: string;
  regionLabels: Record<number, string>;
  onSortChange: (sort: string) => void;
}) {
  const copy = useIndicatorCopy();
  const locale = getLocale();
  const columns: DataTableColumnDef<DumpingContract>[] = [
    {
      id: "id",
      header: () => (
        <SortableHeader field="ID" sort={sort} onSort={onSortChange}>
          ID
        </SortableHeader>
      ),
      cell: ({ row }) => <ContractLink id={row.original.id} />,
      meta: {
        headerClassName: "w-20 whitespace-nowrap",
        cellClassName:
          "font-mono text-xs whitespace-nowrap text-muted-foreground",
      },
    },
    ...buildIndicatorDimensionColumns<DumpingContract>({
      year: year === "all" ? undefined : year,
      region,
      sort,
      onSortChange,
      regionLabels,
    }),
    {
      id: "customer",
      header: copy.customer,
      meta: {
        headerClassName: "w-[300px]",
        cellClassName: "w-[300px] max-w-[300px] whitespace-normal",
      },
      cell: ({ row }) => {
        const name = localizedName(row.original.customer, locale);
        return (
          <>
            <p className="text-sm leading-5 break-words">{name || "—"}</p>
            {row.original.customer?.bin ? (
              <BinLabel bin={row.original.customer.bin} name={name} linkable />
            ) : null}
          </>
        );
      },
    },
    {
      id: "supplier",
      header: copy.supplier,
      meta: {
        headerClassName: "w-[260px]",
        cellClassName: "w-[260px] max-w-[260px] whitespace-normal",
      },
      cell: ({ row }) => {
        const name = localizedName(row.original.supplier, locale);
        return (
          <>
            <p className="text-sm leading-5 break-words">{name || "—"}</p>
            {row.original.supplier?.bin ? (
              <BinLabel bin={row.original.supplier.bin} name={name} linkable />
            ) : null}
          </>
        );
      },
    },
    {
      id: "totalPlannedSum",
      header: () => (
        <SortableHeader
          field="TOTAL_PLANNED_SUM"
          sort={sort}
          onSort={onSortChange}
          className="justify-end"
        >
          {copy.plannedSum}
        </SortableHeader>
      ),
      cell: ({ row }) => formatCurrency(row.original.totalPlannedSum),
      meta: {
        headerClassName: "text-right whitespace-nowrap",
        cellClassName: "text-right text-sm font-medium whitespace-nowrap",
      },
    },
    {
      id: "totalContractSum",
      header: () => (
        <SortableHeader
          field="TOTAL_CONTRACT_SUM"
          sort={sort}
          onSort={onSortChange}
          className="justify-end"
        >
          {copy.sum}
        </SortableHeader>
      ),
      cell: ({ row }) => formatCurrency(row.original.totalContractSum),
      meta: {
        headerClassName: "text-right whitespace-nowrap",
        cellClassName: "text-right text-sm font-medium whitespace-nowrap",
      },
    },
    {
      id: "dumpingPercentage",
      header: () => (
        <SortableHeader
          field="DUMPING_PERCENTAGE"
          sort={sort}
          onSort={onSortChange}
          className="justify-end"
        >
          {copy.dumping}
        </SortableHeader>
      ),
      cell: ({ row }) => (
        <span className="text-sm font-medium text-destructive">
          -{row.original.dumpingPercentage.toFixed(1)}%
        </span>
      ),
      meta: {
        headerClassName: "text-right whitespace-nowrap",
        cellClassName: "text-right",
      },
    },
    {
      id: "procurementMethod",
      header: copy.procurementMethod,
      cell: ({ row }) => localizedTradeMethod(row.original, locale) || "—",
      meta: {
        headerClassName: "w-[220px]",
        cellClassName:
          "w-[220px] max-w-[220px] text-xs leading-5 break-words text-muted-foreground",
      },
    },
  ];

  return (
    <DataTable
      columns={columns}
      data={items}
      getRowId={(item) => String(item.id)}
      emptyMessage={copy.noData}
    />
  );
}
