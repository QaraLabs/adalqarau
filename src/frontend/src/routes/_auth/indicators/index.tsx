import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { useState } from "react";
import { z } from "zod";
import { RetryableErrorState } from "@/components/data-state";
import { IndicatorSignalList } from "@/components/indicators/indicator-signal-list";
import { YearScrubber } from "@/components/indicators/year-scrubber";
import { Page } from "@/components/page-shell";
import { AggregatesFreshness } from "@/components/visualization/page/indicator-rate-panels";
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
  const indicators = useIndicatorYearCounts(
    Route.useSearch().year,
    defaultSummaryYear(now),
  );
  const { year } = indicators;

  return (
    <Page className="gap-6">
      <Page.Header>
        <div className="min-w-0 space-y-1">
          <Page.Heading>{m.common_risk_indicators()}</Page.Heading>
          <Page.Description>
            {m.indicators_catalog_description()}
          </Page.Description>
          <div className="pt-1">
            <AggregatesFreshness lastUpdated={indicators.lastUpdated} />
            {year >= now.getFullYear() ? (
              <p className="text-xs text-muted-foreground">
                {m.overview_indicators_partial_year({ year })}
              </p>
            ) : null}
          </div>
        </div>
        <Page.Actions>
          <YearScrubber
            id="indicator-catalog-year"
            className="w-full sm:w-80"
            years={indicators.years}
            value={year}
            onChange={(next) =>
              void navigate({
                search: { year: next },
                replace: true,
                resetScroll: false,
              })
            }
          />
        </Page.Actions>
      </Page.Header>
      {indicators.isError ? (
        <RetryableErrorState
          title={m.route_error_description()}
          onRetry={() => void indicators.refetch()}
        />
      ) : (
        <IndicatorSignalList
          groups={indicators.groups}
          year={year}
          loading={indicators.isLoading}
          detailed
        />
      )}
    </Page>
  );
}
