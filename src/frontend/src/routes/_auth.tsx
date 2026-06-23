import type { CSSProperties } from "react";
import {
  createFileRoute,
  Link,
  Outlet,
  redirect,
} from "@tanstack/react-router";
import { createServerFn } from "@tanstack/react-start";
import { getCookie } from "@tanstack/react-start/server";
import { BookOpen, Newspaper, Send } from "lucide-react";
import { AppHeader } from "@/components/layout/header";
import { AppSidebar } from "@/components/layout/sidebar";
import { SidebarInset, SidebarProvider } from "@/components/ui/sidebar";
import { getCurrentSessionFn } from "@/lib/api/auth";
import { m } from "@/paraglide/messages.js";

const getSidebarStateFn = createServerFn({ method: "GET" }).handler(() => {
  const sidebarState = getCookie("sidebar_state");

  return { defaultOpen: sidebarState ? sidebarState === "true" : true };
});

export const Route = createFileRoute("/_auth")({
  ssr: false,
  pendingMs: 0,
  beforeLoad: async ({ location }) => {
    const session = await getCurrentSessionFn();
    if (!session.accessToken || !session.user) {
      throw redirect({ to: "/login", search: { redirect: location.href } });
    }
  },
  loader: async () => {
    return await getSidebarStateFn();
  },
  pendingComponent: AuthPending,
  component: AuthLayout,
});

function AuthPending() {
  return (
    <div className="flex min-h-dvh items-center justify-center bg-background">
      <div className="size-6 animate-spin rounded-full border-2 border-primary border-t-transparent" />
    </div>
  );
}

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
  return (
    <footer className="mt-auto border-t border-border px-4 py-3 lg:px-6">
      <div className="flex min-h-[52px] flex-wrap items-center justify-between gap-4">
        <nav className="flex flex-wrap items-center gap-2">
          <Link
            to="/faq"
            className="flex items-center gap-2 rounded-lg px-3 py-2 text-sm text-muted-foreground transition-colors hover:bg-accent hover:text-foreground"
          >
            <BookOpen className="h-4 w-4" />
            <span>{m.common_help()}</span>
          </Link>
          <a
            href="https://t.me/daca_news"
            target="_blank"
            rel="noopener noreferrer"
            className="flex items-center gap-2 rounded-lg px-3 py-2 text-sm text-muted-foreground transition-colors hover:bg-accent hover:text-foreground"
          >
            <Newspaper className="h-4 w-4" />
            <span>{m.common_news()}</span>
          </a>
          <a
            href="https://t.me/daca_news_chat"
            target="_blank"
            rel="noopener noreferrer"
            className="flex items-center gap-2 rounded-lg px-3 py-2 text-sm text-muted-foreground transition-colors hover:bg-accent hover:text-foreground"
          >
            <span>{m.common_support()}</span>
          </a>
          <a
            href="https://t.me/daca_info_bot"
            target="_blank"
            rel="noopener noreferrer"
            className="flex items-center gap-2 rounded-lg px-3 py-2 text-sm text-muted-foreground transition-colors hover:bg-accent hover:text-foreground"
          >
            <Send className="h-4 w-4" />
            <span>Telegram</span>
          </a>
        </nav>
        <p className="text-xs text-muted-foreground">{m.footer_tagline()}</p>
      </div>
    </footer>
  );
}
