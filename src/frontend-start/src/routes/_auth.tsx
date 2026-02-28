import {
  createFileRoute,
  Link,
  Outlet,
  useRouter,
} from "@tanstack/react-router";
import { BookOpen, HelpCircle, Newspaper, Send } from "lucide-react";
import { useEffect } from "react";
import { AppHeader } from "@/components/layout/header";
import { AppSidebar } from "@/components/layout/sidebar";
import { useAuth } from "@/lib/auth-context";

export const Route = createFileRoute("/_auth")({
  component: AuthLayout,
});

function AuthLayout() {
  const router = useRouter();
  const { isAuthenticated, isReady } = useAuth();

  useEffect(() => {
    if (isReady && !isAuthenticated) {
      void router.navigate({ to: "/login" });
    }
  }, [isAuthenticated, isReady, router]);

  if (!isReady || !isAuthenticated) {
    return null;
  }

  return (
    <div className="flex min-h-dvh">
      <AppSidebar />
      <div className="flex flex-1 flex-col pl-60">
        <AppHeader />
        <main className="flex-1 pt-14">
          <Outlet />
        </main>
        <AppFooter />
      </div>
    </div>
  );
}

function AppFooter() {
  return (
    <footer className="border-t bg-card/30 py-4 pl-0">
      <div className="flex flex-wrap items-center justify-between gap-4 px-6">
        <nav className="flex flex-wrap items-center gap-1">
          <Link
            to="/faq"
            className="flex items-center gap-1.5 rounded-md px-3 py-1.5 text-sm text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground"
          >
            <BookOpen className="h-4 w-4" />
            <span>Справка</span>
          </Link>
          <a
            href="https://t.me/daca_news"
            target="_blank"
            rel="noopener noreferrer"
            className="flex items-center gap-1.5 rounded-md px-3 py-1.5 text-sm text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground"
          >
            <Newspaper className="h-4 w-4" />
            <span>Новости</span>
          </a>
          <a
            href="https://t.me/daca_news_chat"
            target="_blank"
            rel="noopener noreferrer"
            className="flex items-center gap-1.5 rounded-md px-3 py-1.5 text-sm text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground"
          >
            <HelpCircle className="h-4 w-4" />
            <span>Поддержка</span>
          </a>
          <a
            href="https://t.me/daca_info_bot"
            target="_blank"
            rel="noopener noreferrer"
            className="flex items-center gap-1.5 rounded-md px-3 py-1.5 text-sm text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground"
          >
            <Send className="h-4 w-4" />
            <span>Telegram</span>
          </a>
        </nav>
      </div>
    </footer>
  );
}
