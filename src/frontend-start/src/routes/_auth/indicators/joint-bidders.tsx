import { createFileRoute } from "@tanstack/react-router";
import { X } from "lucide-react";
import { useState } from "react";
import { BinLabel } from "@/components/indicators/bin-label";
import { IndicatorLayout } from "@/components/indicators/indicator-layout";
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
import { buildSortCriteria } from "@/lib/sort";
import {
  useJointBidders,
  useJointBiddersYears,
  useUpdateJointBidder,
} from "@/shared/api/indicators/joint-bidders";
import type { JointBiddersFilters } from "@/shared/api/indicators/joint-bidders";
import { SortIndicator } from "@/shared/api/proto";
import { Indicator } from "@/shared/api/unloads";

export const Route = createFileRoute("/_auth/indicators/joint-bidders")({
  component: JointBiddersPage,
});

const PAGE_SIZE = 20;
const MAX_BINS = 4;

function BinFilter({
  bins,
  onChange,
}: {
  bins: string[];
  onChange: (bins: string[]) => void;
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
            placeholder="Добавить БИН..."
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
  const [page, setPage] = useState(1);
  const [searchText, setSearchText] = useState("");
  const [searchVariant, setSearchVariant] = useState<
    "id" | "customer" | "supplier"
  >("customer");
  const [year, setYear] = useState<number | undefined>();
  const [status, setStatus] = useState<number | undefined>();
  const [filterBins, setFilterBins] = useState<string[]>([]);
  const [participantCount, setParticipantCount] = useState(2);

  const searchOptions: JointBiddersFilters["searchText"] = searchText
    ? {
        id: searchVariant === "id" ? searchText : "",
        customer: searchVariant === "customer" ? searchText : "",
        supplier: searchVariant === "supplier" ? searchText : "",
      }
    : undefined;

  const [sort, setSort] = useState("");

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
      <p className="text-xs text-muted-foreground">Число участников</p>
      <div className="flex gap-1">
        {[2, 3, 4].map((n) => (
          <Button
            key={n}
            size="sm"
            variant={participantCount === n ? "default" : "outline"}
            className="h-7 w-8 text-xs"
            onClick={() => {
              setParticipantCount(n);
              setPage(1);
            }}
          >
            {n}
          </Button>
        ))}
      </div>
    </div>
  );

  const binFilter = (
    <div className="flex flex-col gap-1">
      <p className="text-xs text-muted-foreground">Фильтр по БИН (до 4)</p>
      <BinFilter
        bins={filterBins}
        onChange={(bins) => {
          setFilterBins(bins);
          setPage(1);
        }}
      />
    </div>
  );

  return (
    <IndicatorLayout
      label="Совместные участники"
      totalCount={pagination?.totalCount}
      searchVariant={searchVariant}
      searchText={searchText}
      onSearchVariantChange={setSearchVariant}
      onSearchTextChange={setSearchText}
      years={yearsData?.years}
      year={year}
      onYearChange={setYear}
      status={status}
      onStatusChange={setStatus}
      extraFilters={
        <div className="flex flex-wrap gap-4">
          {countToggle}
          {binFilter}
        </div>
      }
      page={page}
      totalPages={pagination?.totalPages ?? 1}
      onPageChange={setPage}
      isLoading={isLoading}
      unloadIndicator={Indicator.JOINT_BIDDERS}
    >
      {!items.length ? (
        <div className="py-16 text-center text-sm text-muted-foreground">
          Нет данных по заданным фильтрам
        </div>
      ) : (
        <div className="overflow-x-auto">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead className="w-16">
                  <SortableHeader
                    field="ID"
                    sort={sort}
                    onSort={(s) => {
                      setSort(s);
                      setPage(1);
                    }}
                  >
                    ID
                  </SortableHeader>
                </TableHead>
                <TableHead>Участник 1</TableHead>
                <TableHead>Участник 2</TableHead>
                {participantCount >= 3 && <TableHead>Участник 3</TableHead>}
                {participantCount >= 4 && <TableHead>Участник 4</TableHead>}
                <TableHead className="text-right">
                  <SortableHeader
                    field="JOINT_TENDER_COUNT"
                    sort={sort}
                    onSort={(s) => {
                      setSort(s);
                      setPage(1);
                    }}
                    className="justify-end"
                  >
                    Совм. тендеров
                  </SortableHeader>
                </TableHead>
                <TableHead className="text-right">
                  <SortableHeader
                    field="PARTICIPANT_1_PERCENTAGE"
                    sort={sort}
                    onSort={(s) => {
                      setSort(s);
                      setPage(1);
                    }}
                    className="justify-end"
                  >
                    % уч.1
                  </SortableHeader>
                </TableHead>
                <TableHead className="text-right">
                  <SortableHeader
                    field="PARTICIPANT_2_PERCENTAGE"
                    sort={sort}
                    onSort={(s) => {
                      setSort(s);
                      setPage(1);
                    }}
                    className="justify-end"
                  >
                    % уч.2
                  </SortableHeader>
                </TableHead>
                <TableHead>Статус</TableHead>
                {!isViewer && <TableHead>Действие</TableHead>}
              </TableRow>
            </TableHeader>
            <TableBody>
              {items.map((item) => (
                <TableRow key={String(item.id)}>
                  <TableCell className="font-mono text-xs text-muted-foreground">
                    {String(item.id)}
                  </TableCell>
                  <TableCell>
                    <p className="line-clamp-1 text-sm">
                      {item.participant1?.name ?? item.participantBin1}
                    </p>
                    {item.participantBin1 && (
                      <BinLabel
                        bin={item.participantBin1}
                        name={item.participant1?.name}
                        linkable
                      />
                    )}
                  </TableCell>
                  <TableCell>
                    <p className="line-clamp-1 text-sm">
                      {item.participant2?.name ?? item.participantBin2}
                    </p>
                    {item.participantBin2 && (
                      <BinLabel
                        bin={item.participantBin2}
                        name={item.participant2?.name}
                        linkable
                      />
                    )}
                  </TableCell>
                  {participantCount >= 3 && (
                    <TableCell>
                      {item.participantBin3 ? (
                        <>
                          <p className="line-clamp-1 text-sm">
                            {item.participant3?.name ?? item.participantBin3}
                          </p>
                          <BinLabel
                            bin={item.participantBin3}
                            name={item.participant3?.name}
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
                          <p className="line-clamp-1 text-sm">
                            {item.participant4?.name ?? item.participantBin4}
                          </p>
                          <BinLabel
                            bin={item.participantBin4}
                            name={item.participant4?.name}
                            linkable
                          />
                        </>
                      ) : (
                        "—"
                      )}
                    </TableCell>
                  )}
                  <TableCell className="text-right">
                    <span className="text-sm font-medium">
                      {item.jointTenderCount}
                    </span>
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
                  <TableCell>
                    <StatusBadge
                      status={item.status ?? 1}
                      reason={item.reason}
                      assignedToName={item.assignedToName}
                    />
                  </TableCell>
                  {!isViewer && (
                    <TableCell>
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
