import { ExternalLink, FileText, X } from "lucide-react";
import { useMemo, useState } from "react";
import { BinLabel } from "@/components/indicators/bin-label";
import { IndicatorLayout } from "@/components/indicators/indicator-layout";
import { MethodPicker } from "@/components/indicators/method-picker";
import { SortableHeader } from "@/components/indicators/sortable-header";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from "@/components/ui/popover";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from "@/components/ui/tooltip";
import {
  DeviationType,
  usePublicAcceleratedPayments,
  usePublicAnomalousPrices,
  usePublicContractFragmentations,
  usePublicContractSumIncreases,
  usePublicJointBidders,
  usePublicMinimalDumpingContracts,
  usePublicMinimalDumpingFaktTradeMethods,
  usePublicPartnershipIntensities,
  usePublicSuperDumpingContracts,
  usePublicSuperDumpingFaktTradeMethods,
} from "@/lib/api/indicators/public-indicators";
import { IndicatorStatus, SortIndicator } from "@/lib/api/proto";
import { formatCurrency, formatDate, formatPercent } from "@/lib/formatters";
import { createContractURL } from "@/lib/goszakup";
import { localizedName, localizedTradeMethod } from "@/lib/localized-domain";
import { buildSortCriteria } from "@/lib/sort";
import { m } from "@/paraglide/messages.js";
import { getLocale } from "@/paraglide/runtime.js";

const PAGE_SIZE = 20;
const FIRST_PUBLIC_YEAR = 2016;
const CURRENT_YEAR = new Date().getFullYear();
const PUBLIC_YEARS = Array.from(
  { length: CURRENT_YEAR - FIRST_PUBLIC_YEAR + 1 },
  (_, index) => FIRST_PUBLIC_YEAR + index,
);
const SEARCH_VARIANTS = ["customer", "supplier", "id"] as const;
const PUBLIC_INDICATOR_STATUS = IndicatorStatus.IN_REVIEW;
const MAX_BINS = 4;
const METHOD_COLUMN_CLASS = "min-w-[180px] whitespace-normal";
const METHOD_CELL_CLASS =
  "min-w-[180px] whitespace-normal break-words text-xs text-muted-foreground";

export function PublicIndicatorSections({
  initialYear,
}: {
  initialYear: number;
}) {
  const indicators = [
    {
      value: "contract-sum-increase",
      title: m.indicator_contract_sum_increase(),
      content: <PublicContractSumIncreaseSection initialYear={initialYear} />,
    },
    {
      value: "contract-fragmentation",
      title: m.indicator_contract_fragmentation(),
      content: <PublicContractFragmentationSection initialYear={initialYear} />,
    },
    {
      value: "super-dumping",
      title: m.indicator_super_dumping(),
      content: <PublicSuperDumpingSection initialYear={initialYear} />,
    },
    {
      value: "minimal-dumping",
      title: m.indicator_minimal_dumping(),
      content: <PublicMinimalDumpingSection initialYear={initialYear} />,
    },
    {
      value: "accelerated-payments",
      title: m.indicator_accelerated_payments(),
      content: <PublicAcceleratedPaymentsSection initialYear={initialYear} />,
    },
    {
      value: "anomalous-prices",
      title: m.indicator_anomalous_prices(),
      content: <PublicAnomalousPricesSection initialYear={initialYear} />,
    },
    {
      value: "partnership-intensity",
      title: m.indicator_partnership_intensity(),
      content: <PublicPartnershipIntensitySection initialYear={initialYear} />,
    },
    {
      value: "joint-bidders",
      title: m.indicator_joint_bidders(),
      content: <PublicJointBiddersSection initialYear={initialYear} />,
    },
  ];

  return (
    <section className="space-y-6">
      <div className="space-y-2">
        <h3 className="text-2xl font-semibold tracking-tight">
          {m.public_indicators_title()}
        </h3>
        <p className="text-sm leading-7 text-muted-foreground sm:text-base">
          {m.public_indicators_description()}
        </p>
      </div>

      <Tabs defaultValue={indicators[0]?.value} className="space-y-4">
        <TabsList
          variant="line"
          className="mb-6 grid h-auto! w-full grid-cols-2 gap-0 rounded-none border-b border-border bg-transparent p-0 text-muted-foreground sm:grid-cols-4 lg:grid-cols-8"
        >
          {indicators.map((indicator) => (
            <TabsTrigger
              key={indicator.value}
              value={indicator.value}
              className="h-16 rounded-none border-b-2 border-transparent px-3 py-2 text-center text-xs font-medium whitespace-normal shadow-none sm:text-sm data-active:border-foreground data-active:bg-transparent data-active:text-foreground data-active:shadow-none"
            >
              {indicator.title}
            </TabsTrigger>
          ))}
        </TabsList>
        {indicators.map((indicator) => (
          <TabsContent
            key={indicator.value}
            value={indicator.value}
            className="mt-0"
          >
            {indicator.content}
          </TabsContent>
        ))}
      </Tabs>
    </section>
  );
}

function PublicContractSumIncreaseSection({
  initialYear,
}: {
  initialYear: number;
}) {
  const locale = getLocale();
  const [page, setPage] = useState(1);
  const [searchText, setSearchText] = useState("");
  const [searchVariant, setSearchVariant] =
    useState<(typeof SEARCH_VARIANTS)[number]>("customer");
  const [year, setYear] = useState<number | undefined>(initialYear);
  const [sort, setSort] = useState("");
  const searchOptions = buildSearchOptions(searchText, searchVariant);
  const { data, isLoading, isFetching } = usePublicContractSumIncreases({
    pagination: { page, limit: PAGE_SIZE },
    searchText: searchOptions,
    year: year ?? initialYear,
    status: PUBLIC_INDICATOR_STATUS,
    sortCriteria: buildSortCriteria(sort, SortIndicator.CONTRACT_SUM_INCREASE),
  });

  return (
    <IndicatorLayout
      label={m.indicator_contract_sum_increase()}
      totalCount={data?.page?.totalCount}
      searchVariant={searchVariant}
      searchText={searchText}
      onSearchVariantChange={(v) => {
        setSearchVariant(v);
        setPage(1);
      }}
      onSearchTextChange={(v) => {
        setSearchText(v);
        setPage(1);
      }}
      years={PUBLIC_YEARS}
      year={year}
      onYearChange={(v) => {
        setYear(v);
        setPage(1);
      }}
      page={page}
      totalPages={data?.page?.totalPages ?? 1}
      onPageChange={setPage}
      isLoading={isLoading}
      isFetching={isFetching}
      className="pt-4"
      contentClassName="overflow-hidden rounded-lg border border-border/60 bg-background/75"
    >
      <TableShell>
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead className="w-20 whitespace-nowrap">
                <SortableHeader field="ID" sort={sort} onSort={setSort}>
                  ID
                </SortableHeader>
              </TableHead>
              <TableHead className="whitespace-nowrap">
                <SortableHeader field="FIRST_ID" sort={sort} onSort={setSort}>
                  {m.public_indicators_main_contract()}
                </SortableHeader>
              </TableHead>
              <TableHead className="whitespace-nowrap">
                <SortableHeader field="LAST_ID" sort={sort} onSort={setSort}>
                  {m.public_indicators_additional_agreement()}
                </SortableHeader>
              </TableHead>
              <TableHead>{m.public_indicators_customer()}</TableHead>
              <TableHead>{m.public_indicators_supplier()}</TableHead>
              <TableHead className="text-right whitespace-nowrap">
                <SortableHeader
                  field="CONTRACT_SUM_DIFF_PERCENT"
                  sort={sort}
                  onSort={setSort}
                  className="justify-end"
                >
                  {m.public_indicators_sum_change()}
                </SortableHeader>
              </TableHead>
              <TableHead className={METHOD_COLUMN_CLASS}>
                {m.public_indicators_procurement_method()}
              </TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {(data?.contractSumIncreases ?? []).map((item) => (
              <TableRow key={String(item.id)}>
                <TableCell className="font-mono text-xs text-muted-foreground">
                  {String(item.id)}
                </TableCell>
                <TableCell>{renderContractLink(item.firstId)}</TableCell>
                <TableCell>{renderContractLink(item.lastId)}</TableCell>
                <TableCell>
                  <CompanyCell
                    name={localizedName(item.customer, locale)}
                    bin={item.customer?.bin}
                  />
                </TableCell>
                <TableCell>
                  <CompanyCell
                    name={localizedName(item.supplier, locale)}
                    bin={item.supplier?.bin}
                  />
                </TableCell>
                <TableCell className="text-right text-sm font-medium">
                  {item.contractSumDiffPercent != null
                    ? `+${item.contractSumDiffPercent.toFixed(1)}%`
                    : "—"}
                </TableCell>
                <TableCell className={METHOD_CELL_CLASS}>
                  {localizedTradeMethod(item, locale) || "—"}
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      </TableShell>
    </IndicatorLayout>
  );
}

function PublicContractFragmentationSection({
  initialYear,
}: {
  initialYear: number;
}) {
  const locale = getLocale();
  const [page, setPage] = useState(1);
  const [searchText, setSearchText] = useState("");
  const [searchVariant, setSearchVariant] =
    useState<(typeof SEARCH_VARIANTS)[number]>("customer");
  const [year, setYear] = useState<number | undefined>(initialYear);
  const [sort, setSort] = useState("");
  const [truCode, setTruCode] = useState("");
  const [truCodeInput, setTruCodeInput] = useState("");

  const { data, isLoading, isFetching } = usePublicContractFragmentations({
    pagination: { page, limit: PAGE_SIZE },
    searchText: buildSearchOptions(searchText, searchVariant),
    year: year ?? initialYear,
    status: PUBLIC_INDICATOR_STATUS,
    truCode: truCode || undefined,
    sortCriteria: buildSortCriteria(sort, SortIndicator.CONTRACT_FRAGMENTATION),
  });

  return (
    <IndicatorLayout
      label={m.indicator_contract_fragmentation()}
      totalCount={data?.page?.totalCount}
      searchVariant={searchVariant}
      searchText={searchText}
      onSearchVariantChange={(v) => {
        setSearchVariant(v);
        setPage(1);
      }}
      onSearchTextChange={(v) => {
        setSearchText(v);
        setPage(1);
      }}
      years={PUBLIC_YEARS}
      year={year}
      onYearChange={(v) => {
        setYear(v);
        setPage(1);
      }}
      page={page}
      totalPages={data?.page?.totalPages ?? 1}
      onPageChange={setPage}
      isLoading={isLoading}
      isFetching={isFetching}
      className="pt-4"
      contentClassName="overflow-hidden rounded-lg border border-border/60 bg-background/75"
      filters={
        <div className="flex gap-1">
          <Input
            className="h-9 w-32 font-mono text-sm"
            placeholder={m.public_indicators_tru_code_placeholder()}
            value={truCodeInput}
            onChange={(e) => setTruCodeInput(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === "Enter") {
                e.preventDefault();
                setTruCode(truCodeInput.trim());
                setPage(1);
              }
            }}
          />
          {truCode ? (
            <Button
              variant="outline"
              size="sm"
              className="h-9"
              onClick={() => {
                setTruCode("");
                setTruCodeInput("");
                setPage(1);
              }}
            >
              ×
            </Button>
          ) : null}
        </div>
      }
    >
      <TableShell>
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead className="w-20 whitespace-nowrap">
                <SortableHeader field="ID" sort={sort} onSort={setSort}>
                  ID
                </SortableHeader>
              </TableHead>
              <TableHead>{m.public_indicators_customer()}</TableHead>
              <TableHead>{m.public_indicators_supplier()}</TableHead>
              <TableHead className="w-36 whitespace-nowrap">
                {m.public_indicators_tru_code()}
              </TableHead>
              <TableHead className={METHOD_COLUMN_CLASS}>
                {m.public_indicators_procurement_method()}
              </TableHead>
              <TableHead className="text-right whitespace-nowrap">
                <SortableHeader
                  field="COUNT"
                  sort={sort}
                  onSort={setSort}
                  className="justify-end"
                >
                  {m.public_indicators_count()}
                </SortableHeader>
              </TableHead>
              <TableHead className="text-right whitespace-nowrap">
                {m.public_indicators_sum()}
              </TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {(data?.contractFragmentations ?? []).map((item) => (
              <TableRow key={String(item.id)}>
                <TableCell className="font-mono text-xs text-muted-foreground">
                  {String(item.id)}
                </TableCell>
                <TableCell>
                  <CompanyCell
                    name={localizedName(item.customer, locale)}
                    bin={item.customer?.bin}
                  />
                </TableCell>
                <TableCell>
                  <CompanyCell
                    name={localizedName(item.supplier, locale)}
                    bin={item.supplier?.bin}
                  />
                </TableCell>
                <TableCell className="whitespace-nowrap">
                  {renderTruTooltip(item.refEnstruCode, item.refEnstruName)}
                </TableCell>
                <TableCell className={METHOD_CELL_CLASS}>
                  {localizedTradeMethod(item, locale) || "—"}
                </TableCell>
                <TableCell className="text-right font-medium">
                  {item.contractCount ?? "—"}
                </TableCell>
                <TableCell className="text-right font-medium">
                  {item.totalSum != null ? formatCurrency(item.totalSum) : "—"}
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      </TableShell>
    </IndicatorLayout>
  );
}

function usePublicIndicatorListState(initialYear: number) {
  const [page, setPage] = useState(1);
  const [searchText, setSearchTextValue] = useState("");
  const [searchVariant, setSearchVariantValue] =
    useState<(typeof SEARCH_VARIANTS)[number]>("customer");
  const [year, setYearValue] = useState<number | undefined>(initialYear);
  const resetPage = () => setPage(1);
  return {
    page,
    setPage,
    searchText,
    searchVariant,
    year,
    setSearchText(value: string) {
      setSearchTextValue(value);
      resetPage();
    },
    setSearchVariant(value: (typeof SEARCH_VARIANTS)[number]) {
      setSearchVariantValue(value);
      resetPage();
    },
    setYear(value: number | undefined) {
      setYearValue(value);
      resetPage();
    },
    resetPage,
  };
}

function PublicSuperDumpingSection({ initialYear }: { initialYear: number }) {
  const state = usePublicIndicatorListState(initialYear);
  const [sort, setSort] = useState("");
  const [faktTradeMethod, setFaktTradeMethod] = useState<string | undefined>();
  const methods = usePublicSuperDumpingFaktTradeMethods();
  const query = usePublicSuperDumpingContracts({
    pagination: { page: state.page, limit: PAGE_SIZE },
    searchText: buildSearchOptions(state.searchText, state.searchVariant),
    year: state.year ?? initialYear,
    status: PUBLIC_INDICATOR_STATUS,
    sortCriteria: buildSortCriteria(sort, SortIndicator.SUPER_DUMPING),
    faktTradeMethod,
  });
  return (
    <PublicDumpingTable
      label={m.indicator_super_dumping()}
      state={state}
      sort={sort}
      onSort={setSort}
      faktTradeMethod={faktTradeMethod}
      onFaktTradeMethodChange={(value) => {
        setFaktTradeMethod(value);
        state.resetPage();
      }}
      methods={methods.data?.faktTradeMethods}
      query={query}
    />
  );
}

function PublicMinimalDumpingSection({ initialYear }: { initialYear: number }) {
  const state = usePublicIndicatorListState(initialYear);
  const [sort, setSort] = useState("");
  const [faktTradeMethod, setFaktTradeMethod] = useState<string | undefined>();
  const methods = usePublicMinimalDumpingFaktTradeMethods();
  const query = usePublicMinimalDumpingContracts({
    pagination: { page: state.page, limit: PAGE_SIZE },
    searchText: buildSearchOptions(state.searchText, state.searchVariant),
    year: state.year ?? initialYear,
    status: PUBLIC_INDICATOR_STATUS,
    sortCriteria: buildSortCriteria(sort, SortIndicator.MINIMAL_DUMPING),
    faktTradeMethod,
  });
  return (
    <PublicDumpingTable
      label={m.indicator_minimal_dumping()}
      state={state}
      sort={sort}
      onSort={setSort}
      faktTradeMethod={faktTradeMethod}
      onFaktTradeMethodChange={(value) => {
        setFaktTradeMethod(value);
        state.resetPage();
      }}
      methods={methods.data?.faktTradeMethods}
      query={query}
    />
  );
}

type DumpingQuery =
  | ReturnType<typeof usePublicSuperDumpingContracts>
  | ReturnType<typeof usePublicMinimalDumpingContracts>;
type PublicIndicatorListState = ReturnType<typeof usePublicIndicatorListState>;

function PublicDumpingTable({
  label,
  state,
  sort,
  onSort,
  faktTradeMethod,
  onFaktTradeMethodChange,
  methods,
  query,
}: {
  label: string;
  state: PublicIndicatorListState;
  sort: string;
  onSort: (value: string) => void;
  faktTradeMethod?: string;
  onFaktTradeMethodChange: (value: string | undefined) => void;
  methods?: string[];
  query: DumpingQuery;
}) {
  const locale = getLocale();
  const items = query.data?.contracts ?? [];
  return (
    <IndicatorLayout
      label={label}
      totalCount={query.data?.page?.totalCount}
      searchVariant={state.searchVariant}
      searchText={state.searchText}
      onSearchVariantChange={state.setSearchVariant}
      onSearchTextChange={state.setSearchText}
      years={PUBLIC_YEARS}
      year={state.year}
      onYearChange={state.setYear}
      page={state.page}
      totalPages={query.data?.page?.totalPages ?? 1}
      onPageChange={state.setPage}
      isLoading={query.isLoading}
      isFetching={query.isFetching}
      className="pt-4"
      contentClassName="overflow-hidden rounded-lg border border-border/60 bg-background/75"
      filters={
        <MethodPicker
          value={faktTradeMethod}
          onChange={onFaktTradeMethodChange}
          methods={methods}
          disableInternalFetch
        />
      }
    >
      <TableShell>
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead className="w-20 whitespace-nowrap">
                <SortableHeader field="ID" sort={sort} onSort={onSort}>
                  ID
                </SortableHeader>
              </TableHead>
              <TableHead>{m.public_indicators_customer()}</TableHead>
              <TableHead>{m.public_indicators_supplier()}</TableHead>
              <TableHead className="text-right whitespace-nowrap">
                <SortableHeader
                  field="TOTAL_PLANNED_SUM"
                  sort={sort}
                  onSort={onSort}
                  className="justify-end"
                >
                  {m.public_indicators_planned_sum()}
                </SortableHeader>
              </TableHead>
              <TableHead className="text-right whitespace-nowrap">
                <SortableHeader
                  field="TOTAL_CONTRACT_SUM"
                  sort={sort}
                  onSort={onSort}
                  className="justify-end"
                >
                  {m.public_indicators_sum()}
                </SortableHeader>
              </TableHead>
              <TableHead className="text-right whitespace-nowrap">
                <SortableHeader
                  field="DUMPING_PERCENTAGE"
                  sort={sort}
                  onSort={onSort}
                  className="justify-end"
                >
                  {m.public_indicators_dumping()}
                </SortableHeader>
              </TableHead>
              <TableHead className={METHOD_COLUMN_CLASS}>
                {m.public_indicators_procurement_method()}
              </TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {items.map((item) => (
              <TableRow key={String(item.id)}>
                <TableCell className="font-mono text-xs text-muted-foreground">
                  {String(item.id)}
                </TableCell>
                <TableCell>
                  <CompanyCell
                    name={localizedName(item.customer, locale)}
                    bin={item.customer?.bin}
                  />
                </TableCell>
                <TableCell>
                  <CompanyCell
                    name={localizedName(item.supplier, locale)}
                    bin={item.supplier?.bin}
                  />
                </TableCell>
                <TableCell className="text-right font-medium whitespace-nowrap">
                  {item.totalPlannedSum != null
                    ? formatCurrency(item.totalPlannedSum)
                    : "—"}
                </TableCell>
                <TableCell className="text-right font-medium whitespace-nowrap">
                  {item.totalContractSum != null
                    ? formatCurrency(item.totalContractSum)
                    : "—"}
                </TableCell>
                <TableCell className="text-right font-medium whitespace-nowrap">
                  {item.dumpingPercentage != null
                    ? formatPercent(-item.dumpingPercentage)
                    : "—"}
                </TableCell>
                <TableCell className={METHOD_CELL_CLASS}>
                  {localizedTradeMethod(item, locale) || "—"}
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      </TableShell>
    </IndicatorLayout>
  );
}

function PublicAcceleratedPaymentsSection({
  initialYear,
}: {
  initialYear: number;
}) {
  const locale = getLocale();
  const [page, setPage] = useState(1);
  const [searchText, setSearchText] = useState("");
  const [searchVariant, setSearchVariant] =
    useState<(typeof SEARCH_VARIANTS)[number]>("customer");
  const [year, setYear] = useState<number | undefined>(initialYear);
  const [sort, setSort] = useState("");
  const { data, isLoading, isFetching } = usePublicAcceleratedPayments({
    pagination: { page, limit: PAGE_SIZE },
    searchText: buildSearchOptions(searchText, searchVariant),
    year: year ?? initialYear,
    status: PUBLIC_INDICATOR_STATUS,
    sortCriteria: buildSortCriteria(sort, SortIndicator.ACCELERATED_PAYMENTS),
  });
  return (
    <IndicatorLayout
      label={m.indicator_accelerated_payments()}
      totalCount={data?.page?.totalCount}
      searchVariant={searchVariant}
      searchText={searchText}
      onSearchVariantChange={(v) => {
        setSearchVariant(v);
        setPage(1);
      }}
      onSearchTextChange={(v) => {
        setSearchText(v);
        setPage(1);
      }}
      years={PUBLIC_YEARS}
      year={year}
      onYearChange={(v) => {
        setYear(v);
        setPage(1);
      }}
      page={page}
      totalPages={data?.page?.totalPages ?? 1}
      onPageChange={setPage}
      isLoading={isLoading}
      isFetching={isFetching}
      className="pt-4"
      contentClassName="overflow-hidden rounded-lg border border-border/60 bg-background/75"
    >
      <TableShell>
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead className="w-20 whitespace-nowrap">
                <SortableHeader field="ID" sort={sort} onSort={setSort}>
                  ID
                </SortableHeader>
              </TableHead>
              <TableHead className="whitespace-nowrap">
                <SortableHeader
                  field="CONTRACT_NUMBER_SYS"
                  sort={sort}
                  onSort={setSort}
                >
                  {m.public_indicators_contract_number()}
                </SortableHeader>
              </TableHead>
              <TableHead>{m.public_indicators_customer()}</TableHead>
              <TableHead>{m.public_indicators_supplier()}</TableHead>
              <TableHead className="whitespace-nowrap">
                <SortableHeader field="CRDATE" sort={sort} onSort={setSort}>
                  {m.public_indicators_created_at()}
                </SortableHeader>
              </TableHead>
              <TableHead className="whitespace-nowrap">
                <SortableHeader field="PAY_DATE" sort={sort} onSort={setSort}>
                  {m.public_indicators_payment_date()}
                </SortableHeader>
              </TableHead>
              <TableHead className="text-right whitespace-nowrap">
                <SortableHeader
                  field="PAY_SUM"
                  sort={sort}
                  onSort={setSort}
                  className="justify-end"
                >
                  {m.public_indicators_payment_amount()}
                </SortableHeader>
              </TableHead>
              <TableHead className={METHOD_COLUMN_CLASS}>
                {m.public_indicators_procurement_method()}
              </TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {(data?.payments ?? []).map((item) => (
              <TableRow key={String(item.id)}>
                <TableCell className="font-mono text-xs text-muted-foreground">
                  {String(item.id)}
                </TableCell>
                <TableCell className="font-mono text-xs">
                  {item.contractNumberSys || "—"}
                </TableCell>
                <TableCell>
                  <CompanyCell
                    name={localizedName(item.customer, locale)}
                    bin={item.customer?.bin}
                  />
                </TableCell>
                <TableCell>
                  <CompanyCell
                    name={localizedName(item.supplier, locale)}
                    bin={item.supplier?.bin}
                  />
                </TableCell>
                <TableCell className="text-sm whitespace-nowrap text-muted-foreground">
                  {formatDate(item.crdate)}
                </TableCell>
                <TableCell className="text-sm whitespace-nowrap text-muted-foreground">
                  {formatDate(item.payDate)}
                </TableCell>
                <TableCell className="text-right font-medium">
                  {item.paySum != null ? formatCurrency(item.paySum) : "—"}
                </TableCell>
                <TableCell className={METHOD_CELL_CLASS}>
                  {localizedTradeMethod(item, locale) || "—"}
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      </TableShell>
    </IndicatorLayout>
  );
}

function PublicAnomalousPricesSection({
  initialYear,
}: {
  initialYear: number;
}) {
  const locale = getLocale();
  const [page, setPage] = useState(1);
  const [searchText, setSearchText] = useState("");
  const [searchVariant, setSearchVariant] =
    useState<(typeof SEARCH_VARIANTS)[number]>("customer");
  const [year, setYear] = useState<number | undefined>(initialYear);
  const [sort, setSort] = useState("");
  const [truCode, setTruCode] = useState("");
  const [truCodeInput, setTruCodeInput] = useState("");
  const [deviationType, setDeviationType] = useState<number | undefined>();
  const { data, isLoading, isFetching } = usePublicAnomalousPrices({
    pagination: { page, limit: PAGE_SIZE },
    searchText: buildSearchOptions(searchText, searchVariant),
    year: year ?? initialYear,
    status: PUBLIC_INDICATOR_STATUS,
    truCode: truCode || undefined,
    deviationType,
    sortCriteria: buildSortCriteria(sort, SortIndicator.ANOMALOUS_PRICES),
  });
  return (
    <IndicatorLayout
      label={m.indicator_anomalous_prices()}
      totalCount={data?.page?.totalCount}
      searchVariant={searchVariant}
      searchText={searchText}
      onSearchVariantChange={(v) => {
        setSearchVariant(v);
        setPage(1);
      }}
      onSearchTextChange={(v) => {
        setSearchText(v);
        setPage(1);
      }}
      years={PUBLIC_YEARS}
      year={year}
      onYearChange={(v) => {
        setYear(v);
        setPage(1);
      }}
      page={page}
      totalPages={data?.page?.totalPages ?? 1}
      onPageChange={setPage}
      isLoading={isLoading}
      isFetching={isFetching}
      className="pt-4"
      contentClassName="overflow-hidden rounded-lg border border-border/60 bg-background/75"
      filters={
        <div className="flex flex-wrap gap-3">
          <Select
            value={(deviationType ?? 0).toString()}
            onValueChange={(v) => {
              setDeviationType(v === "0" ? undefined : Number(v));
              setPage(1);
            }}
          >
            <SelectTrigger className="w-52">
              <SelectValue placeholder={m.public_indicators_deviation_type()} />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="0">{m.public_indicators_all()}</SelectItem>
              <SelectItem value={DeviationType.OVERPRICED.toString()}>
                {m.public_indicators_overpriced()}
              </SelectItem>
              <SelectItem value={DeviationType.UNDERPRICED.toString()}>
                {m.public_indicators_underpriced()}
              </SelectItem>
            </SelectContent>
          </Select>
          <div className="flex gap-1">
            <Input
              className="h-9 w-52 rounded-full font-mono text-sm"
              placeholder={m.public_indicators_tru_code_placeholder()}
              value={truCodeInput}
              onChange={(e) => setTruCodeInput(e.target.value)}
              onKeyDown={(e) => {
                if (e.key === "Enter") {
                  e.preventDefault();
                  setTruCode(truCodeInput.trim());
                  setPage(1);
                }
              }}
            />
            {truCode ? (
              <button
                className="h-9 rounded-full border px-3 text-sm text-muted-foreground hover:bg-muted"
                onClick={() => {
                  setTruCode("");
                  setTruCodeInput("");
                  setPage(1);
                }}
              >
                ×
              </button>
            ) : null}
          </div>
        </div>
      }
    >
      <TableShell>
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead className="w-20 whitespace-nowrap">
                <SortableHeader field="ID" sort={sort} onSort={setSort}>
                  ID
                </SortableHeader>
              </TableHead>
              <TableHead>{m.public_indicators_customer()}</TableHead>
              <TableHead>{m.public_indicators_supplier()}</TableHead>
              <TableHead className="w-40 whitespace-nowrap">
                {m.public_indicators_tru_code()}
              </TableHead>
              <TableHead className="text-right whitespace-nowrap">
                <SortableHeader
                  field="ACTUAL_PRICE"
                  sort={sort}
                  onSort={setSort}
                  className="justify-end"
                >
                  {m.public_indicators_sum()}
                </SortableHeader>
              </TableHead>
              <TableHead className="text-right whitespace-nowrap">
                <SortableHeader
                  field="GOSZAKUP_DEVIATION_PERCENTAGE"
                  sort={sort}
                  onSort={setSort}
                  className="justify-end"
                >
                  {m.public_indicators_deviation_type()}
                </SortableHeader>
              </TableHead>
              <TableHead className="whitespace-nowrap">
                {m.public_indicators_deviation_type()}
              </TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {(data?.anomalousPrices ?? []).map((item) => {
              const medianPrice =
                item.goszakupMedianPrice ?? item.enstruMedianPrice;
              const deviationPercentage =
                item.goszakupDeviationPercentage ??
                item.enstruDeviationPercentage;
              const isOverpriced =
                item.actualPrice != null &&
                medianPrice != null &&
                item.actualPrice >= medianPrice;
              return (
                <TableRow key={String(item.id)}>
                  <TableCell className="font-mono text-xs text-muted-foreground">
                    {String(item.id)}
                  </TableCell>
                  <TableCell>
                    <CompanyCell
                      name={
                        localizedName(item.customer, locale) || item.customerBin
                      }
                      bin={item.customerBin}
                    />
                  </TableCell>
                  <TableCell>
                    <CompanyCell
                      name={
                        localizedName(item.supplier, locale) || item.supplierBin
                      }
                      bin={item.supplierBin}
                    />
                  </TableCell>
                  <TableCell>
                    {item.refEnstruCode ? (
                      <TruCodeLabel
                        code={item.refEnstruCode}
                        name={item.refEnstruName}
                      />
                    ) : (
                      "—"
                    )}
                  </TableCell>
                  <TableCell className="text-right font-medium">
                    {item.actualPrice != null
                      ? formatCurrency(item.actualPrice)
                      : "—"}
                  </TableCell>
                  <TableCell className="text-right font-medium">
                    {deviationPercentage != null
                      ? `${isOverpriced ? "+" : "-"}${Math.abs(deviationPercentage).toFixed(1)}%`
                      : "—"}
                  </TableCell>
                  <TableCell>
                    {medianPrice == null
                      ? "—"
                      : isOverpriced
                        ? m.public_indicators_overpriced()
                        : m.public_indicators_underpriced()}
                  </TableCell>
                </TableRow>
              );
            })}
          </TableBody>
        </Table>
      </TableShell>
    </IndicatorLayout>
  );
}

function PublicPartnershipIntensitySection({
  initialYear,
}: {
  initialYear: number;
}) {
  const locale = getLocale();
  const [page, setPage] = useState(1);
  const [searchText, setSearchText] = useState("");
  const [searchVariant, setSearchVariant] =
    useState<(typeof SEARCH_VARIANTS)[number]>("customer");
  const [year, setYear] = useState<number | undefined>(initialYear);
  const [sort, setSort] = useState("");
  const { data, isLoading, isFetching } = usePublicPartnershipIntensities({
    pagination: { page, limit: PAGE_SIZE },
    searchText: buildSearchOptions(searchText, searchVariant),
    year: year ?? initialYear,
    status: PUBLIC_INDICATOR_STATUS,
    sortCriteria: buildSortCriteria(sort, SortIndicator.PARTNERSHIP_INTENSITY),
  });
  return (
    <IndicatorLayout
      label={m.indicator_partnership_intensity()}
      totalCount={data?.page?.totalCount}
      searchVariant={searchVariant}
      searchText={searchText}
      onSearchVariantChange={(v) => {
        setSearchVariant(v);
        setPage(1);
      }}
      onSearchTextChange={(v) => {
        setSearchText(v);
        setPage(1);
      }}
      years={PUBLIC_YEARS}
      year={year}
      onYearChange={(v) => {
        setYear(v);
        setPage(1);
      }}
      page={page}
      totalPages={data?.page?.totalPages ?? 1}
      onPageChange={setPage}
      isLoading={isLoading}
      isFetching={isFetching}
      className="pt-4"
      contentClassName="overflow-hidden rounded-lg border border-border/60 bg-background/75"
    >
      <TableShell>
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead className="w-20 whitespace-nowrap">
                <SortableHeader field="ID" sort={sort} onSort={setSort}>
                  ID
                </SortableHeader>
              </TableHead>
              <TableHead>{m.public_indicators_customer()}</TableHead>
              <TableHead>{m.public_indicators_supplier()}</TableHead>
              <TableHead className="text-right whitespace-nowrap">
                <SortableHeader
                  field="CUSTOMER_PERCENTAGE"
                  sort={sort}
                  onSort={setSort}
                  className="justify-end"
                >
                  {m.public_indicators_customer_percent()}
                </SortableHeader>
              </TableHead>
              <TableHead className="text-right whitespace-nowrap">
                <SortableHeader
                  field="SUPPLIER_PERCENTAGE"
                  sort={sort}
                  onSort={setSort}
                  className="justify-end"
                >
                  {m.public_indicators_supplier_percent()}
                </SortableHeader>
              </TableHead>
              <TableHead className="text-right whitespace-nowrap">
                <SortableHeader
                  field="COUNT"
                  sort={sort}
                  onSort={setSort}
                  className="justify-end"
                >
                  {m.public_indicators_contracts()}
                </SortableHeader>
              </TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {(data?.pairs ?? []).map((item) => (
              <TableRow key={String(item.id)}>
                <TableCell className="font-mono text-xs text-muted-foreground">
                  {String(item.id)}
                </TableCell>
                <TableCell>
                  <CompanyCell
                    name={localizedName(item.customer, locale)}
                    bin={item.customer?.bin}
                  />
                </TableCell>
                <TableCell>
                  <CompanyCell
                    name={localizedName(item.supplier, locale)}
                    bin={item.supplier?.bin}
                  />
                </TableCell>
                <TableCell className="text-right font-medium">
                  {item.customerPercentage != null
                    ? `${item.customerPercentage.toFixed(1)}%`
                    : "—"}
                </TableCell>
                <TableCell className="text-right font-medium">
                  {item.supplierPercentage != null
                    ? `${item.supplierPercentage.toFixed(1)}%`
                    : "—"}
                </TableCell>
                <TableCell className="text-right font-medium">
                  {item.count ?? "—"}
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      </TableShell>
    </IndicatorLayout>
  );
}

function PublicJointBiddersSection({ initialYear }: { initialYear: number }) {
  const locale = getLocale();
  const [page, setPage] = useState(1);
  const [searchText, setSearchText] = useState("");
  const [searchVariant, setSearchVariant] =
    useState<(typeof SEARCH_VARIANTS)[number]>("customer");
  const [year, setYear] = useState<number | undefined>(initialYear);
  const [sort, setSort] = useState("");
  const [participantCount, setParticipantCount] = useState(2);
  const [filterBins, setFilterBins] = useState<string[]>([]);
  const [binInput, setBinInput] = useState("");
  const effectiveCount =
    filterBins.length >= 2 ? filterBins.length : participantCount;
  const { data, isLoading, isFetching } = usePublicJointBidders({
    pagination: { page, limit: PAGE_SIZE },
    searchText: buildSearchOptions(searchText, searchVariant),
    year: year ?? initialYear,
    status: PUBLIC_INDICATOR_STATUS,
    filterBins: filterBins.length ? filterBins : undefined,
    participantCount: effectiveCount,
    sortCriteria: buildSortCriteria(sort, SortIndicator.JOINT_BIDDERS),
  });
  const addBin = () => {
    const trimmed = binInput.trim();
    if (
      !trimmed ||
      filterBins.includes(trimmed) ||
      filterBins.length >= MAX_BINS
    )
      return;
    setFilterBins([...filterBins, trimmed]);
    setBinInput("");
    setPage(1);
  };
  return (
    <IndicatorLayout
      label={m.indicator_joint_bidders()}
      totalCount={data?.page?.totalCount}
      searchVariant={searchVariant}
      searchText={searchText}
      onSearchVariantChange={(v) => {
        setSearchVariant(v);
        setPage(1);
      }}
      onSearchTextChange={(v) => {
        setSearchText(v);
        setPage(1);
      }}
      years={PUBLIC_YEARS}
      year={year}
      onYearChange={(v) => {
        setYear(v);
        setPage(1);
      }}
      filterRows={
        <div className="flex flex-wrap gap-4">
          <div className="flex flex-col gap-1">
            <p className="text-xs text-muted-foreground">
              {m.public_indicators_participant_count()}
            </p>
            <div className="flex gap-1">
              {[2, 3].map((n) => (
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
          <div className="flex flex-col gap-1">
            <p className="text-xs text-muted-foreground">
              {m.public_indicators_bin_filter()}
            </p>
            <div className="flex flex-wrap items-center gap-2">
              {filterBins.map((bin) => (
                <Badge key={bin} variant="secondary" className="gap-1 pr-1">
                  {bin}
                  <button
                    onClick={() => {
                      setFilterBins(filterBins.filter((b) => b !== bin));
                      setPage(1);
                    }}
                    className="rounded p-0.5 hover:bg-muted-foreground/20"
                  >
                    <X className="h-3 w-3" />
                  </button>
                </Badge>
              ))}
              {filterBins.length < MAX_BINS ? (
                <div className="flex gap-1">
                  <Input
                    className="h-7 w-40 text-xs"
                    placeholder={m.public_indicators_add_bin()}
                    value={binInput}
                    onChange={(e) => setBinInput(e.target.value)}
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
                    disabled={!binInput.trim()}
                  >
                    +
                  </Button>
                </div>
              ) : null}
            </div>
          </div>
        </div>
      }
      page={page}
      totalPages={data?.page?.totalPages ?? 1}
      onPageChange={setPage}
      isLoading={isLoading}
      isFetching={isFetching}
      className="pt-4"
      contentClassName="overflow-hidden rounded-lg border border-border/60 bg-background/75"
    >
      <TableShell>
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead className="w-20 whitespace-nowrap">
                <SortableHeader field="ID" sort={sort} onSort={setSort}>
                  ID
                </SortableHeader>
              </TableHead>
              <TableHead>
                {m.public_indicators_participant({ index: 1 })}
              </TableHead>
              <TableHead>
                {m.public_indicators_participant({ index: 2 })}
              </TableHead>
              {effectiveCount >= 3 ? (
                <TableHead>
                  {m.public_indicators_participant({ index: 3 })}
                </TableHead>
              ) : null}
              {effectiveCount >= 4 ? (
                <TableHead>
                  {m.public_indicators_participant({ index: 4 })}
                </TableHead>
              ) : null}
              <TableHead className="text-right whitespace-nowrap">
                <SortableHeader
                  field="JOINT_TENDER_COUNT"
                  sort={sort}
                  onSort={setSort}
                  className="justify-end"
                >
                  {m.public_indicators_joint_tenders()}
                </SortableHeader>
              </TableHead>
              <TableHead className="text-right whitespace-nowrap">
                <SortableHeader
                  field="PARTICIPANT_1_PERCENTAGE"
                  sort={sort}
                  onSort={setSort}
                  className="justify-end"
                >
                  {m.public_indicators_participant_percent({ index: 1 })}
                </SortableHeader>
              </TableHead>
              <TableHead className="text-right whitespace-nowrap">
                <SortableHeader
                  field="PARTICIPANT_2_PERCENTAGE"
                  sort={sort}
                  onSort={setSort}
                  className="justify-end"
                >
                  {m.public_indicators_participant_percent({ index: 2 })}
                </SortableHeader>
              </TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {(data?.jointBidders ?? []).map((item) => (
              <TableRow key={String(item.id)}>
                <TableCell className="font-mono text-xs text-muted-foreground">
                  {String(item.id)}
                </TableCell>
                <TableCell>
                  <CompanyCell
                    name={
                      localizedName(item.participant1, locale) ||
                      item.participantBin1
                    }
                    bin={item.participantBin1}
                  />
                </TableCell>
                <TableCell>
                  <CompanyCell
                    name={
                      localizedName(item.participant2, locale) ||
                      item.participantBin2
                    }
                    bin={item.participantBin2}
                  />
                </TableCell>
                {effectiveCount >= 3 ? (
                  <TableCell>
                    <CompanyCell
                      name={
                        localizedName(item.participant3, locale) ||
                        item.participantBin3
                      }
                      bin={item.participantBin3}
                    />
                  </TableCell>
                ) : null}
                {effectiveCount >= 4 ? (
                  <TableCell>
                    <CompanyCell
                      name={
                        localizedName(item.participant4, locale) ||
                        item.participantBin4
                      }
                      bin={item.participantBin4}
                    />
                  </TableCell>
                ) : null}
                <TableCell className="text-right font-medium">
                  {item.jointTenderCount ?? "—"}
                </TableCell>
                <TableCell className="text-right font-medium">
                  {item.participant1Percentage != null
                    ? `${item.participant1Percentage.toFixed(1)}%`
                    : "—"}
                </TableCell>
                <TableCell className="text-right font-medium">
                  {item.participant2Percentage != null
                    ? `${item.participant2Percentage.toFixed(1)}%`
                    : "—"}
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      </TableShell>
    </IndicatorLayout>
  );
}

function TableShell({ children }: { children: React.ReactNode }) {
  return <div className="max-w-full overflow-x-auto">{children}</div>;
}

function CompanyCell({
  name,
  bin,
}: {
  name?: string | null;
  bin?: string | null;
}) {
  return (
    <div className="min-w-[220px] space-y-1">
      <p className="text-sm leading-5 break-words">{name ?? "—"}</p>
      {bin ? <BinLabel bin={bin} name={name ?? undefined} linkable /> : null}
    </div>
  );
}

function buildSearchOptions(
  searchText: string,
  searchVariant: (typeof SEARCH_VARIANTS)[number],
) {
  if (!searchText) return undefined;
  return {
    id: searchVariant === "id" ? searchText : "",
    customer: searchVariant === "customer" ? searchText : "",
    supplier: searchVariant === "supplier" ? searchText : "",
  };
}

function renderContractLink(id?: bigint) {
  return id ? (
    <a
      href={createContractURL(id)}
      target="_blank"
      rel="noopener noreferrer"
      className="flex items-center gap-1 font-mono text-xs text-sky-600 underline-offset-4 hover:text-sky-500 hover:underline dark:text-sky-400 dark:hover:text-sky-300"
    >
      {String(id)}
      <ExternalLink className="h-2.5 w-2.5 shrink-0 opacity-60" />
    </a>
  ) : (
    "—"
  );
}

function renderTruTooltip(code?: string, name?: string | null) {
  return code ? (
    <TooltipProvider>
      <Tooltip>
        <TooltipTrigger asChild>
          <span className="cursor-help font-mono text-xs underline decoration-dotted">
            {code}
          </span>
        </TooltipTrigger>
        <TooltipContent>
          <p className="max-w-xs text-xs">{name ?? code}</p>
        </TooltipContent>
      </Tooltip>
    </TooltipProvider>
  ) : (
    "—"
  );
}

function TruCodeLabel({ code, name }: { code: string; name?: string | null }) {
  const content = useMemo(() => name || code, [name, code]);
  return (
    <Popover>
      <PopoverTrigger asChild>
        <button className="cursor-help text-left font-mono text-xs break-all underline decoration-dotted underline-offset-4">
          {code}
        </button>
      </PopoverTrigger>
      <PopoverContent className="w-80 p-3" side="top" align="start">
        <div className="flex items-start gap-2">
          <FileText className="mt-0.5 h-4 w-4 shrink-0 text-muted-foreground" />
          <div className="min-w-0">
            <p className="text-sm leading-tight font-medium">{content}</p>
            <p className="mt-0.5 font-mono text-xs text-muted-foreground">
              {m.public_indicators_tru_code_label({ code })}
            </p>
          </div>
        </div>
      </PopoverContent>
    </Popover>
  );
}
