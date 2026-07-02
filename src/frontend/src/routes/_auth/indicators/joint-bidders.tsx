import type { ColumnDef } from "@tanstack/react-table";
import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { X } from "lucide-react";
import { useState } from "react";
import { z } from "zod";
import { BinLabel } from "@/components/indicators/bin-label";
import { useIndicatorCopy } from "@/components/indicators/indicator-copy";
import { IndicatorLayout } from "@/components/indicators/indicator-layout";
import { RelatedContractsDialog } from "@/components/indicators/related-contracts-dialog";
import { SortableHeader } from "@/components/indicators/sortable-header";
import {
  StatusActions,
  StatusBadge,
} from "@/components/indicators/status-actions";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { DataTable } from "@/components/ui/data-table";
import { Input } from "@/components/ui/input";
import {
  useJointBidderContracts,
  useJointBidders,
  useJointBiddersYears,
  useUpdateJointBidder,
} from "@/lib/api/indicators/joint-bidders";
import type { JointBiddersFilters } from "@/lib/api/indicators/joint-bidders";
import { IndicatorStatus, SortIndicator } from "@/lib/api/proto";
import { Indicator } from "@/lib/api/unloads";
import { useAuth } from "@/lib/auth-context";
import {
  getLatestAvailableYear,
  getSortedYearsDesc,
} from "@/lib/indicator-filters";
import { localizedName } from "@/lib/localized-domain";
import { buildSortCriteria } from "@/lib/sort";
import { getLocale } from "@/paraglide/runtime.js";

export const Route = createFileRoute("/_auth/indicators/joint-bidders")({
  validateSearch: z.object({
    page: z.number().optional().catch(undefined),
    searchText: z.coerce.string().optional(),
    searchVariant: z.enum(["id", "customer", "supplier"]).optional(),
    year: z.number().optional().catch(undefined),
    status: z.number().optional().catch(undefined),
    sort: z.string().optional(),
    filterBins: z.string().optional(),
    participantCount: z.number().optional().catch(undefined),
  }),
  component: JointBiddersPage,
});

const PAGE_SIZE = 20;
const MAX_BINS = 4;

function JointBidderContractsDialog({
  bins,
  year,
}: {
  bins: string[];
  year: number;
}) {
  const copy = useIndicatorCopy();
  const [open, setOpen] = useState(false);
  const [page, setPage] = useState(1);
  const { data, isLoading, isError } = useJointBidderContracts(
    {
      participantBins: bins,
      year,
      pagination: { page, limit: PAGE_SIZE },
    },
    open && bins.length >= 2,
  );

  return (
    <RelatedContractsDialog
      title={copy.jointBidderContracts}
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
  placeholder,
}: {
  bins: string[];
  onChange: (bins: string[]) => void;
  placeholder: string;
}) {
  const [input, setInput] = useState("");

  const addBin = () => {
    const trimmed = input.trim();
    if (!trimmed || bins.includes(trimmed) || bins.length >= MAX_BINS) return;
    onChange([...bins, trimmed]);
    setInput("");
  };

  const removeBin = (bin: string) => onChange(bins.filter((b) => b !== bin));

  return (
    <div className="flex flex-wrap items-center gap-2">
      {bins.map((bin) => (
        <Badge key={bin} variant="secondary" className="gap-1 pr-1">
          {bin}
          <button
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
            className="h-7 w-40 text-xs"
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
            size="sm"
            variant="outline"
            className="h-7 px-2 text-xs"
            onClick={addBin}
            disabled={!input.trim()}
          >
            +
          </Button>
        </div>
      )}
    </div>
  );
}

function JointBiddersPage() {
  const isViewer = useAuth().isViewer;
  const locale = getLocale();
  const copy = useIndicatorCopy();
  const navigate = useNavigate({ from: Route.fullPath });
  const {
    page = 1,
    searchText = "",
    searchVariant = "customer",
    year,
    status,
    sort = "",
    filterBins: filterBinsParam = "",
    participantCount = 2,
  } = Route.useSearch();
  const filterBins = filterBinsParam
    ? filterBinsParam.split(",").filter(Boolean)
    : [];

  function update(updates: Record<string, unknown>, resetPage = true) {
    void navigate({
      search: (prev: Record<string, unknown>) => ({
        ...prev,
        ...updates,
        ...(resetPage ? { page: undefined } : {}),
      }),
    });
  }

  const searchOptions: JointBiddersFilters["searchText"] = searchText
    ? {
        id: searchVariant === "id" ? searchText : "",
        customer: searchVariant === "customer" ? searchText : "",
        supplier: searchVariant === "supplier" ? searchText : "",
      }
    : undefined;

  const { data: yearsData, isPending: yearsPending } = useJointBiddersYears();
  const years = getSortedYearsDesc(yearsData?.years);
  const selectedYear = year ?? getLatestAvailableYear(years);
  const selectedStatus = isViewer ? IndicatorStatus.IN_REVIEW : status;
  const { data, isLoading, isFetching } = useJointBidders(
    selectedYear
      ? {
          pagination: { page, limit: PAGE_SIZE },
          searchText: searchOptions,
          year: selectedYear,
          status: selectedStatus,
          filterBins: filterBins.length > 0 ? filterBins : undefined,
          participantCount:
            filterBins.length >= 2 ? filterBins.length : participantCount,
          sortCriteria: buildSortCriteria(sort, SortIndicator.JOINT_BIDDERS),
        }
      : null,
  );
  const updateMutation = useUpdateJointBidder();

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
  ) => (
    <div>
      <p className="text-sm leading-5 break-words">
        {localizedName(participant, locale) || bin || "—"}
      </p>
      {bin && (
        <BinLabel
          bin={bin}
          name={localizedName(participant, locale)}
          linkable
        />
      )}
    </div>
  );
  const columns: ColumnDef<(typeof items)[number]>[] = [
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
    ...(participantCount >= 3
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
          } satisfies ColumnDef<(typeof items)[number]>,
        ]
      : []),
    ...(participantCount >= 4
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
          } satisfies ColumnDef<(typeof items)[number]>,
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
          year={selectedYear ?? row.original.year ?? 0}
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
          {row.original.participant1Percentage != null
            ? `${row.original.participant1Percentage.toFixed(1)}%`
            : "—"}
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
          {row.original.participant2Percentage != null
            ? `${row.original.participant2Percentage.toFixed(1)}%`
            : "—"}
        </span>
      ),
    },
    ...(!isViewer
      ? [
          {
            accessorKey: "status",
            header: copy.status,
            meta: {
              headerClassName: "w-[140px] whitespace-nowrap",
              cellClassName: "table-cell-nowrap whitespace-nowrap",
            },
            cell: ({ row }) => (
              <StatusBadge
                status={row.original.status ?? 1}
                reason={row.original.reason}
                assignedToName={row.original.assignedToName}
              />
            ),
          } satisfies ColumnDef<(typeof items)[number]>,
          {
            id: "actions",
            header: copy.action,
            meta: {
              headerClassName: "w-[160px] whitespace-nowrap",
              cellClassName: "table-cell-nowrap whitespace-nowrap",
            },
            cell: ({ row }) => (
              <StatusActions
                currentStatus={row.original.status ?? 1}
                onStatusChange={(status, reason) =>
                  updateMutation.mutate({
                    id: BigInt(row.original.id),
                    status,
                    reason,
                  })
                }
                disabled={updateMutation.isPending}
              />
            ),
          } satisfies ColumnDef<(typeof items)[number]>,
        ]
      : []),
  ];

  const countToggle = (
    <div className="flex flex-col gap-1">
      <p className="text-xs text-muted-foreground">{copy.participantCount}</p>
      <div className="flex gap-1">
        {[2, 3].map((n) => (
          <Button
            key={n}
            size="sm"
            variant={participantCount === n ? "default" : "outline"}
            className="h-7 w-8 text-xs"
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
        placeholder={copy.addBin}
      />
    </div>
  );

  return (
    <IndicatorLayout
      label={copy.jointBidders}
      title={null}
      totalCount={totalCount}
      searchVariant={searchVariant}
      searchText={searchText}
      onSearchVariantChange={(v) => update({ searchVariant: v })}
      onSearchTextChange={(v) => update({ searchText: v || undefined })}
      years={years}
      year={selectedYear}
      onYearChange={(v) => update({ year: v || undefined })}
      status={selectedStatus}
      onStatusChange={
        isViewer ? undefined : (v) => update({ status: v || undefined })
      }
      filterRows={
        <div className="flex flex-wrap gap-4">
          {countToggle}
          {binFilter}
        </div>
      }
      page={page}
      totalPages={pagination?.totalPages ?? 1}
      onPageChange={(p) => update({ page: p }, false)}
      isLoading={isPageLoading}
      isFetching={isFetching}
      unloadIndicator={Indicator.JOINT_BIDDERS}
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
