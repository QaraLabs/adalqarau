import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { zodValidator } from "@tanstack/zod-adapter";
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
import { Input } from "@/components/ui/input";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { useAuth } from "@/lib/auth-context";
import { localizedName } from "@/lib/localized-domain";
import { buildSortCriteria } from "@/lib/sort";
import { getLocale } from "@/paraglide/runtime.js";
import {
  useJointBidderContracts,
  useJointBidders,
  useJointBiddersYears,
  useUpdateJointBidder,
} from "@/shared/api/indicators/joint-bidders";
import type { JointBiddersFilters } from "@/shared/api/indicators/joint-bidders";
import { SortIndicator } from "@/shared/api/proto";
import { Indicator } from "@/shared/api/unloads";

export const Route = createFileRoute("/_auth/indicators/joint-bidders")({
  validateSearch: zodValidator(
    z.object({
      page: z.number().optional().catch(undefined),
      searchText: z.coerce.string().optional(),
      searchVariant: z.enum(["id", "customer", "supplier"]).optional(),
      year: z.number().optional().catch(undefined),
      status: z.number().optional().catch(undefined),
      sort: z.string().optional(),
      filterBins: z.string().optional(),
      participantCount: z.number().optional().catch(undefined),
    }),
  ),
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
      search: (prev) => ({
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

  const { data, isLoading } = useJointBidders({
    pagination: { page, limit: PAGE_SIZE },
    searchText: searchOptions,
    year: year ?? 0,
    status,
    filterBins: filterBins.length > 0 ? filterBins : undefined,
    participantCount:
      filterBins.length >= 2 ? filterBins.length : participantCount,
    sortCriteria: buildSortCriteria(sort, SortIndicator.JOINT_BIDDERS),
  });
  const { data: yearsData } = useJointBiddersYears();
  const updateMutation = useUpdateJointBidder();

  const items = data?.jointBidders ?? [];
  const pagination = data?.page;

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
      showTitle={false}
      totalCount={pagination?.totalCount}
      searchVariant={searchVariant}
      searchText={searchText}
      onSearchVariantChange={(v) => update({ searchVariant: v })}
      onSearchTextChange={(v) => update({ searchText: v || undefined })}
      years={yearsData?.years}
      year={year}
      onYearChange={(v) => update({ year: v || undefined })}
      status={status}
      onStatusChange={(v) => update({ status: v || undefined })}
      extraFiltersBelow
      extraFilters={
        <div className="flex flex-wrap gap-4">
          {countToggle}
          {binFilter}
        </div>
      }
      page={page}
      totalPages={pagination?.totalPages ?? 1}
      onPageChange={(p) => update({ page: p }, false)}
      isLoading={isLoading}
      unloadIndicator={Indicator.JOINT_BIDDERS}
    >
      {!items.length ? (
        <div className="py-16 text-center text-sm text-muted-foreground">
          {copy.noData}
        </div>
      ) : (
        <div className="max-w-full">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead className="w-20 whitespace-nowrap">
                  <SortableHeader
                    field="ID"
                    sort={sort}
                    onSort={(s) => update({ sort: s })}
                  >
                    ID
                  </SortableHeader>
                </TableHead>
                <TableHead>{copy.participant(1)}</TableHead>
                <TableHead>{copy.participant(2)}</TableHead>
                {participantCount >= 3 && (
                  <TableHead>{copy.participant(3)}</TableHead>
                )}
                {participantCount >= 4 && (
                  <TableHead>{copy.participant(4)}</TableHead>
                )}
                <TableHead className="text-right whitespace-nowrap">
                  <SortableHeader
                    field="JOINT_TENDER_COUNT"
                    sort={sort}
                    onSort={(s) => update({ sort: s })}
                    className="justify-end"
                  >
                    {copy.jointTenders}
                  </SortableHeader>
                </TableHead>
                <TableHead className="text-right whitespace-nowrap">
                  <SortableHeader
                    field="PARTICIPANT_1_PERCENTAGE"
                    sort={sort}
                    onSort={(s) => update({ sort: s })}
                    className="justify-end"
                  >
                    {copy.participantPercent(1)}
                  </SortableHeader>
                </TableHead>
                <TableHead className="text-right whitespace-nowrap">
                  <SortableHeader
                    field="PARTICIPANT_2_PERCENTAGE"
                    sort={sort}
                    onSort={(s) => update({ sort: s })}
                    className="justify-end"
                  >
                    {copy.participantPercent(2)}
                  </SortableHeader>
                </TableHead>
                <TableHead className="w-[140px] whitespace-nowrap">
                  {copy.status}
                </TableHead>
                {!isViewer && (
                  <TableHead className="w-[160px] whitespace-nowrap">
                    {copy.action}
                  </TableHead>
                )}
              </TableRow>
            </TableHeader>
            <TableBody>
              {items.map((item) => (
                <TableRow key={String(item.id)}>
                  <TableCell className="font-mono text-xs whitespace-nowrap text-muted-foreground">
                    {String(item.id)}
                  </TableCell>
                  <TableCell>
                    <p className="text-sm leading-5 break-words">
                      {localizedName(item.participant1, locale) ||
                        item.participantBin1}
                    </p>
                    {item.participantBin1 && (
                      <BinLabel
                        bin={item.participantBin1}
                        name={localizedName(item.participant1, locale)}
                        linkable
                      />
                    )}
                  </TableCell>
                  <TableCell>
                    <p className="text-sm leading-5 break-words">
                      {localizedName(item.participant2, locale) ||
                        item.participantBin2}
                    </p>
                    {item.participantBin2 && (
                      <BinLabel
                        bin={item.participantBin2}
                        name={localizedName(item.participant2, locale)}
                        linkable
                      />
                    )}
                  </TableCell>
                  {participantCount >= 3 && (
                    <TableCell>
                      {item.participantBin3 ? (
                        <>
                          <p className="text-sm leading-5 break-words">
                            {localizedName(item.participant3, locale) ||
                              item.participantBin3}
                          </p>
                          <BinLabel
                            bin={item.participantBin3}
                            name={localizedName(item.participant3, locale)}
                            linkable
                          />
                        </>
                      ) : (
                        "—"
                      )}
                    </TableCell>
                  )}
                  {participantCount >= 4 && (
                    <TableCell>
                      {item.participantBin4 ? (
                        <>
                          <p className="text-sm leading-5 break-words">
                            {localizedName(item.participant4, locale) ||
                              item.participantBin4}
                          </p>
                          <BinLabel
                            bin={item.participantBin4}
                            name={localizedName(item.participant4, locale)}
                            linkable
                          />
                        </>
                      ) : (
                        "—"
                      )}
                    </TableCell>
                  )}
                  <TableCell className="text-right">
                    <JointBidderContractsDialog
                      bins={[
                        item.participantBin1,
                        item.participantBin2,
                        item.participantBin3,
                        item.participantBin4,
                      ].filter((bin): bin is string => !!bin)}
                      year={year ?? item.year ?? 0}
                    />
                  </TableCell>
                  <TableCell className="text-right">
                    <span className="text-xs text-muted-foreground">
                      {item.participant1Percentage != null
                        ? `${item.participant1Percentage.toFixed(1)}%`
                        : "—"}
                    </span>
                  </TableCell>
                  <TableCell className="text-right">
                    <span className="text-xs text-muted-foreground">
                      {item.participant2Percentage != null
                        ? `${item.participant2Percentage.toFixed(1)}%`
                        : "—"}
                    </span>
                  </TableCell>
                  <TableCell className="whitespace-nowrap">
                    <StatusBadge
                      status={item.status ?? 1}
                      reason={item.reason}
                      assignedToName={item.assignedToName}
                    />
                  </TableCell>
                  {!isViewer && (
                    <TableCell className="whitespace-nowrap">
                      <StatusActions
                        currentStatus={item.status ?? 1}
                        onStatusChange={(s, r) =>
                          updateMutation.mutate({
                            id: BigInt(item.id),
                            status: s,
                            reason: r,
                          })
                        }
                        disabled={updateMutation.isPending}
                      />
                    </TableCell>
                  )}
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </div>
      )}
    </IndicatorLayout>
  );
}
