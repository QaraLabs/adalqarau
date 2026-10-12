import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { useState } from "react";
import { z } from "zod";
import { RetryableErrorState } from "@/components/data-state";
import { IndicatorSignalList } from "@/components/indicators/indicator-signal-list";
import { Page } from "@/components/page-shell";
import {
  AggregatesFreshness,
  YearSelect,
} from "@/components/visualization/page/indicator-rate-panels";
import { useIndicatorYearCounts } from "@/lib/api/home";
import { defaultSummaryYear } from "@/lib/overview";
import { m } from "@/paraglide/messages.js";

export const Route = createFileRoute("/_auth/indicators/")({
  validateSearch: z.object({
    year: z.number().int().optional().catch(undefined),
  }),
  component: IndicatorCatalogPage,
});

/** Catalog of all indicators: what each rule flags and how many findings. */
function IndicatorCatalogPage() {
  const navigate = useNavigate({ from: Route.fullPath });
  const [now] = useState(() => new Date());
  const year = Route.useSearch().year ?? defaultSummaryYear(now);
  const { summary, groups, years, lastUpdated } = useIndicatorYearCounts(year);

  return (
    <Page className="gap-6">
      <Page.Header>
        <div className="min-w-0 space-y-1">
          <Page.Heading>{m.common_risk_indicators()}</Page.Heading>
          <Page.Description>
            {m.indicators_catalog_description()}
          </Page.Description>
          <div className="pt-1">
            <AggregatesFreshness lastUpdated={lastUpdated} />
            {year >= now.getFullYear() ? (
              <p className="text-xs text-muted-foreground">
                {m.overview_indicators_partial_year({ year })}
              </p>
            ) : null}
          </div>
        </div>
        <Page.Actions>
          <YearSelect
            id="indicator-catalog-year"
            years={years}
            value={year}
            onChange={(next) =>
              void navigate({ search: { year: next }, replace: true })
            }
          />
        </Page.Actions>
      </Page.Header>
      {summary.isError ? (
        <RetryableErrorState
          title={m.route_error_description()}
          onRetry={() => void summary.refetch()}
        />
      ) : (
        <IndicatorSignalList
          groups={groups}
          year={year}
          loading={summary.isLoading}
          detailed
        />
      )}
    </Page>
  );
}
