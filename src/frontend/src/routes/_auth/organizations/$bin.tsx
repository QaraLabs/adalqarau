import { createFileRoute, Link, useNavigate } from "@tanstack/react-router";
import { ArrowLeft } from "lucide-react";
import { z } from "zod";
import { Page } from "@/components/page-shell";
import { Button } from "@/components/ui/button";
import { pageHead } from "@/lib/page-title";
import { m } from "@/paraglide/messages.js";
import type { OrganizationSearch } from "./-organization-profile";
import {
  ORGANIZATION_TABS,
  OrganizationProfile,
} from "./-organization-profile";

export const Route = createFileRoute("/_auth/organizations/$bin")({
  validateSearch: z.object({
    tab: z.enum(ORGANIZATION_TABS).optional().catch(undefined),
    /** Financial year; absent means all years. */
    year: z.number().int().optional().catch(undefined),
    /** Company summary card key that filters the signal records. */
    indicator: z.coerce.string().optional().catch(undefined),
    page: z.number().int().positive().optional().catch(undefined),
  }),
  head: ({ params }) => pageHead(params.bin),
  component: OrganizationPage,
});

function OrganizationPage() {
  const { bin } = Route.useParams();
  const search = Route.useSearch();
  const navigate = useNavigate({ from: Route.fullPath });

  return (
    <Page>
      <Button asChild variant="ghost" size="sm" className="-ml-2 w-fit">
        <Link to="/organizations">
          <ArrowLeft data-icon="inline-start" />
          {m.organization_back()}
        </Link>
      </Button>
      {/^\d{12}$/.test(bin) ? (
        <OrganizationProfile
          bin={bin}
          search={search}
          onSearchChange={(patch: Partial<OrganizationSearch>) =>
            void navigate({
              search: (previous: OrganizationSearch) => ({
                ...previous,
                ...patch,
              }),
              replace: true,
            })
          }
        />
      ) : (
        <p className="text-sm text-muted-foreground">
          {m.organization_invalid_bin()}
        </p>
      )}
    </Page>
  );
}
