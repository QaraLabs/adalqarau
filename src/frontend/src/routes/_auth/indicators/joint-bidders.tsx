import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { Plus, X } from "lucide-react";
import { useState } from "react";
import { z } from "zod";
import { DebouncedInput } from "@/components/debounced-input";
import { CompanyLink } from "@/components/indicators/company-link";
import { useIndicatorCopy } from "@/components/indicators/indicator-copy";
import { buildIndicatorDimensionColumns } from "@/components/indicators/indicator-dimension-column";
import { IndicatorLayout } from "@/components/indicators/indicator-layout";
import { RelatedContractsDialog } from "@/components/indicators/related-contracts-dialog";
import { SortableHeader } from "@/components/indicators/sortable-header";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import type { DataTableColumnDef } from "@/components/ui/data-table";
import { DataTable } from "@/components/ui/data-table";
import { Input } from "@/components/ui/input";
import {
  useJointBidderContracts,
  useJointBidders,
  useJointBiddersFilterOptions,
} from "@/lib/api/indicators/joint-bidders";
import { SortIndicator } from "@/lib/api/proto";
import type { SearchFilterInput } from "@/lib/api/proto";
import { Indicator } from "@/lib/api/unloads";
import { useRegionLabels } from "@/lib/bindings";
import { formatPercent } from "@/lib/formatters";
import { getSortedYearsDesc } from "@/lib/indicator-filters";
import {
  buildIndicatorSearchOptions,
  clearIndicatorFilters,
  updateIndicatorSearch,
} from "@/lib/indicator-route-state";
import { localizedName } from "@/lib/localized-domain";
import { buildSortCriteria } from "@/lib/sort";
import { m } from "@/paraglide/messages.js";
import { getLocale } from "@/paraglide/runtime.js";

export const Route = createFileRoute("/_auth/indicators/joint-bidders")({
  validateSearch: z.object({
    page: z.number().optional().catch(undefined),
    searchText: z.coerce.string().optional(),
    searchVariant: z.enum(["id", "customer", "supplier"]).optional(),
    year: z
      .union([z.number(), z.literal("all")])
      .optional()
      .catch(undefined),
    month: z.number().optional().catch(undefined),
    region: z.number().optional().catch(undefined),
    tradeMethod: z.coerce.string().optional(),
    sort: z.coerce.string().optional(),
    filterBins: z.coerce.string().optional(),
    participantCount: z.number().optional().catch(undefined),
    minimumJointTenderCount: z.number().optional().catch(undefined),
  }),
  component: JointBiddersPage,
});

const PAGE_SIZE = 20;
const MAX_BINS = 4;

function JointBidderContractsDialog({
  bins,
  year,
  month,
  count,
}: {
  bins: string[];
  year: number;
  month?: number;
  count: number;
}) {
  const copy = useIndicatorCopy();
  const [open, setOpen] = useState(false);
  const [page, setPage] = useState(1);
  const { data, isLoading, isError } = useJointBidderContracts(
    {
      participantBins: bins,
      year,
      month,
      pagination: { page, limit: PAGE_SIZE },
    },
    open && bins.length >= 2,
  );

  return (
    <RelatedContractsDialog
      title={copy.jointBidderContracts}
      triggerLabel={m.joint_contracts_trigger({ count })}
      description={m.joint_contracts_description()}
      contracts={data?.contracts ?? []}
      open={open}
      onOpenChange={setOpen}
      page={page}
      totalPages={data?.page?.totalPages ?? 1}
      onPageChange={setPage}
      isLoading={isLoading}
      isError={isError}
    />
  );
}

function BinFilter({
  bins,
  onChange,
  label,
  placeholder,
}: {
  bins: string[];
  onChange: (bins: string[]) => void;
  label: string;
  placeholder: string;
}) {
  const [input, setInput] = useState("");

  const bin = input.trim();
  // The export accepts only whole BINs, and a partial one matches nothing.
  const canAdd = /^\d{12}$/.test(bin) && !bins.includes(bin);

  const addBin = () => {
    if (!canAdd) return;
    onChange([...bins, bin]);
    setInput("");
  };

  const removeBin = (bin: string) => onChange(bins.filter((b) => b !== bin));

  return (
    <div className="flex flex-wrap items-center gap-2">
      {bins.map((bin) => (
        <Badge key={bin} variant="secondary" className="gap-1 pr-1">
          {bin}
          <button
            type="button"
            aria-label={`${m.common_delete()} ${bin}`}
            onClick={() => removeBin(bin)}
            className="rounded p-0.5 hover:bg-muted-foreground/20"
          >
            <X className="h-3 w-3" />
          </button>
        </Badge>
      ))}
      {bins.length < MAX_BINS && (
        <div className="flex gap-1">
          <Input
            className="w-40"
            inputMode="numeric"
            maxLength={12}
            aria-label={label}
            placeholder={placeholder}
            value={input}
            onChange={(e) => setInput(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === "Enter") {
                e.preventDefault();
                addBin();
              }
            }}
          />
          <Button
            variant="outline"
            size="icon"
            aria-label={placeholder}
            onClick={addBin}
            disabled={!canAdd}
          >
            <Plus />
          </Button>
        </div>
      )}
    </div>
  );
}

function JointBiddersPage() {
  const locale = getLocale();
  const copy = useIndicatorCopy();
  const regionLabels = useRegionLabels();
  const navigate = useNavigate({ from: Route.fullPath });
  const {
    page = 1,
    searchText = "",
    searchVariant = "customer",
    year,
    month,
    region,
    tradeMethod,
    sort = "",
    filterBins: filterBinsParam = "",
    participantCount,
    minimumJointTenderCount,
  } = Route.useSearch();
  const filterBins = filterBinsParam
    ? filterBinsParam.split(",").filter(Boolean)
    : [];
  const effectiveParticipantCount =
    participantCount ?? (filterBins.length > 0 ? filterBins.length : 2);
  const displayedParticipantCount =
    participantCount ?? effectiveParticipantCount;

  type RouteSearch = ReturnType<typeof Route.useSearch>;
  function update(updates: Partial<RouteSearch>, resetPage = true) {
    void navigate({
      search: (previous: RouteSearch) =>
        updateIndicatorSearch(previous, updates, resetPage),
    });
  }

  const searchOptions: SearchFilterInput | undefined =
    buildIndicatorSearchOptions(searchText, searchVariant);

  const {
    data: filterOptionsData,
    isPending: yearsPending,
    isError: filterOptionsError,
    refetch: refetchFilterOptions,
  } = useJointBiddersFilterOptions();
  const years = getSortedYearsDesc(filterOptionsData?.options?.years);
  const selectedYear = year ?? years[0];
  const {
    data,
    isLoading,
    isFetching,
    isError: listError,
    refetch: refetchList,
  } = useJointBidders(
    selectedYear == null
      ? null
      : {
          pagination: { page, limit: PAGE_SIZE },
          commonFilters: {
            years: selectedYear === "all" ? [] : [selectedYear],
            months: month ? [month] : [],
            regions: region ? [region] : [],
            tradeMethods: tradeMethod ? [tradeMethod] : [],
            search: searchOptions,
          },
          filterBins: filterBins.length > 0 ? filterBins : undefined,
          participantCount: effectiveParticipantCount,
          minimumJointTenderCount,
          sort: buildSortCriteria(sort, SortIndicator.JOINT_BIDDERS),
        },
  );

  const items = data?.jointBidders ?? [];
  const pagination = data?.page;
  const isPageLoading = yearsPending || isLoading;
  const totalCount = pagination?.totalCount ?? (isPageLoading ? undefined : 0);
  const participantCell = (
    participant:
      | (typeof items)[number]["participant1"]
      | (typeof items)[number]["participant2"]
      | (typeof items)[number]["participant3"]
      | (typeof items)[number]["participant4"],
    bin?: string,
  ) =>
    bin ? (
      <CompanyLink bin={bin} name={localizedName(participant, locale)} />
    ) : (
      <span className="text-sm text-muted-foreground">—</span>
    );
  const dimensionColumns = buildIndicatorDimensionColumns<
    (typeof items)[number]
  >({
    year: selectedYear === "all" ? undefined : selectedYear,
    region,
    sort,
    onSortChange: (value) => update({ sort: value || undefined }),
    regionLabels,
  });
  const columns: DataTableColumnDef<(typeof items)[number]>[] = [
    {
      id: "id",
      header: () => (
        <SortableHeader
          field="ID"
          sort={sort}
          onSort={(s) => update({ sort: s })}
        >
          ID
        </SortableHeader>
      ),
      cell: ({ row }) => String(row.original.id),
      meta: {
        headerClassName: "w-20 whitespace-nowrap",
        cellClassName:
          "table-cell-nowrap font-mono text-xs whitespace-nowrap text-muted-foreground",
      },
    },
    ...dimensionColumns,
    {
      id: "participant1",
      header: copy.participant(1),
      meta: {
        headerClassName: "w-[280px]",
        cellClassName: "w-[280px] max-w-[280px] whitespace-normal",
      },
      cell: ({ row }) =>
        participantCell(
          row.original.participant1,
          row.original.participantBin1,
        ),
    },
    {
      id: "participant2",
      header: copy.participant(2),
      meta: {
        headerClassName: "w-[280px]",
        cellClassName: "w-[280px] max-w-[280px] whitespace-normal",
      },
      cell: ({ row }) =>
        participantCell(
          row.original.participant2,
          row.original.participantBin2,
        ),
    },
    ...(effectiveParticipantCount >= 3
      ? [
          {
            id: "participant3",
            header: copy.participant(3),
            meta: {
              headerClassName: "w-[260px]",
              cellClassName: "w-[260px] max-w-[260px] whitespace-normal",
            },
            cell: ({ row }) =>
              participantCell(
                row.original.participant3,
                row.original.participantBin3,
              ),
          } satisfies DataTableColumnDef<(typeof items)[number]>,
        ]
      : []),
    ...(effectiveParticipantCount >= 4
      ? [
          {
            id: "participant4",
            header: copy.participant(4),
            meta: {
              headerClassName: "w-[260px]",
              cellClassName: "w-[260px] max-w-[260px] whitespace-normal",
            },
            cell: ({ row }) =>
              participantCell(
                row.original.participant4,
                row.original.participantBin4,
              ),
          } satisfies DataTableColumnDef<(typeof items)[number]>,
        ]
      : []),
    {
      accessorKey: "jointTenderCount",
      header: () => (
        <SortableHeader
          field="JOINT_TENDER_COUNT"
          sort={sort}
          onSort={(s) => update({ sort: s })}
          className="justify-end"
        >
          {copy.jointTenders}
        </SortableHeader>
      ),
      meta: {
        headerClassName: "text-right whitespace-nowrap",
        cellClassName: "table-cell-nowrap text-right",
      },
      cell: ({ row }) => (
        <JointBidderContractsDialog
          bins={[
            row.original.participantBin1,
            row.original.participantBin2,
            row.original.participantBin3,
            row.original.participantBin4,
          ].filter((bin): bin is string => !!bin)}
          year={row.original.year}
          month={row.original.month}
          count={row.original.jointTenderCount}
        />
      ),
    },
    {
      accessorKey: "participant1Percentage",
      header: () => (
        <SortableHeader
          field="PARTICIPANT_1_PERCENTAGE"
          sort={sort}
          onSort={(s) => update({ sort: s })}
          className="justify-end"
        >
          {copy.participantPercent(1)}
        </SortableHeader>
      ),
      meta: {
        headerClassName: "text-right whitespace-nowrap",
        cellClassName: "table-cell-nowrap text-right",
      },
      cell: ({ row }) => (
        <span className="text-xs text-muted-foreground">
          {formatPercent(row.original.participant1Percentage)}
        </span>
      ),
    },
    {
      accessorKey: "participant2Percentage",
      header: () => (
        <SortableHeader
          field="PARTICIPANT_2_PERCENTAGE"
          sort={sort}
          onSort={(s) => update({ sort: s })}
          className="justify-end"
        >
          {copy.participantPercent(2)}
        </SortableHeader>
      ),
      meta: {
        headerClassName: "text-right whitespace-nowrap",
        cellClassName: "table-cell-nowrap text-right",
      },
      cell: ({ row }) => (
        <span className="text-xs text-muted-foreground">
          {formatPercent(row.original.participant2Percentage)}
        </span>
      ),
    },
    ...(effectiveParticipantCount >= 3
      ? [
          {
            accessorKey: "participant3Percentage",
            header: copy.participantPercent(3),
            meta: {
              headerClassName: "text-right whitespace-nowrap",
              cellClassName: "table-cell-nowrap text-right",
            },
            cell: ({ row }) => (
              <span className="text-xs text-muted-foreground">
                {formatPercent(row.original.participant3Percentage)}
              </span>
            ),
          } satisfies DataTableColumnDef<(typeof items)[number]>,
        ]
      : []),
    {
      id: "collusionEvidence",
      header: m.joint_bidders_pattern_header(),
      meta: {
        headerClassName: "whitespace-nowrap",
        cellClassName: "min-w-56 max-w-72 whitespace-normal",
      },
      cell: ({ row }) => {
        const winners = row.original.collusionDistinctWinnerCount;
        // Without evidence the pair or triple did not meet the pattern; a
        // dash read as missing data.
        if (winners == null)
          return (
            <span className="text-xs text-muted-foreground">
              {m.joint_bidders_pattern_not_matched()}
            </span>
          );
        const market =
          row.original.collusionMarketTenderCount != null &&
          row.original.collusionMarketSupplierCount != null
            ? m.joint_bidders_collusion_market({
                tenders: row.original.collusionMarketTenderCount,
                suppliers: row.original.collusionMarketSupplierCount,
              })
            : m.joint_bidders_collusion_market_unavailable();
        // The evidence stays visible text so it is readable on touch devices
        // and by assistive technology, not only in a hover tooltip.
        return (
          <div className="flex flex-col items-start gap-1">
            <Badge variant="outline">
              {row.original.collusionSingleCustomer
                ? m.joint_bidders_collusion_single_customer()
                : m.joint_bidders_pattern_matched()}
            </Badge>
            <p className="text-xs leading-4 text-muted-foreground">
              {m.joint_bidders_collusion_evidence({
                winners,
                switches: row.original.collusionWinnerSwitchCount ?? 0,
                customers: row.original.collusionDistinctCustomerCount ?? 0,
                market,
              })}
            </p>
          </div>
        );
      },
    },
  ];

  const countToggle = (
    <div className="flex flex-col gap-1">
      <p className="text-xs text-muted-foreground">{copy.participantCount}</p>
      <div
        className="flex gap-1"
        role="group"
        aria-label={copy.participantCount}
      >
        {[2, 3].map((n) => (
          <Button
            key={n}
            variant={displayedParticipantCount === n ? "default" : "outline"}
            aria-pressed={displayedParticipantCount === n}
            onClick={() => update({ participantCount: n })}
          >
            {n}
          </Button>
        ))}
      </div>
    </div>
  );

  const binFilter = (
    <div className="flex flex-col gap-1">
      <p className="text-xs text-muted-foreground">{copy.binFilter}</p>
      <BinFilter
        bins={filterBins}
        onChange={(bins) => update({ filterBins: bins.join(",") || undefined })}
        label={copy.binFilter}
        placeholder={copy.addBin}
      />
    </div>
  );

  return (
    <IndicatorLayout
      indicator="joint-bidders"
      label={copy.jointBidders}
      totalCount={totalCount}
      searchVariant={searchVariant}
      searchText={searchText}
      onSearchVariantChange={(v) => update({ searchVariant: v })}
      onSearchTextChange={(v) => update({ searchText: v || undefined })}
      years={years}
      year={selectedYear}
      allowAllYears
      onYearChange={(v) => update({ year: v })}
      months={filterOptionsData?.options?.months}
      month={month}
      onMonthChange={(v) => update({ month: v })}
      regions={filterOptionsData?.options?.regions}
      region={region}
      onRegionChange={(v) => update({ region: v })}
      tradeMethods={filterOptionsData?.options?.tradeMethods}
      tradeMethod={tradeMethod}
      onTradeMethodChange={(v) => update({ tradeMethod: v })}
      filterRows={
        <div className="flex flex-wrap gap-4">
          {countToggle}
          {binFilter}
          <div className="flex flex-col gap-1">
            <p className="text-xs text-muted-foreground">
              {m.joint_bidders_minimum_joint_tenders()}
            </p>
            <DebouncedInput
              className="w-40"
              type="number"
              min={1}
              step={1}
              aria-label={m.joint_bidders_minimum_joint_tenders()}
              value={minimumJointTenderCount?.toString() ?? ""}
              onValueChange={(value) => {
                const count = Number(value);
                update({
                  minimumJointTenderCount:
                    Number.isInteger(count) && count > 0 ? count : undefined,
                });
              }}
            />
          </div>
        </div>
      }
      page={page}
      totalPages={pagination?.totalPages ?? 1}
      onClearFilters={() => void navigate({ search: clearIndicatorFilters })}
      onPageChange={(p) => update({ page: p }, false)}
      isLoading={isPageLoading}
      isFetching={isFetching}
      isError={filterOptionsError || listError}
      onRetry={() => {
        if (filterOptionsError) void refetchFilterOptions();
        if (listError) void refetchList();
      }}
      unloadIndicator={Indicator.JOINT_BIDDERS}
      sort={sort}
      unloadRequest={{
        participantCount: effectiveParticipantCount,
        participantBins: filterBins,
        minimumJointTenderCount,
      }}
    >
      <DataTable
        columns={columns}
        data={items}
        getRowId={(item) => String(item.id)}
        emptyMessage={copy.noData}
      />
    </IndicatorLayout>
  );
}
