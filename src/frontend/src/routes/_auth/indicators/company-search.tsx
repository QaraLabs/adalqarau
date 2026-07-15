import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { z } from "zod";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { getLocale } from "@/paraglide/runtime.js";
import { CompanyIndicatorsTab } from "./-company-indicators";
import { CompanySearchTab } from "./-company-search-list";
import { COMPANY_SEARCH_COPY } from "./-company-search.config";

export const Route = createFileRoute("/_auth/indicators/company-search")({
  validateSearch: z.object({
    bin: z.coerce.string().optional(),
    tab: z.coerce.string().optional(),
    query: z.coerce.string().optional(),
  }),
  component: CompanySearchPage,
});

type CompanySearchTabValue = "search" | "indicators";

function CompanySearchPage() {
  const locale = getLocale();
  const copy = COMPANY_SEARCH_COPY[locale];
  const {
    bin: initialBin,
    tab: initialTab,
    query: initialQuery,
  } = Route.useSearch();
  const navigate = useNavigate();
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
      },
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
            onOpenIndicators={openCompanyIndicators}
            initialQuery={initialQuery}
          />
        </TabsContent>
        <TabsContent value="indicators" className="mt-4">
          <CompanyIndicatorsTab initialBin={initialBin ?? ""} />
        </TabsContent>
      </Tabs>
    </div>
  );
}
