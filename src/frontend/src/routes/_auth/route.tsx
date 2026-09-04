import type { CSSProperties } from "react";
import { createFileRoute, Outlet, redirect } from "@tanstack/react-router";
import { createServerFn } from "@tanstack/react-start";
import { getCookie } from "@tanstack/react-start/server";
import { Newspaper, Send } from "lucide-react";
import { AppHeader } from "@/components/layout/header";
import { AppSidebar } from "@/components/layout/sidebar";
import { RouteError } from "@/components/route-error";
import { SidebarInset, SidebarProvider } from "@/components/ui/sidebar";
import {
  currentSessionQueryOptions,
  isParticipantOnlyUser,
} from "@/lib/api/auth";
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
    const participantOnly = isParticipantOnlyUser(session.user);
    if (
      participantOnly &&
      !["/active-tenders", "/account", "/faq"].some((path) =>
        location.pathname.startsWith(path),
      )
    ) {
      throw redirect({ to: "/active-tenders" });
    }
  },
  loader: async () => {
    return await getSidebarStateFn();
  },
  component: AuthLayout,
  errorComponent: (props) => <RouteError {...props} authenticated />,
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
          <Outlet />
        </div>
        <AppFooter />
      </SidebarInset>
    </SidebarProvider>
  );
}

function AppFooter() {
  const linkClassName =
    "flex items-center gap-2 rounded-lg px-3 py-2 text-sm text-muted-foreground transition-colors hover:bg-accent hover:text-foreground";

  return (
    <footer className="mt-auto px-4 py-3 lg:px-6">
      <div className="flex min-h-[52px] flex-wrap items-center justify-between gap-4">
        <nav className="flex flex-wrap items-center gap-2">
          <FooterExternalLink
            href="https://t.me/daca_news"
            className={linkClassName}
          >
            <Newspaper className="h-4 w-4" />
            <span>{m.common_news()}</span>
          </FooterExternalLink>
          <FooterExternalLink
            href="https://t.me/daca_news_chat"
            className={linkClassName}
          >
            <span>{m.common_support()}</span>
          </FooterExternalLink>
          <FooterExternalLink
            href="https://t.me/daca_info_bot"
            className={linkClassName}
          >
            <Send className="h-4 w-4" />
            <span>Telegram</span>
          </FooterExternalLink>
        </nav>
        <p className="text-xs text-muted-foreground">{m.footer_tagline()}</p>
      </div>
    </footer>
  );
}

function FooterExternalLink({
  children,
  className,
  href,
}: {
  children: React.ReactNode;
  className?: string;
  href: string;
}) {
  return (
    <a
      href={href}
      target="_blank"
      rel="noopener noreferrer"
      className={className}
    >
      {children}
    </a>
  );
}
