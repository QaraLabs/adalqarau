import type { CSSProperties } from "react";
import {
  createFileRoute,
  Outlet,
  redirect,
  useRouterState,
} from "@tanstack/react-router";
import { createServerFn } from "@tanstack/react-start";
import { getCookie } from "@tanstack/react-start/server";
import { Newspaper, Send } from "lucide-react";
import { AppHeader } from "@/components/layout/header";
import { AppSidebar } from "@/components/layout/sidebar";
import { Page } from "@/components/page-shell";
import { SidebarInset, SidebarProvider } from "@/components/ui/sidebar";
import { currentSessionQueryOptions } from "@/lib/api/auth";
import { useIndicatorAccessFlags } from "@/lib/api/indicators/risk-indicators";
import { isIndicatorAccessVerified } from "@/lib/api/query-keys";
import { useAuth } from "@/lib/auth-context";
import { getIndicatorRouteAccess } from "@/lib/bindings";
import { m } from "@/paraglide/messages.js";

const getSidebarStateFn = createServerFn({ method: "GET" }).handler(() => {
  const sidebarState = getCookie("sidebar_state");

  return { defaultOpen: sidebarState ? sidebarState === "true" : true };
});

export const Route = createFileRoute("/_auth")({
  beforeLoad: async ({ context, location }) => {
    const session = await context.queryClient.ensureQueryData({
      ...currentSessionQueryOptions(),
      revalidateIfStale: true,
    });

    if (!session.user) {
      throw redirect({ to: "/login", search: { redirect: location.href } });
    }
  },
  loader: async () => {
    return await getSidebarStateFn();
  },
  component: AuthLayout,
});

function AuthLayout() {
  const { defaultOpen } = Route.useLoaderData();

  return (
    <SidebarProvider
      defaultOpen={defaultOpen}
      className="min-h-dvh bg-background"
      style={
        {
          "--sidebar-width": "calc(var(--spacing) * 72)",
          "--sidebar-width-icon": "calc(var(--spacing) * 12)",
          "--header-height": "calc(var(--spacing) * 14)",
        } as CSSProperties
      }
    >
      <AppSidebar />
      <SidebarInset className="min-w-0 overflow-x-hidden pb-4">
        <AppHeader />
        <div className="flex max-w-full min-w-0 flex-1 flex-col overflow-x-hidden px-4 py-4 lg:px-6 lg:py-6">
          <IndicatorAccessBoundary>
            <Outlet />
          </IndicatorAccessBoundary>
        </div>
        <AppFooter />
      </SidebarInset>
    </SidebarProvider>
  );
}

function IndicatorAccessBoundary({ children }: { children: React.ReactNode }) {
  const pathname = useRouterState({
    select: (state): string => state.location.pathname,
  });
  const { isAdmin } = useAuth();
  const flagsQuery = useIndicatorAccessFlags();
  const searchIndicator = useRouterState({
    select: (state): string | undefined =>
      (state.location.search as { indicator?: string }).indicator,
  });
  const verified = isIndicatorAccessVerified(flagsQuery);
  const access = getIndicatorRouteAccess(
    pathname,
    verified ? flagsQuery.data?.flags : undefined,
    searchIndicator,
  );
  const accessible = access.accessible && (!access.adminOnly || isAdmin);

  if (accessible) {
    return children;
  }

  return (
    <Page>
      <Page.Header>
        <Page.Heading>{access.label}</Page.Heading>
        <Page.Description>
          {isAdmin && !flagsQuery.isError && !verified
            ? m.common_loading()
            : m.risk_indicators_access_required()}
        </Page.Description>
      </Page.Header>
    </Page>
  );
}

function AppFooter() {
  const linkClassName =
    "flex items-center gap-2 rounded-lg px-3 py-2 text-sm text-muted-foreground transition-colors hover:bg-accent hover:text-foreground";

  return (
    <footer className="mt-auto px-4 py-3 lg:px-6">
      <div className="flex min-h-[52px] flex-wrap items-center justify-between gap-4">
        <nav className="flex flex-wrap items-center gap-2">
          <FooterLinkButton
            href="https://t.me/daca_news"
            className={linkClassName}
          >
            <Newspaper className="h-4 w-4" />
            <span>{m.common_news()}</span>
          </FooterLinkButton>
          <FooterLinkButton
            href="https://t.me/daca_news_chat"
            className={linkClassName}
          >
            <span>{m.common_support()}</span>
          </FooterLinkButton>
          <FooterLinkButton
            href="https://t.me/daca_info_bot"
            className={linkClassName}
          >
            <Send className="h-4 w-4" />
            <span>Telegram</span>
          </FooterLinkButton>
        </nav>
        <p className="text-xs text-muted-foreground">{m.footer_tagline()}</p>
      </div>
    </footer>
  );
}

function FooterLinkButton({
  children,
  className,
  href,
}: {
  children: React.ReactNode;
  className?: string;
  href: string;
}) {
  return (
    <button
      type="button"
      className={className}
      onClick={() => window.open(href, "_blank", "noopener,noreferrer")}
    >
      {children}
    </button>
  );
}
