import type { ColumnDef } from "@tanstack/react-table";
import { ContractIdsDialog } from "@/components/indicators/contract-ids-dialog";
import { buildIndicatorDimensionColumns } from "@/components/indicators/indicator-dimension-column";
import { SortableHeader } from "@/components/indicators/sortable-header";
import { TruCodeLabel } from "@/components/indicators/tru-code-label";
import { DataTable } from "@/components/ui/data-table";
import type {
  RoadmapIndicator,
  RoadmapSignal,
} from "@/lib/api/indicators/roadmap-signals";
import { useRegionLabels } from "@/lib/bindings";
import { formatCurrency, formatNumber } from "@/lib/formatters";
import { localizedName } from "@/lib/localized-domain";
import { m } from "@/paraglide/messages.js";
import { getLocale } from "@/paraglide/runtime.js";

const METRIC_LABELS: Record<string, () => string> = {
  direct_amount: m.roadmap_metric_direct_amount,
  category_direct_amount: m.roadmap_metric_category_direct_amount,
  category_total_amount: m.roadmap_metric_category_total_amount,
  allocated_sum: m.roadmap_metric_allocated_sum,
  total_sum: m.roadmap_metric_total_sum,
  avg_month_sum: m.roadmap_metric_avg_month_sum,
  contract_sum: m.roadmap_metric_contract_sum,
  paid_sum: m.roadmap_metric_paid_sum,
  plan_amount: m.roadmap_metric_plan_amount,
  supplier_share: m.roadmap_metric_supplier_share,
  strict_direct_share: m.roadmap_metric_strict_direct_share,
  paid_share: m.roadmap_metric_paid_share,
  act_coverage: m.roadmap_metric_act_coverage,
  prepayment_percentage: m.roadmap_metric_prepayment_percentage,
  group_max_prepayment: m.roadmap_metric_group_max_prepayment,
  group_median_prepayment: m.roadmap_metric_group_median_prepayment,
  robust_deviation: m.roadmap_metric_robust_deviation,
  supplier_contract_count: m.roadmap_metric_supplier_contract_count,
  direct_contract_count: m.roadmap_metric_direct_contract_count,
  supplier_count: m.roadmap_metric_supplier_count,
  contract_count: m.roadmap_metric_contract_count,
  months_count: m.roadmap_metric_months_count,
  coverage_contract_count: m.roadmap_metric_coverage_contract_count,
  coverage_act_contract_count: m.roadmap_metric_coverage_act_contract_count,
  group_size: m.roadmap_metric_group_size,
};

interface RoadmapSignalsTableProps {
  items: RoadmapSignal[];
  indicator: RoadmapIndicator;
  year?: number;
  region?: number;
  sort: string;
  onSortChange: (sort: string) => void;
}

type RoadmapColumnID =
  | "id"
  | "companies"
  | "dimension"
  | "contracts"
  | "tru"
  | "amount"
  | "share"
  | "count"
  | "evidence";

export const ROADMAP_COLUMN_IDS: Record<
  RoadmapIndicator,
  readonly RoadmapColumnID[]
> = {
  direct_award_concentration: [
    "id",
    "companies",
    "dimension",
    "contracts",
    "tru",
    "amount",
    "share",
    "count",
    "evidence",
  ],
  repeated_need: [
    "id",
    "companies",
    "dimension",
    "contracts",
    "tru",
    "amount",
    "count",
    "evidence",
  ],
  multi_supplier_fragmentation: [
    "id",
    "companies",
    "dimension",
    "contracts",
    "tru",
    "amount",
    "count",
    "evidence",
  ],
  payment_without_act: [
    "id",
    "companies",
    "dimension",
    "contracts",
    "tru",
    "amount",
    "share",
    "count",
    "evidence",
  ],
  shared_supplier_contacts: [
    "id",
    "companies",
    "dimension",
    "contracts",
    "count",
    "evidence",
  ],
  anomalous_prepayment: [
    "id",
    "companies",
    "dimension",
    "contracts",
    "tru",
    "amount",
    "share",
    "count",
    "evidence",
  ],
};

export function RoadmapSignalsTable({
  items,
  indicator,
  year,
  region,
  sort,
  onSortChange,
}: RoadmapSignalsTableProps) {
  const regionLabels = useRegionLabels();
  const sortable = (field: string, label: string) => (
    <SortableHeader field={field} sort={sort} onSort={onSortChange}>
      {label}
    </SortableHeader>
  );
  const dimensionColumns = buildIndicatorDimensionColumns<RoadmapSignal>({
    year,
    region,
    sort,
    onSortChange,
    regionLabels,
  });
  const columnsByID: Record<
    Exclude<RoadmapColumnID, "dimension">,
    ColumnDef<RoadmapSignal>
  > = {
    id: {
      id: "id",
      header: () => sortable("ID", "ID"),
      cell: ({ row }) => String(row.original.id),
      meta: {
        headerClassName: "w-20 whitespace-nowrap",
        cellClassName: "font-mono text-xs text-muted-foreground",
      },
    },
    companies: {
      id: "companies",
      header: m.roadmap_signals_companies(),
      cell: ({ row }) => {
        const visibleSuppliers = row.original.suppliers.slice(0, 2);
        const remainingSuppliers = row.original.suppliers.slice(2);
        return (
          <div className="flex w-64 flex-col gap-2 whitespace-normal">
            {row.original.customer ? (
              <Company company={row.original.customer} />
            ) : null}
            {visibleSuppliers.length ? (
              <div className="flex flex-col gap-1 border-t pt-2">
                {visibleSuppliers.map((supplier) => (
                  <Company key={supplier.bin} company={supplier} />
                ))}
                {remainingSuppliers.length ? (
                  <details>
                    <summary className="cursor-pointer text-xs text-muted-foreground hover:text-foreground">
                      {m.visualization_more_items({
                        count: remainingSuppliers.length,
                      })}
                    </summary>
                    <div className="mt-2 flex flex-col gap-1">
                      {remainingSuppliers.map((supplier) => (
                        <Company key={supplier.bin} company={supplier} />
                      ))}
                    </div>
                  </details>
                ) : null}
              </div>
            ) : null}
          </div>
        );
      },
    },
    contracts: {
      id: "contracts",
      header: m.risk_indicator_contracts(),
      cell: ({ row }) => (
        <ContractIdsDialog contractIds={row.original.contractIds} />
      ),
    },
    tru: {
      id: "tru",
      header: m.risk_indicator_tru(),
      cell: ({ row }) => (
        <div className="w-44 whitespace-normal">
          <TruCodeLabel
            code={row.original.refEnstruCode}
            name={row.original.refEnstruName}
          />
          {row.original.refEnstruName ? (
            <p className="mt-1 line-clamp-2 text-xs text-muted-foreground">
              {row.original.refEnstruName}
            </p>
          ) : null}
          {row.original.refUnitsCode ? (
            <p className="mt-1 text-xs">{row.original.refUnitsCode}</p>
          ) : null}
        </div>
      ),
    },
    amount: {
      id: "amount",
      header: () => sortable("AMOUNT", m.roadmap_signals_amounts()),
      cell: ({ row }) => (
        <Metrics values={row.original.amountMetrics} format={formatCurrency} />
      ),
    },
    share: {
      id: "share",
      header: () => sortable("SHARE", m.roadmap_signals_shares()),
      cell: ({ row }) => (
        <Metrics
          values={row.original.shareMetrics}
          format={formatRoadmapShareMetric}
        />
      ),
    },
    count: {
      id: "count",
      header: () => sortable("COUNT", m.roadmap_signals_counts()),
      cell: ({ row }) => (
        <Metrics
          values={row.original.countMetrics}
          format={(value) => formatNumber(Number(value))}
        />
      ),
    },
    evidence: {
      id: "evidence",
      header: m.roadmap_signals_evidence(),
      cell: ({ row }) => (
        <p className="w-72 text-sm leading-5 whitespace-normal">
          {row.original.evidence || "—"}
        </p>
      ),
    },
  };
  const columns = ROADMAP_COLUMN_IDS[indicator].flatMap((id) =>
    id === "dimension" ? dimensionColumns : [columnsByID[id]],
  );

  return (
    <DataTable
      columns={columns}
      data={items}
      getRowId={(item) =>
        `${item.indicator}-${item.id}-${item.year}-${item.regionId}`
      }
      emptyMessage={m.indicator_copy_no_data()}
      className="overflow-auto"
    />
  );
}

function Company({
  company,
}: {
  company?: {
    bin: string;
    name?: string;
    fullName?: string;
    nameKk?: string;
    fullNameKk?: string;
  };
}) {
  const name = localizedName(company, getLocale());
  return company ? (
    <div>
      <p className="text-sm leading-5">{name || "—"}</p>
      <p className="font-mono text-xs text-muted-foreground">{company.bin}</p>
    </div>
  ) : (
    <>—</>
  );
}

function Metrics({
  values,
  format,
}: {
  values: Record<string, number | bigint>;
  format: (value: number | bigint, key: string) => string;
}) {
  const entries = Object.entries(values);
  if (!entries.length) return <>—</>;
  return (
    <dl className="flex flex-col gap-1 text-xs whitespace-normal">
      {entries.map(([key, value]) => (
        <div
          key={key}
          className="grid grid-cols-[minmax(0,1fr)_auto] items-baseline gap-x-3"
        >
          <dt className="text-muted-foreground">
            {METRIC_LABELS[key]?.() ?? key.replaceAll("_", " ")}
          </dt>
          <dd className="text-right font-medium whitespace-nowrap tabular-nums">
            {format(value, key)}
          </dd>
        </div>
      ))}
    </dl>
  );
}

export function formatRoadmapShareMetric(value: number | bigint, key: string) {
  const number = Number(value);
  if (key === "robust_deviation") return `${number.toFixed(1)} MAD`;
  if (
    key === "prepayment_percentage" ||
    key === "group_max_prepayment" ||
    key === "group_median_prepayment"
  ) {
    return `${number.toFixed(1)}%`;
  }
  return `${(number * 100).toFixed(1)}%`;
}
