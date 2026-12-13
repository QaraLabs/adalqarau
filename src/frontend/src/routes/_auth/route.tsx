import {
  createFileRoute,
  Outlet,
  redirect,
  useMatches,
  useNavigate,
} from "@tanstack/react-router";
import { lazy, Suspense } from "react";
import { z } from "zod";
import { AppNav } from "@/components/layout/app-nav";
import { RouteError } from "@/components/route-error";
import {
  currentSessionQueryOptions,
  isParticipantOnlyUser,
} from "@/lib/api/auth";
import { indicatorSlugs } from "@/lib/indicator-evidence";
import { cn } from "@/lib/utils";

const IndicatorMethodDialog = lazy(() =>
  import("@/components/indicators/indicator-method").then((mod) => ({
    default: mod.IndicatorMethodDialog,
  })),
);

const OrganizationDialog = lazy(() =>
  import("./organizations/-organization-dialog").then((mod) => ({
    default: mod.OrganizationDialog,
  })),
);

declare module "@tanstack/react-router" {
  interface StaticDataRouteOption {
    /**
     * Table-first pages keep the full work width. Every other page uses the
     * narrower reading column.
     */
    wide?: boolean;
  }
}

export const Route = createFileRoute("/_auth")({
  validateSearch: z.object({
    /**
     * BIN of the organization shown in a dialog over the current page. Links
     * mask this location as the organization page, so the address bar shows
     * that page and a reload opens it in full.
     */
    org: z.coerce
      .string()
      .regex(/^\d{12}$/)
      .optional()
      .catch(undefined),
    /**
     * Indicator whose methodology is shown in a dialog over the current page.
     * Links mask this location as the indicator's FAQ entry.
     */
    method: z.enum(indicatorSlugs).optional().catch(undefined),
  }),
  beforeLoad: async ({ context, location }) => {
    const session = await context.queryClient.ensureQueryData({
      ...currentSessionQueryOptions(),
      revalidateIfStale: true,
    });

    if (!session.user) {
      throw redirect({ to: "/login", search: { redirect: location.href } });
    }
    const participantOnly = isParticipantOnlyUser(session.user);
    if (
      participantOnly &&
      !["/account", "/faq"].some((path) => location.pathname.startsWith(path))
    ) {
      throw redirect({ to: "/account" });
    }
  },
  component: AuthLayout,
  errorComponent: (props) => <RouteError {...props} authenticated />,
});

function AuthLayout() {
  const { org, method } = Route.useSearch();
  const navigate = useNavigate();
  const wide = useMatches({
    select: (matches) => matches.some((match) => match.staticData.wide),
  });

  return (
    <div className="flex min-h-dvh flex-col bg-background">
      <AppNav />
      <main
        className={cn(
          "mx-auto flex w-full min-w-0 flex-1 flex-col px-4 py-6 lg:px-8",
          wide ? "max-w-[1600px]" : "max-w-6xl",
        )}
      >
        <Outlet />
      </main>
      {org ? (
        <Suspense fallback={null}>
          <OrganizationDialog
            key={org}
            bin={org}
            onClose={() =>
              void navigate({
                to: ".",
                search: (previous: Record<string, unknown>) => ({
                  ...previous,
                  org: undefined,
                }),
                resetScroll: false,
              })
            }
          />
        </Suspense>
      ) : null}
      {method ? (
        <Suspense fallback={null}>
          <IndicatorMethodDialog
            key={method}
            indicator={method}
            onClose={() =>
              void navigate({
                to: ".",
                search: (previous: Record<string, unknown>) => ({
                  ...previous,
                  method: undefined,
                }),
                resetScroll: false,
              })
            }
          />
        </Suspense>
      ) : null}
    </div>
  );
}
