import type { CSSProperties } from "react";
import {
  createFileRoute,
  Link,
  Outlet,
  redirect,
} from "@tanstack/react-router";
import { BookOpen, Newspaper, Send } from "lucide-react";
import { useEffect, useState } from "react";
import { AppHeader } from "@/components/layout/header";
import { AppSidebar } from "@/components/layout/sidebar";
import { SidebarInset, SidebarProvider } from "@/components/ui/sidebar";
import { authSession } from "@/lib/auth-context";
import { useT } from "@/lib/i18n";

export const Route = createFileRoute("/_auth")({
  beforeLoad: ({ location }) => {
    if (typeof window === "undefined") return;
    if (!authSession.accessToken || !authSession.user) {
      throw redirect({ to: "/login", search: { redirect: location.href } });
    }
  },
  component: AuthLayout,
});

function AuthLayout() {
  const [mounted, setMounted] = useState(false);
  const [defaultSidebarOpen, setDefaultSidebarOpen] = useState(true);

  useEffect(() => {
    setMounted(true);
    setDefaultSidebarOpen(!document.cookie.includes("sidebar_state=false"));
  }, []);

  if (!mounted) {
    return <div className="min-h-dvh bg-background" />;
  }

  return (
    <SidebarProvider
      defaultOpen={defaultSidebarOpen}
      className="min-h-dvh bg-sidebar"
      style={
        {
          "--sidebar-width": "calc(var(--spacing) * 72)",
          "--sidebar-width-icon": "calc(var(--spacing) * 12)",
          "--header-height": "calc(var(--spacing) * 12)",
        } as CSSProperties
      }
    >
      <AppSidebar />
      <SidebarInset className="pb-4">
        <AppHeader />
        <div className="flex min-w-0 flex-1 flex-col overflow-x-hidden px-4 py-4 lg:px-6 lg:py-6">
          <Outlet />
        </div>
        <AppFooter />
      </SidebarInset>
    </SidebarProvider>
  );
}

function AppFooter() {
  const t = useT();

  return (
    <footer className="mt-auto border-t border-border px-4 py-3 lg:px-6">
      <div className="flex min-h-[52px] flex-wrap items-center justify-between gap-4">
        <nav className="flex flex-wrap items-center gap-2">
          <Link
            to="/faq"
            className="flex items-center gap-2 rounded-lg px-3 py-2 text-sm text-muted-foreground transition-colors hover:bg-accent hover:text-foreground"
          >
            <BookOpen className="h-4 w-4" />
            <span>{t("common.help")}</span>
          </Link>
          <a
            href="https://t.me/daca_news"
            target="_blank"
            rel="noopener noreferrer"
            className="flex items-center gap-2 rounded-lg px-3 py-2 text-sm text-muted-foreground transition-colors hover:bg-accent hover:text-foreground"
          >
            <Newspaper className="h-4 w-4" />
            <span>{t("common.news")}</span>
          </a>
          <a
            href="https://t.me/daca_news_chat"
            target="_blank"
            rel="noopener noreferrer"
            className="flex items-center gap-2 rounded-lg px-3 py-2 text-sm text-muted-foreground transition-colors hover:bg-accent hover:text-foreground"
          >
            <span>{t("common.support")}</span>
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
        <p className="text-xs text-muted-foreground">{t("footer.tagline")}</p>
      </div>
    </footer>
  );
}
