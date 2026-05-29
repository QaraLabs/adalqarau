import { ChevronDown, ExternalLink, FileText, X } from "lucide-react";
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
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from "@/components/ui/tooltip";
import { formatCurrency, formatDate, formatPercent } from "@/lib/formatters";
import { createContractURL } from "@/lib/goszakup";
import { useLocale } from "@/lib/i18n";
import type { Locale } from "@/lib/i18n";
import { localizedName, localizedTradeMethod } from "@/lib/localized-domain";
import { buildSortCriteria } from "@/lib/sort";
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
} from "@/shared/api/indicators/public-indicators";
import { SortIndicator } from "@/shared/api/proto";

const PAGE_SIZE = 20;
const PUBLIC_YEARS = [2016, 2017, 2018, 2019];
const SEARCH_VARIANTS = ["customer", "supplier", "id"] as const;
const MAX_BINS = 4;
const METHOD_COLUMN_CLASS = "min-w-[180px] whitespace-normal";
const METHOD_CELL_CLASS =
  "min-w-[180px] whitespace-normal break-words text-xs text-muted-foreground";

const copyByLocale: Record<
  Locale,
  {
    title: string;
    description: string;
    customer: string;
    supplier: string;
    procurementMethod: string;
    truCode: string;
    truCodePlaceholder: string;
    mainContract: string;
    additionalAgreement: string;
    sumChange: string;
    count: string;
    sum: string;
    plannedSum: string;
    dumping: string;
    contractNumber: string;
    createdAt: string;
    paymentDate: string;
    paymentAmount: string;
    deviationType: string;
    all: string;
    overpriced: string;
    underpriced: string;
    customerPercent: string;
    supplierPercent: string;
    contracts: string;
    participantCount: string;
    binFilter: string;
    addBin: string;
    participant: (index: number) => string;
    jointTenders: string;
    participantPercent: (index: number) => string;
    contractSumIncrease: string;
    contractFragmentation: string;
    superDumping: string;
    minimalDumping: string;
    acceleratedPayments: string;
    anomalousPrices: string;
    partnershipIntensity: string;
    jointBidders: string;
    truCodeLabel: (code: string) => string;
  }
> = {
  ru: {
    title: "Индикаторы как в системе",
    description:
      "Здесь доступен тот же формат работы с индикаторами: поиск, фильтры, сортировка и пагинация. Ограничение одно: публично доступны только данные за 2016-2019 годы и без выгрузок.",
    customer: "Заказчик",
    supplier: "Поставщик",
    procurementMethod: "Способ закупки",
    truCode: "Код ТРУ",
    truCodePlaceholder: "Код ТРУ...",
    mainContract: "Осн. договор",
    additionalAgreement: "Доп. соглашение",
    sumChange: "Изм. суммы",
    count: "Кол-во",
    sum: "Сумма",
    plannedSum: "Пл. сумма",
    dumping: "Демпинг",
    contractNumber: "Номер договора",
    createdAt: "Дата создания",
    paymentDate: "Дата оплаты",
    paymentAmount: "Сумма оплаты",
    deviationType: "Тип отклонения",
    all: "Все",
    overpriced: "Завышена",
    underpriced: "Занижена",
    customerPercent: "Заказчик, %",
    supplierPercent: "Исполнитель, %",
    contracts: "Контрактов",
    participantCount: "Число участников",
    binFilter: "Фильтр по БИН (до 4)",
    addBin: "Добавить БИН...",
    participant: (index) => `Участник ${index}`,
    jointTenders: "Совм. тендеров",
    participantPercent: (index) => `% уч.${index}`,
    contractSumIncrease: "Изменение суммы контракта",
    contractFragmentation: "Дробление контракта",
    superDumping: "Супер-демпинг",
    minimalDumping: "Минимальный демпинг",
    acceleratedPayments: "Ускоренные платежи",
    anomalousPrices: "Аномальные цены",
    partnershipIntensity: "Интенсивность партнёрства",
    jointBidders: "Совместные участники",
    truCodeLabel: (code) => `Код ТРУ: ${code}`,
  },
  en: {
    title: "Indicators as in the system",
    description:
      "The same indicator workflow is available here: search, filters, sorting, and pagination. The only limitation is that public access covers 2016-2019 data and does not include exports.",
    customer: "Customer",
    supplier: "Supplier",
    procurementMethod: "Procurement method",
    truCode: "TRU code",
    truCodePlaceholder: "TRU code...",
    mainContract: "Main contract",
    additionalAgreement: "Addendum",
    sumChange: "Sum change",
    count: "Count",
    sum: "Amount",
    plannedSum: "Planned amount",
    dumping: "Dumping",
    contractNumber: "Contract number",
    createdAt: "Created at",
    paymentDate: "Payment date",
    paymentAmount: "Payment amount",
    deviationType: "Deviation type",
    all: "All",
    overpriced: "Overpriced",
    underpriced: "Underpriced",
    customerPercent: "Customer, %",
    supplierPercent: "Supplier, %",
    contracts: "Contracts",
    participantCount: "Number of participants",
    binFilter: "BIN filter (up to 4)",
    addBin: "Add BIN...",
    participant: (index) => `Participant ${index}`,
    jointTenders: "Joint tenders",
    participantPercent: (index) => `% p${index}`,
    contractSumIncrease: "Contract sum increase",
    contractFragmentation: "Contract fragmentation",
    superDumping: "Super-dumping",
    minimalDumping: "Minimal dumping",
    acceleratedPayments: "Accelerated payments",
    anomalousPrices: "Anomalous prices",
    partnershipIntensity: "Partnership intensity",
    jointBidders: "Joint bidders",
    truCodeLabel: (code) => `TRU code: ${code}`,
  },
  kk: {
    title: "Жүйедегідей индикаторлар",
    description:
      "Мұнда индикаторлармен жұмыс істеудің сол форматы қолжетімді: іздеу, сүзгілер, сұрыптау және беттеу. Шектеу біреу: ашық түрде тек 2016-2019 жылдар деректері және экспортсыз режим қолжетімді.",
    customer: "Тапсырыс беруші",
    supplier: "Жеткізуші",
    procurementMethod: "Сатып алу тәсілі",
    truCode: "ТРУ коды",
    truCodePlaceholder: "ТРУ коды...",
    mainContract: "Негізгі шарт",
    additionalAgreement: "Қосымша келісім",
    sumChange: "Сома өзгерісі",
    count: "Саны",
    sum: "Сома",
    plannedSum: "Жоспарлы сома",
    dumping: "Демпинг",
    contractNumber: "Шарт нөмірі",
    createdAt: "Жасалған күні",
    paymentDate: "Төлем күні",
    paymentAmount: "Төлем сомасы",
    deviationType: "Ауытқу түрі",
    all: "Барлығы",
    overpriced: "Жоғары бағаланған",
    underpriced: "Төмен бағаланған",
    customerPercent: "Тапсырыс беруші, %",
    supplierPercent: "Жеткізуші, %",
    contracts: "Шарттар",
    participantCount: "Қатысушылар саны",
    binFilter: "БСН сүзгісі (4-ке дейін)",
    addBin: "БСН қосу...",
    participant: (index) => `${index}-қатысушы`,
    jointTenders: "Бірлескен тендерлер",
    participantPercent: (index) => `% ${index}-қат.`,
    contractSumIncrease: "Шарт сомасының өзгеруі",
    contractFragmentation: "Шартты бөлшектеу",
    superDumping: "Супер-демпинг",
    minimalDumping: "Минималды демпинг",
    acceleratedPayments: "Жеделдетілген төлемдер",
    anomalousPrices: "Аномалды бағалар",
    partnershipIntensity: "Серіктестік қарқындылығы",
    jointBidders: "Бірлескен қатысушылар",
    truCodeLabel: (code) => `ТРУ коды: ${code}`,
  },
};

export function PublicIndicatorSections({
  initialYear,
}: {
  initialYear: number;
}) {
  const { locale } = useLocale();
  const copy = copyByLocale[locale];

  return (
    <section className="space-y-6">
      <div className="space-y-2">
        <h3 className="text-2xl font-semibold tracking-tight">{copy.title}</h3>
        <p className="text-sm leading-7 text-muted-foreground sm:text-base">
          {copy.description}
        </p>
      </div>

      <PublicIndicatorDisclosure title={copy.contractSumIncrease}>
        <PublicContractSumIncreaseSection initialYear={initialYear} />
      </PublicIndicatorDisclosure>
      <PublicIndicatorDisclosure title={copy.contractFragmentation}>
        <PublicContractFragmentationSection initialYear={initialYear} />
      </PublicIndicatorDisclosure>
      <PublicIndicatorDisclosure title={copy.superDumping}>
        <PublicSuperDumpingSection initialYear={initialYear} />
      </PublicIndicatorDisclosure>
      <PublicIndicatorDisclosure title={copy.minimalDumping}>
        <PublicMinimalDumpingSection initialYear={initialYear} />
      </PublicIndicatorDisclosure>
      <PublicIndicatorDisclosure title={copy.acceleratedPayments}>
        <PublicAcceleratedPaymentsSection initialYear={initialYear} />
      </PublicIndicatorDisclosure>
      <PublicIndicatorDisclosure title={copy.anomalousPrices}>
        <PublicAnomalousPricesSection initialYear={initialYear} />
      </PublicIndicatorDisclosure>
      <PublicIndicatorDisclosure title={copy.partnershipIntensity}>
        <PublicPartnershipIntensitySection initialYear={initialYear} />
      </PublicIndicatorDisclosure>
      <PublicIndicatorDisclosure title={copy.jointBidders}>
        <PublicJointBiddersSection initialYear={initialYear} />
      </PublicIndicatorDisclosure>
    </section>
  );
}

function PublicIndicatorDisclosure({
  title,
  children,
}: {
  title: string;
  children: React.ReactNode;
}) {
  return (
    <details className="group overflow-hidden rounded-[1.5rem] border border-border/60 bg-background/50 backdrop-blur-sm">
      <summary className="flex cursor-pointer list-none items-center justify-between gap-3 px-5 py-4 text-base font-semibold marker:hidden">
        <span>{title}</span>
        <ChevronDown className="h-4 w-4 transition-transform group-open:rotate-180" />
      </summary>
      <div className="border-t border-border/50">{children}</div>
    </details>
  );
}

function PublicContractSumIncreaseSection({
  initialYear,
}: {
  initialYear: number;
}) {
  const { locale } = useLocale();
  const copy = copyByLocale[locale];
  const [page, setPage] = useState(1);
  const [searchText, setSearchText] = useState("");
  const [searchVariant, setSearchVariant] =
    useState<(typeof SEARCH_VARIANTS)[number]>("customer");
  const [year, setYear] = useState<number | undefined>(initialYear);
  const [status, setStatus] = useState<number | undefined>();
  const [sort, setSort] = useState("");
  const searchOptions = buildSearchOptions(searchText, searchVariant);
  const { data, isLoading } = usePublicContractSumIncreases({
    pagination: { page, limit: PAGE_SIZE },
    searchText: searchOptions,
    year: year ?? initialYear,
    status,
    sortCriteria: buildSortCriteria(sort, SortIndicator.CONTRACT_SUM_INCREASE),
  });

  return (
    <IndicatorLayout
      label={copy.contractSumIncrease}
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
      status={status}
      onStatusChange={(v) => {
        setStatus(v);
        setPage(1);
      }}
      page={page}
      totalPages={data?.page?.totalPages ?? 1}
      onPageChange={setPage}
      isLoading={isLoading}
      allowAllYears={false}
      className="p-5"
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
                  {copy.mainContract}
                </SortableHeader>
              </TableHead>
              <TableHead className="whitespace-nowrap">
                <SortableHeader field="LAST_ID" sort={sort} onSort={setSort}>
                  {copy.additionalAgreement}
                </SortableHeader>
              </TableHead>
              <TableHead>{copy.customer}</TableHead>
              <TableHead>{copy.supplier}</TableHead>
              <TableHead className="text-right whitespace-nowrap">
                <SortableHeader
                  field="CONTRACT_SUM_DIFF_PERCENT"
                  sort={sort}
                  onSort={setSort}
                  className="justify-end"
                >
                  {copy.sumChange}
                </SortableHeader>
              </TableHead>
              <TableHead className={METHOD_COLUMN_CLASS}>
                {copy.procurementMethod}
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
  const { locale } = useLocale();
  const copy = copyByLocale[locale];
  const [page, setPage] = useState(1);
  const [searchText, setSearchText] = useState("");
  const [searchVariant, setSearchVariant] =
    useState<(typeof SEARCH_VARIANTS)[number]>("customer");
  const [year, setYear] = useState<number | undefined>(initialYear);
  const [status, setStatus] = useState<number | undefined>();
  const [sort, setSort] = useState("");
  const [truCode, setTruCode] = useState("");
  const [truCodeInput, setTruCodeInput] = useState("");

  const { data, isLoading } = usePublicContractFragmentations({
    pagination: { page, limit: PAGE_SIZE },
    searchText: buildSearchOptions(searchText, searchVariant),
    year: year ?? initialYear,
    status,
    truCode: truCode || undefined,
    sortCriteria: buildSortCriteria(sort, SortIndicator.CONTRACT_FRAGMENTATION),
  });

  return (
    <IndicatorLayout
      label={copy.contractFragmentation}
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
      status={status}
      onStatusChange={(v) => {
        setStatus(v);
        setPage(1);
      }}
      page={page}
      totalPages={data?.page?.totalPages ?? 1}
      onPageChange={setPage}
      isLoading={isLoading}
      allowAllYears={false}
      className="p-5"
      contentClassName="overflow-hidden rounded-lg border border-border/60 bg-background/75"
      extraFilters={
        <div className="flex gap-1">
          <Input
            className="h-9 w-32 font-mono text-sm"
            placeholder={copy.truCodePlaceholder}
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
              <TableHead>{copy.customer}</TableHead>
              <TableHead>{copy.supplier}</TableHead>
              <TableHead className="w-36 whitespace-nowrap">
                {copy.truCode}
              </TableHead>
              <TableHead className={METHOD_COLUMN_CLASS}>
                {copy.procurementMethod}
              </TableHead>
              <TableHead className="text-right whitespace-nowrap">
                <SortableHeader
                  field="COUNT"
                  sort={sort}
                  onSort={setSort}
                  className="justify-end"
                >
                  {copy.count}
                </SortableHeader>
              </TableHead>
              <TableHead className="text-right whitespace-nowrap">
                {copy.sum}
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

function PublicSuperDumpingSection({ initialYear }: { initialYear: number }) {
  const { locale } = useLocale();
  const copy = copyByLocale[locale];

  return (
    <PublicDumpingSection
      label={copy.superDumping}
      initialYear={initialYear}
      type="super"
    />
  );
}

function PublicMinimalDumpingSection({ initialYear }: { initialYear: number }) {
  const { locale } = useLocale();
  const copy = copyByLocale[locale];

  return (
    <PublicDumpingSection
      label={copy.minimalDumping}
      initialYear={initialYear}
      type="minimal"
    />
  );
}

function PublicDumpingSection({
  label,
  initialYear,
  type,
}: {
  label: string;
  initialYear: number;
  type: "super" | "minimal";
}) {
  const { locale } = useLocale();
  const copy = copyByLocale[locale];
  const [page, setPage] = useState(1);
  const [searchText, setSearchText] = useState("");
  const [searchVariant, setSearchVariant] =
    useState<(typeof SEARCH_VARIANTS)[number]>("customer");
  const [year, setYear] = useState<number | undefined>(initialYear);
  const [status, setStatus] = useState<number | undefined>();
  const [sort, setSort] = useState("");
  const [faktTradeMethod, setFaktTradeMethod] = useState<string | undefined>();
  const superMethods = usePublicSuperDumpingFaktTradeMethods();
  const minimalMethods = usePublicMinimalDumpingFaktTradeMethods();
  const methods = type === "super" ? superMethods : minimalMethods;
  const superQuery = usePublicSuperDumpingContracts({
    pagination: { page, limit: PAGE_SIZE },
    searchText: buildSearchOptions(searchText, searchVariant),
    year: year ?? initialYear,
    status,
    sortCriteria: buildSortCriteria(sort, SortIndicator.SUPER_DUMPING),
    faktTradeMethod,
  });
  const minimalQuery = usePublicMinimalDumpingContracts({
    pagination: { page, limit: PAGE_SIZE },
    searchText: buildSearchOptions(searchText, searchVariant),
    year: year ?? initialYear,
    status,
    sortCriteria: buildSortCriteria(sort, SortIndicator.MINIMAL_DUMPING),
    faktTradeMethod,
  });
  const query = type === "super" ? superQuery : minimalQuery;
  const items = query.data?.contracts ?? [];

  return (
    <IndicatorLayout
      label={label}
      totalCount={query.data?.page?.totalCount}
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
      status={status}
      onStatusChange={(v) => {
        setStatus(v);
        setPage(1);
      }}
      page={page}
      totalPages={query.data?.page?.totalPages ?? 1}
      onPageChange={setPage}
      isLoading={query.isLoading}
      allowAllYears={false}
      className="p-5"
      contentClassName="overflow-hidden rounded-lg border border-border/60 bg-background/75"
      extraFilters={
        <MethodPicker
          value={faktTradeMethod}
          onChange={(v) => {
            setFaktTradeMethod(v);
            setPage(1);
          }}
          methods={methods.data?.faktTradeMethods}
          disableInternalFetch
        />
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
              <TableHead>{copy.customer}</TableHead>
              <TableHead>{copy.supplier}</TableHead>
              <TableHead className="text-right whitespace-nowrap">
                <SortableHeader
                  field="TOTAL_PLANNED_SUM"
                  sort={sort}
                  onSort={setSort}
                  className="justify-end"
                >
                  {copy.plannedSum}
                </SortableHeader>
              </TableHead>
              <TableHead className="text-right whitespace-nowrap">
                <SortableHeader
                  field="TOTAL_CONTRACT_SUM"
                  sort={sort}
                  onSort={setSort}
                  className="justify-end"
                >
                  {copy.sum}
                </SortableHeader>
              </TableHead>
              <TableHead className="text-right whitespace-nowrap">
                <SortableHeader
                  field="DUMPING_PERCENTAGE"
                  sort={sort}
                  onSort={setSort}
                  className="justify-end"
                >
                  {copy.dumping}
                </SortableHeader>
              </TableHead>
              <TableHead className={METHOD_COLUMN_CLASS}>
                {copy.procurementMethod}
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
  const { locale } = useLocale();
  const copy = copyByLocale[locale];
  const [page, setPage] = useState(1);
  const [searchText, setSearchText] = useState("");
  const [searchVariant, setSearchVariant] =
    useState<(typeof SEARCH_VARIANTS)[number]>("customer");
  const [year, setYear] = useState<number | undefined>(initialYear);
  const [status, setStatus] = useState<number | undefined>();
  const [sort, setSort] = useState("");
  const { data, isLoading } = usePublicAcceleratedPayments({
    pagination: { page, limit: PAGE_SIZE },
    searchText: buildSearchOptions(searchText, searchVariant),
    year: year ?? initialYear,
    status,
    sortCriteria: buildSortCriteria(sort, SortIndicator.ACCELERATED_PAYMENTS),
  });
  return (
    <IndicatorLayout
      label={copy.acceleratedPayments}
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
      status={status}
      onStatusChange={(v) => {
        setStatus(v);
        setPage(1);
      }}
      page={page}
      totalPages={data?.page?.totalPages ?? 1}
      onPageChange={setPage}
      isLoading={isLoading}
      allowAllYears={false}
      className="p-5"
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
                  {copy.contractNumber}
                </SortableHeader>
              </TableHead>
              <TableHead>{copy.customer}</TableHead>
              <TableHead>{copy.supplier}</TableHead>
              <TableHead className="whitespace-nowrap">
                <SortableHeader field="CRDATE" sort={sort} onSort={setSort}>
                  {copy.createdAt}
                </SortableHeader>
              </TableHead>
              <TableHead className="whitespace-nowrap">
                <SortableHeader field="PAY_DATE" sort={sort} onSort={setSort}>
                  {copy.paymentDate}
                </SortableHeader>
              </TableHead>
              <TableHead className="text-right whitespace-nowrap">
                <SortableHeader
                  field="PAY_SUM"
                  sort={sort}
                  onSort={setSort}
                  className="justify-end"
                >
                  {copy.paymentAmount}
                </SortableHeader>
              </TableHead>
              <TableHead className={METHOD_COLUMN_CLASS}>
                {copy.procurementMethod}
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
  const { locale } = useLocale();
  const copy = copyByLocale[locale];
  const [page, setPage] = useState(1);
  const [searchText, setSearchText] = useState("");
  const [searchVariant, setSearchVariant] =
    useState<(typeof SEARCH_VARIANTS)[number]>("customer");
  const [year, setYear] = useState<number | undefined>(initialYear);
  const [status, setStatus] = useState<number | undefined>();
  const [sort, setSort] = useState("");
  const [truCode, setTruCode] = useState("");
  const [truCodeInput, setTruCodeInput] = useState("");
  const [deviationType, setDeviationType] = useState<number | undefined>();
  const { data, isLoading } = usePublicAnomalousPrices({
    pagination: { page, limit: PAGE_SIZE },
    searchText: buildSearchOptions(searchText, searchVariant),
    year: year ?? initialYear,
    status,
    truCode: truCode || undefined,
    deviationType,
    sortCriteria: buildSortCriteria(sort, SortIndicator.ANOMALOUS_PRICES),
  });
  return (
    <IndicatorLayout
      label={copy.anomalousPrices}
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
      status={status}
      onStatusChange={(v) => {
        setStatus(v);
        setPage(1);
      }}
      page={page}
      totalPages={data?.page?.totalPages ?? 1}
      onPageChange={setPage}
      isLoading={isLoading}
      allowAllYears={false}
      className="p-5"
      contentClassName="overflow-hidden rounded-lg border border-border/60 bg-background/75"
      extraFilters={
        <div className="flex flex-wrap gap-3">
          <Select
            value={(deviationType ?? 0).toString()}
            onValueChange={(v) => {
              setDeviationType(v === "0" ? undefined : Number(v));
              setPage(1);
            }}
          >
            <SelectTrigger className="h-9 w-52 rounded-full text-sm">
              <SelectValue placeholder={copy.deviationType} />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="0">{copy.all}</SelectItem>
              <SelectItem value={DeviationType.OVERPRICED.toString()}>
                {copy.overpriced}
              </SelectItem>
              <SelectItem value={DeviationType.UNDERPRICED.toString()}>
                {copy.underpriced}
              </SelectItem>
            </SelectContent>
          </Select>
          <div className="flex gap-1">
            <Input
              className="h-9 w-52 rounded-full font-mono text-sm"
              placeholder={copy.truCodePlaceholder}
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
              <TableHead>{copy.customer}</TableHead>
              <TableHead>{copy.supplier}</TableHead>
              <TableHead className="w-40 whitespace-nowrap">
                {copy.truCode}
              </TableHead>
              <TableHead className="text-right whitespace-nowrap">
                <SortableHeader
                  field="ACTUAL_PRICE"
                  sort={sort}
                  onSort={setSort}
                  className="justify-end"
                >
                  {copy.sum}
                </SortableHeader>
              </TableHead>
              <TableHead className="text-right whitespace-nowrap">
                <SortableHeader
                  field="GOSZAKUP_DEVIATION_PERCENTAGE"
                  sort={sort}
                  onSort={setSort}
                  className="justify-end"
                >
                  {copy.deviationType}
                </SortableHeader>
              </TableHead>
              <TableHead className="whitespace-nowrap">
                {copy.deviationType}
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
                        ? copy.overpriced
                        : copy.underpriced}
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
  const { locale } = useLocale();
  const copy = copyByLocale[locale];
  const [page, setPage] = useState(1);
  const [searchText, setSearchText] = useState("");
  const [searchVariant, setSearchVariant] =
    useState<(typeof SEARCH_VARIANTS)[number]>("customer");
  const [year, setYear] = useState<number | undefined>(initialYear);
  const [status, setStatus] = useState<number | undefined>();
  const [sort, setSort] = useState("");
  const { data, isLoading } = usePublicPartnershipIntensities({
    pagination: { page, limit: PAGE_SIZE },
    searchText: buildSearchOptions(searchText, searchVariant),
    year: year ?? initialYear,
    status,
    sortCriteria: buildSortCriteria(sort, SortIndicator.PARTNERSHIP_INTENSITY),
  });
  return (
    <IndicatorLayout
      label={copy.partnershipIntensity}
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
      status={status}
      onStatusChange={(v) => {
        setStatus(v);
        setPage(1);
      }}
      page={page}
      totalPages={data?.page?.totalPages ?? 1}
      onPageChange={setPage}
      isLoading={isLoading}
      allowAllYears={false}
      className="p-5"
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
              <TableHead>{copy.customer}</TableHead>
              <TableHead>{copy.supplier}</TableHead>
              <TableHead className="text-right whitespace-nowrap">
                <SortableHeader
                  field="CUSTOMER_PERCENTAGE"
                  sort={sort}
                  onSort={setSort}
                  className="justify-end"
                >
                  {copy.customerPercent}
                </SortableHeader>
              </TableHead>
              <TableHead className="text-right whitespace-nowrap">
                <SortableHeader
                  field="SUPPLIER_PERCENTAGE"
                  sort={sort}
                  onSort={setSort}
                  className="justify-end"
                >
                  {copy.supplierPercent}
                </SortableHeader>
              </TableHead>
              <TableHead className="text-right whitespace-nowrap">
                <SortableHeader
                  field="COUNT"
                  sort={sort}
                  onSort={setSort}
                  className="justify-end"
                >
                  {copy.contracts}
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
  const { locale } = useLocale();
  const copy = copyByLocale[locale];
  const [page, setPage] = useState(1);
  const [searchText, setSearchText] = useState("");
  const [searchVariant, setSearchVariant] =
    useState<(typeof SEARCH_VARIANTS)[number]>("customer");
  const [year, setYear] = useState<number | undefined>(initialYear);
  const [status, setStatus] = useState<number | undefined>();
  const [sort, setSort] = useState("");
  const [participantCount, setParticipantCount] = useState(2);
  const [filterBins, setFilterBins] = useState<string[]>([]);
  const [binInput, setBinInput] = useState("");
  const effectiveCount =
    filterBins.length >= 2 ? filterBins.length : participantCount;
  const { data, isLoading } = usePublicJointBidders({
    pagination: { page, limit: PAGE_SIZE },
    searchText: buildSearchOptions(searchText, searchVariant),
    year: year ?? initialYear,
    status,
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
      label={copy.jointBidders}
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
      status={status}
      onStatusChange={(v) => {
        setStatus(v);
        setPage(1);
      }}
      extraFiltersBelow
      extraFilters={
        <div className="flex flex-wrap gap-4">
          <div className="flex flex-col gap-1">
            <p className="text-xs text-muted-foreground">
              {copy.participantCount}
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
            <p className="text-xs text-muted-foreground">{copy.binFilter}</p>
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
                    placeholder={copy.addBin}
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
      allowAllYears={false}
      className="p-5"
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
              <TableHead>{copy.participant(1)}</TableHead>
              <TableHead>{copy.participant(2)}</TableHead>
              {effectiveCount >= 3 ? (
                <TableHead>{copy.participant(3)}</TableHead>
              ) : null}
              {effectiveCount >= 4 ? (
                <TableHead>{copy.participant(4)}</TableHead>
              ) : null}
              <TableHead className="text-right whitespace-nowrap">
                <SortableHeader
                  field="JOINT_TENDER_COUNT"
                  sort={sort}
                  onSort={setSort}
                  className="justify-end"
                >
                  {copy.jointTenders}
                </SortableHeader>
              </TableHead>
              <TableHead className="text-right whitespace-nowrap">
                <SortableHeader
                  field="PARTICIPANT_1_PERCENTAGE"
                  sort={sort}
                  onSort={setSort}
                  className="justify-end"
                >
                  {copy.participantPercent(1)}
                </SortableHeader>
              </TableHead>
              <TableHead className="text-right whitespace-nowrap">
                <SortableHeader
                  field="PARTICIPANT_2_PERCENTAGE"
                  sort={sort}
                  onSort={setSort}
                  className="justify-end"
                >
                  {copy.participantPercent(2)}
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
      className="flex items-center gap-1 font-mono text-xs text-primary hover:underline"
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
  const { locale } = useLocale();
  const copy = copyByLocale[locale];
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
              {copy.truCodeLabel(code)}
            </p>
          </div>
        </div>
      </PopoverContent>
    </Popover>
  );
}
