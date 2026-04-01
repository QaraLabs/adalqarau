import {
  createFileRoute,
  Link,
  Outlet,
  redirect,
} from "@tanstack/react-router";
import { BookOpen, HelpCircle, Newspaper, Send } from "lucide-react";
import { useEffect, useState } from "react";
import { AppHeader } from "@/components/layout/header";
import { AppSidebar } from "@/components/layout/sidebar";
import { SidebarInset, SidebarProvider } from "@/components/ui/sidebar";
import { authSession } from "@/lib/auth-context";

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
    <SidebarProvider defaultOpen={defaultSidebarOpen} className="min-h-dvh">
      <AppSidebar />
      <SidebarInset>
        <AppHeader />
        <div className="flex min-w-0 flex-1 flex-col overflow-x-hidden px-2 pb-2 sm:px-3 sm:pb-3">
          <Outlet />
        </div>
        <AppFooter />
      </SidebarInset>
    </SidebarProvider>
  );
}

function AppFooter() {
  return (
    <footer className="px-2 pb-2 sm:px-3 sm:pb-3">
      <div className="surface-glass flex min-h-[68px] flex-wrap items-center justify-between gap-4 rounded-xl border px-4 py-3">
        <nav className="flex flex-wrap items-center gap-1">
          <Link
            to="/faq"
            className="flex items-center gap-1.5 rounded-full px-3 py-1.5 text-sm text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground"
          >
            <BookOpen className="h-4 w-4" />
            <span>Справка</span>
          </Link>
          <a
            href="https://t.me/daca_news"
            target="_blank"
            rel="noopener noreferrer"
            className="flex items-center gap-1.5 rounded-full px-3 py-1.5 text-sm text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground"
          >
            <Newspaper className="h-4 w-4" />
            <span>Новости</span>
          </a>
          <a
            href="https://t.me/daca_news_chat"
            target="_blank"
            rel="noopener noreferrer"
            className="flex items-center gap-1.5 rounded-full px-3 py-1.5 text-sm text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground"
          >
            <HelpCircle className="h-4 w-4" />
            <span>Поддержка</span>
          </a>
          <a
            href="https://t.me/daca_info_bot"
            target="_blank"
            rel="noopener noreferrer"
            className="flex items-center gap-1.5 rounded-full px-3 py-1.5 text-sm text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground"
          >
            <Send className="h-4 w-4" />
            <span>Telegram</span>
          </a>
        </nav>
      </div>
    </footer>
  );
}
