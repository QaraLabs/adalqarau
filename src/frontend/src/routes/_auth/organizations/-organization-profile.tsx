import { Link } from "@tanstack/react-router";
import { ArrowRight } from "lucide-react";
import { useMemo, useState } from "react";
import { LoadingRows } from "@/components/data-state";
import { RiskScore } from "@/components/risk-score";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import {
  useCompanyIndicators,
  useCompanyIndicatorsSummary,
} from "@/lib/api/company-indicators";
import { SortIndicator, SortOrder } from "@/lib/api/proto";
import { useSuspiciousContracts } from "@/lib/api/suspicious-contracts";
import { m } from "@/paraglide/messages.js";
import { getLocale } from "@/paraglide/runtime.js";
import { CompanyIndicatorAppearances } from "./-company-indicator-appearances";
import {
  CompanyRiskTrend,
  CompanySummaryCards,
  OrganizationHeader,
  OrganizationKpis,
  RnuEntries,
  useCompanySummaryCards,
} from "./-company-indicator-summary";
import { CompanyQueryError } from "./-company-query-error";
import {
  CARD_KEY_TO_SORT_INDICATOR,
  COMPANY_SEARCH_COPY,
} from "./-company-search.config";
import { mergeCompanySuspiciousContracts } from "./-company-search.model";
import { CompanySuspiciousContracts } from "./-company-suspicious-contracts";

export const ORGANIZATION_TABS = ["signals", "contracts", "risk"] as const;
export type OrganizationTab = (typeof ORGANIZATION_TABS)[number];

export type OrganizationSearch = {
  tab?: OrganizationTab;
  year?: number;
  indicator?: string;
  page?: number;
};

/** First year of procurement data the product covers. */
const FIRST_DATA_YEAR = 2016;

function queueRequest(
  role: "customerBin" | "supplierBin",
  bin: string,
  year: number,
) {
  return {
    pagination: { page: 1, limit: 20 },
    commonFilters: {
      years: year ? [year] : [],
      search: { [role]: bin },
    },
    sort: {
      sortField: "lastUpdateDate",
      indicator: SortIndicator.ALL,
      sortOrder: SortOrder.DESC,
    },
  };
}

/**
 * One organization's page: identity and headline numbers on top, then tabs
 * for its indicator signals, its contracts in the review queue, and its risk
 * trend. Every selection lives in the URL so the page can be bookmarked.
 */
export function OrganizationProfile({
  bin,
  search,
  onSearchChange,
}: {
  bin: string;
  search: OrganizationSearch;
  onSearchChange: (patch: Partial<OrganizationSearch>) => void;
}) {
  const locale = getLocale();
  const copy = COMPANY_SEARCH_COPY[locale];
  const tab = search.tab ?? "signals";
  const year = search.year ?? 0;
  const page = search.page ?? 1;
  const selectedCardKey = search.indicator ?? null;
  const selectedIndicatorType = selectedCardKey
    ? CARD_KEY_TO_SORT_INDICATOR[selectedCardKey]
    : undefined;

  const summaryQuery = useCompanyIndicatorsSummary({ bin, year });
  const appearancesQuery = useCompanyIndicators({
    bin,
    page,
    year,
    indicatorType: selectedIndicatorType,
  });
  const customerQuery = useSuspiciousContracts(
    queueRequest("customerBin", bin, year),
  );
  const supplierQuery = useSuspiciousContracts(
    queueRequest("supplierBin", bin, year),
  );

  const summaryData = summaryQuery.data;
  const summaryCards = useCompanySummaryCards(summaryData?.summary, year);
  const selectedCardLabel = selectedCardKey
    ? summaryCards.find((card) => card.key === selectedCardKey)?.label
    : null;
  const suspiciousFailed = customerQuery.isError || supplierQuery.isError;
  // Undefined while loading and null when either role failed, so a partial
  // sum is never shown as the organization's total.
  const suspiciousTotal = suspiciousFailed
    ? null
    : customerQuery.data && supplierQuery.data
      ? Number(customerQuery.data.meta?.total ?? 0) +
        Number(supplierQuery.data.meta?.total ?? 0)
      : undefined;
  const suspiciousContracts = useMemo(
    () =>
      mergeCompanySuspiciousContracts(
        customerQuery.data?.items ?? [],
        supplierQuery.data?.items ?? [],
      ),
    [customerQuery.data, supplierQuery.data],
  );
  const risk = summaryData?.risk;
  const summaryLoaded = summaryQuery.isSuccess;

  const [currentYear] = useState(() => new Date().getFullYear());
  const years = Array.from(
    { length: currentYear - FIRST_DATA_YEAR + 1 },
    (_, index) => currentYear - index,
  );

  const yearControl = (
    <Select
      value={String(year)}
      onValueChange={(value) =>
        onSearchChange({
          year: Number(value) || undefined,
          indicator: undefined,
          page: undefined,
        })
      }
    >
      <SelectTrigger className="w-36" aria-label={copy.yearPlaceholder}>
        <SelectValue />
      </SelectTrigger>
      <SelectContent>
        <SelectItem value="0">{m.indicator_layout_all_years()}</SelectItem>
        {years.map((value) => (
          <SelectItem key={value} value={String(value)}>
            {value}
          </SelectItem>
        ))}
      </SelectContent>
    </Select>
  );

  if (summaryQuery.isSuccess && !summaryData?.company) {
    return (
      <p className="text-sm text-muted-foreground">
        {m.organization_not_found()}
      </p>
    );
  }

  return (
    <div className="flex flex-col gap-6">
      <OrganizationHeader
        locale={locale}
        summaryData={summaryData}
        loading={summaryQuery.isPending}
        bin={bin}
        selectedYear={year}
        yearControl={yearControl}
      />
      {summaryQuery.isError ? (
        <CompanyQueryError
          onRetry={() => void summaryQuery.refetch()}
          isFetching={summaryQuery.isFetching}
        />
      ) : null}
      <RnuEntries locale={locale} entries={summaryData?.rnuEntries ?? []} />
      <OrganizationKpis
        items={[
          {
            label: m.organization_kpi_risk(),
            value: summaryLoaded ? (risk?.riskScore ?? null) : undefined,
            detail: risk ? (
              <RiskScore
                score={risk.riskScore}
                level={risk.riskLevel}
                display="label"
              />
            ) : null,
          },
          {
            label: m.organization_kpi_signals(),
            value: summaryLoaded
              ? (summaryData?.summary?.totalCount ?? 0)
              : undefined,
          },
          { label: m.organization_kpi_queue(), value: suspiciousTotal },
          {
            label: m.organization_kpi_high(),
            value: summaryLoaded
              ? (risk?.highRiskContractsCount ?? 0)
              : undefined,
          },
          {
            label: m.organization_kpi_medium(),
            value: summaryLoaded
              ? (risk?.mediumRiskContractsCount ?? 0)
              : undefined,
          },
        ]}
      />

      <Tabs
        value={tab}
        onValueChange={(value) =>
          onSearchChange({
            tab: value === "signals" ? undefined : (value as OrganizationTab),
          })
        }
      >
        <TabsList variant="line">
          <TabsTrigger value="signals">
            {m.organization_tab_signals()}
          </TabsTrigger>
          <TabsTrigger value="contracts">
            {m.organization_tab_contracts()}
          </TabsTrigger>
          <TabsTrigger value="risk">{m.organization_tab_risk()}</TabsTrigger>
        </TabsList>

        <TabsContent value="signals" className="mt-4 space-y-4">
          <p className="text-xs text-muted-foreground">
            {m.organization_signals_hint()}
          </p>
          <CompanySummaryCards
            cards={summaryCards}
            loading={summaryQuery.isPending}
            selectedYear={year}
            selectedCardKey={selectedCardKey}
            onSelect={(key) =>
              onSearchChange({
                indicator: key ?? undefined,
                page: undefined,
              })
            }
          />
          <CompanyIndicatorAppearances
            locale={locale}
            selectedCardLabel={selectedCardLabel ?? null}
            clearSelectedCard={() =>
              onSearchChange({ indicator: undefined, page: undefined })
            }
            appearances={appearancesQuery.data?.appearances ?? []}
            isFetching={appearancesQuery.isFetching}
            isLoading={appearancesQuery.isPending}
            isError={appearancesQuery.isError}
            onRetry={() => void appearancesQuery.refetch()}
            page={page}
            totalPages={appearancesQuery.data?.page?.totalPages ?? 0}
            setPage={(next) =>
              onSearchChange({ page: next > 1 ? next : undefined })
            }
          />
        </TabsContent>

        <TabsContent value="contracts" className="mt-4 space-y-4">
          <div className="flex flex-wrap gap-2">
            <Button asChild variant="outline" size="sm">
              <Link to="/suspicious-contracts" search={{ customerBin: bin }}>
                {m.organization_queue_as_customer()}
                <ArrowRight data-icon="inline-end" />
              </Link>
            </Button>
            <Button asChild variant="outline" size="sm">
              <Link to="/suspicious-contracts" search={{ supplierBin: bin }}>
                {m.organization_queue_as_supplier()}
                <ArrowRight data-icon="inline-end" />
              </Link>
            </Button>
          </div>
          {suspiciousFailed ? (
            <CompanyQueryError
              onRetry={() => {
                if (customerQuery.isError) void customerQuery.refetch();
                if (supplierQuery.isError) void supplierQuery.refetch();
              }}
              isFetching={customerQuery.isFetching || supplierQuery.isFetching}
            />
          ) : suspiciousTotal == null ? (
            <LoadingRows />
          ) : suspiciousTotal === 0 ? (
            <p className="text-sm text-muted-foreground">{copy.noData}</p>
          ) : (
            <CompanySuspiciousContracts
              locale={locale}
              total={suspiciousTotal}
              contracts={suspiciousContracts}
            />
          )}
        </TabsContent>

        <TabsContent value="risk" className="mt-4">
          {risk && risk.trend.length > 0 ? (
            <Card>
              <CardContent className="space-y-4 pt-6">
                <div>
                  <h3 className="text-sm font-semibold">
                    {copy.riskTrendTitle}
                  </h3>
                  <p className="text-xs text-muted-foreground">
                    {copy.riskTrendDescription}
                  </p>
                </div>
                <CompanyRiskTrend trend={risk} locale={locale} />
              </CardContent>
            </Card>
          ) : summaryQuery.isPending ? (
            <LoadingRows />
          ) : (
            <p className="text-sm text-muted-foreground">{copy.noData}</p>
          )}
        </TabsContent>
      </Tabs>
    </div>
  );
}
