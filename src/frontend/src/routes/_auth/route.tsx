import {
  createFileRoute,
  Outlet,
  redirect,
  useMatches,
  useNavigate,
} from "@tanstack/react-router";
import { z } from "zod";
import { AppNav } from "@/components/layout/app-nav";
import { RouteError } from "@/components/route-error";
import { Button } from "@/components/ui/button";
import {
  currentSessionQueryOptions,
  isParticipantOnlyUser,
} from "@/lib/api/auth";
import { cn } from "@/lib/utils";
import { m } from "@/paraglide/messages.js";
import { OrganizationDialog } from "./organizations/-organization-dialog";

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
    org: z
      .string()
      .regex(/^\d{12}$/)
      .optional()
      .catch(undefined),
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
  const { org } = Route.useSearch();
  const navigate = useNavigate();
  const wide = useMatches({
    select: (matches) => matches.some((match) => match.staticData.wide),
  });
  const container = cn(
    "mx-auto w-full px-4 lg:px-8",
    wide ? "max-w-[1600px]" : "max-w-6xl",
  );

  return (
    <div className="flex min-h-dvh flex-col bg-background">
      <AppNav />
      <main className={cn(container, "flex min-w-0 flex-1 flex-col py-6")}>
        <Outlet />
      </main>
      <AppFooter className={container} />
      {org ? (
        <OrganizationDialog
          key={org}
          bin={org}
          onClose={() =>
            void navigate({
              to: ".",
              search: (previous) => ({ ...previous, org: undefined }),
              resetScroll: false,
            })
          }
        />
      ) : null}
    </div>
  );
}

function AppFooter({ className }: { className: string }) {
  return (
    <footer className={cn(className, "py-3")}>
      <div className="flex flex-wrap items-center justify-between gap-4 border-t pt-3">
        <nav className="-ml-3 flex flex-wrap items-center gap-1">
          <FooterExternalLink href="https://t.me/daca_news">
            {m.common_news()}
          </FooterExternalLink>
          <FooterExternalLink href="https://t.me/daca_news_chat">
            {m.common_support()}
          </FooterExternalLink>
          <FooterExternalLink href="https://t.me/daca_info_bot">
            Telegram
          </FooterExternalLink>
        </nav>
        <p className="text-xs text-muted-foreground">{m.footer_tagline()}</p>
      </div>
    </footer>
  );
}

function FooterExternalLink({
  children,
  href,
}: {
  children: React.ReactNode;
  href: string;
}) {
  return (
    <Button asChild variant="ghost" size="sm">
      <a href={href} target="_blank" rel="noopener noreferrer">
        {children}
      </a>
    </Button>
  );
}
