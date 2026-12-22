import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { useMemo } from "react";
import { z } from "zod";
import { Page } from "@/components/page-shell";
import { useAuth } from "@/lib/auth-context";
import { pageHead } from "@/lib/page-title";
import { m } from "@/paraglide/messages.js";
import { getLocale } from "@/paraglide/runtime.js";
import type { IndicatorKey } from "./-company-search.config";
import { CompanySearchTab } from "./-company-search-list";
import {
  COMPANY_SEARCH_COPY,
  getCompanySearchIndicatorConfig,
} from "./-company-search.config";

export const Route = createFileRoute("/_auth/organizations/")({
  head: () => pageHead(m.common_company_search()),
  validateSearch: z.object({
    query: z.coerce.string().optional(),
    page: z.coerce.number().int().positive().optional().catch(undefined),
    sort: z.coerce.number().int().optional().catch(undefined),
    indicators: z.coerce.string().optional(),
    minimumSignals: z.coerce.number().int().min(0).optional().catch(undefined),
  }),
  component: CompanySearchPage,
});

type CompanySearchRouteSearch = ReturnType<typeof Route.useSearch>;

function CompanySearchPage() {
  const { isAdmin } = useAuth();
  const locale = getLocale();
  const copy = COMPANY_SEARCH_COPY[locale];
  const {
    query: initialQuery,
    page = 1,
    sort,
    indicators,
    minimumSignals,
  } = Route.useSearch();
  const navigate = useNavigate({ from: Route.fullPath });

  function openCompany(bin: string) {
    void navigate({ to: "/organizations/$bin", params: { bin } });
  }

  const indicatorConfig = useMemo(
    () => getCompanySearchIndicatorConfig(isAdmin),
    [isAdmin],
  );
  const allIndicatorKeys = useMemo(
    () => indicatorConfig.map((config) => config.key),
    [indicatorConfig],
  );
  const selectedIndicators = useMemo(
    () =>
      new Set<IndicatorKey>(
        indicators === undefined
          ? allIndicatorKeys
          : indicators
              .split(",")
              .filter((key: string): key is IndicatorKey =>
                allIndicatorKeys.includes(key as IndicatorKey),
              ),
      ),
    [allIndicatorKeys, indicators],
  );

  function updateSearch(
    patch: {
      query?: string;
      page?: number;
      sort?: number;
      indicators?: string;
      minimumSignals?: number;
    },
    resetPage = true,
  ) {
    void navigate({
      search: (previous: CompanySearchRouteSearch) => ({
        ...previous,
        ...patch,
        ...(resetPage ? { page: undefined } : {}),
      }),
    });
  }

  return (
    <Page>
      <Page.Header>
        <Page.Intro>
          <Page.Heading>{copy.title}</Page.Heading>
        </Page.Intro>
      </Page.Header>

      <CompanySearchTab
        indicatorConfig={indicatorConfig}
        onOpenIndicators={openCompany}
        initialQuery={initialQuery}
        page={page}
        sort={sort}
        enabled={selectedIndicators}
        minimumSignals={minimumSignals}
        onQueryChange={(query) => updateSearch({ query: query || undefined })}
        onPageChange={(nextPage) =>
          updateSearch({ page: nextPage > 1 ? nextPage : undefined }, false)
        }
        onSortChange={(nextSort) => updateSearch({ sort: nextSort })}
        onMinimumSignalsChange={(value) =>
          updateSearch({ minimumSignals: value })
        }
        onClearFilters={() =>
          updateSearch({
            query: undefined,
            minimumSignals: undefined,
            indicators: undefined,
          })
        }
        onEnabledChange={(nextEnabled) =>
          updateSearch({
            indicators:
              nextEnabled.size === allIndicatorKeys.length
                ? undefined
                : nextEnabled.size === 0
                  ? "none"
                  : allIndicatorKeys
                      .filter((key) => nextEnabled.has(key))
                      .join(","),
          })
        }
      />
    </Page>
  );
}
