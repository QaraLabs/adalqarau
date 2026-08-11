import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { z } from "zod";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { useAuth } from "@/lib/auth-context";
import { getLocale } from "@/paraglide/runtime.js";
import type { IndicatorKey } from "./-company-search.config";
import { CompanyIndicatorsTab } from "./-company-indicators";
import { CompanySearchTab } from "./-company-search-list";
import {
  COMPANY_SEARCH_COPY,
  getCompanySearchIndicatorConfig,
} from "./-company-search.config";

export const Route = createFileRoute("/_auth/indicators/company-search")({
  validateSearch: z.object({
    bin: z.coerce.string().optional(),
    tab: z.coerce.string().optional(),
    query: z.coerce.string().optional(),
    page: z.coerce.number().int().positive().optional().catch(undefined),
    sort: z.coerce.number().int().optional().catch(undefined),
    indicators: z.coerce.string().optional(),
    minimumSignals: z.coerce.number().int().min(0).optional().catch(undefined),
  }),
  component: CompanySearchPage,
});

type CompanySearchTabValue = "search" | "indicators";
type CompanySearchRouteSearch = ReturnType<typeof Route.useSearch>;

function CompanySearchPage() {
  const { isAdmin } = useAuth();
  const locale = getLocale();
  const copy = COMPANY_SEARCH_COPY[locale];
  const {
    bin: initialBin,
    tab: initialTab,
    query: initialQuery,
    page = 1,
    sort,
    indicators,
    minimumSignals,
  } = Route.useSearch();
  const navigate = useNavigate({ from: Route.fullPath });
  const activeTab: CompanySearchTabValue =
    initialTab === "search"
      ? "search"
      : initialTab === "indicators" || !!initialBin
        ? "indicators"
        : "search";

  function handleTabChange(nextTab: string) {
    if (nextTab !== "search" && nextTab !== "indicators") return;
    void navigate({
      to: "/indicators/company-search",
      search: {
        bin: initialBin,
        tab: nextTab,
        query: initialQuery,
        page,
        sort,
        indicators,
      },
    });
  }

  function openCompanyIndicators(bin: string) {
    void navigate({
      to: "/indicators/company-search",
      search: {
        bin,
        tab: "indicators",
        query: initialQuery,
        page,
        sort,
        indicators,
      },
    });
  }

  const indicatorConfig = getCompanySearchIndicatorConfig(isAdmin);
  const allIndicatorKeys = indicatorConfig.map((config) => config.key);
  const selectedIndicators = new Set<IndicatorKey>(
    indicators === undefined
      ? allIndicatorKeys
      : indicators
          .split(",")
          .filter((key: string): key is IndicatorKey =>
            allIndicatorKeys.includes(key as IndicatorKey),
          ),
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
    <div className="flex flex-col gap-6 pb-6">
      <div className="flex flex-col gap-2">
        <h2 className="text-2xl font-semibold tracking-tight">{copy.title}</h2>
        <p className="max-w-2xl text-sm leading-6 text-muted-foreground">
          {copy.description}
        </p>
      </div>

      <Tabs value={activeTab} onValueChange={handleTabChange}>
        <TabsList>
          <TabsTrigger value="search">{copy.topCompaniesTab}</TabsTrigger>
          <TabsTrigger value="indicators">{copy.byCompanyTab}</TabsTrigger>
        </TabsList>
        <TabsContent value="search" className="mt-4">
          <CompanySearchTab
            indicatorConfig={indicatorConfig}
            key={initialQuery ?? ""}
            onOpenIndicators={openCompanyIndicators}
            initialQuery={initialQuery}
            page={page}
            sort={sort}
            enabled={selectedIndicators}
            minimumSignals={minimumSignals}
            onQueryChange={(query) =>
              updateSearch({ query: query || undefined })
            }
            onPageChange={(nextPage) =>
              updateSearch({ page: nextPage > 1 ? nextPage : undefined }, false)
            }
            onSortChange={(nextSort) => updateSearch({ sort: nextSort })}
            onMinimumSignalsChange={(value) =>
              updateSearch({ minimumSignals: value })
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
        </TabsContent>
        <TabsContent value="indicators" className="mt-4">
          <CompanyIndicatorsTab initialBin={initialBin ?? ""} />
        </TabsContent>
      </Tabs>
    </div>
  );
}
