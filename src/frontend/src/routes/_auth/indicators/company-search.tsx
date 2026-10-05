import { createFileRoute, redirect } from "@tanstack/react-router";
import { z } from "zod";

/**
 * Former home of the organization list and profile. Kept so bookmarks and
 * shared links keep working: a BIN opens the organization page, anything else
 * opens the list with the same filters.
 */
export const Route = createFileRoute("/_auth/indicators/company-search")({
  validateSearch: z.object({
    bin: z.coerce.string().optional(),
    query: z.coerce.string().optional(),
    page: z.coerce.number().int().positive().optional().catch(undefined),
    sort: z.coerce.number().int().optional().catch(undefined),
    indicators: z.coerce.string().optional(),
    minimumSignals: z.coerce.number().int().min(0).optional().catch(undefined),
  }),
  beforeLoad: ({ search }) => {
    const { bin, ...listSearch } = search;
    if (bin && /^\d{12}$/.test(bin)) {
      throw redirect({ to: "/organizations/$bin", params: { bin } });
    }
    throw redirect({ to: "/organizations", search: listSearch });
  },
});
