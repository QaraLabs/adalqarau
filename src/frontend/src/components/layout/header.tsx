import { useRouterState } from "@tanstack/react-router";
import { Search } from "lucide-react";
import { LanguageSwitcher } from "@/components/language-switcher";
import { Button } from "@/components/ui/button";
import { SidebarTrigger } from "@/components/ui/sidebar";
import { useIndicatorNav } from "@/lib/bindings";
import { m } from "@/paraglide/messages.js";
import ThemeToggle from "../theme-toggle";

export function AppHeader({ title }: { title?: string }) {
  const indicatorNav = useIndicatorNav();
  const pathname = useRouterState({
    select: (state) => state.location.pathname,
  });

  const pageTitle = title ?? getPageTitle(pathname, indicatorNav);

  return (
    <header className="sticky top-0 z-20 flex h-(--header-height) shrink-0 items-center gap-2 border-b border-border bg-background transition-[width,height] ease-linear group-has-data-[collapsible=icon]/sidebar-wrapper:h-(--header-height)">
      <div className="flex w-full min-w-0 items-center gap-1 px-3 sm:px-4 lg:gap-2 lg:px-6">
        <SidebarTrigger className="-ml-1 shrink-0" />
        <h1 className="hidden min-w-0 flex-1 truncate text-sm font-medium min-[420px]:block sm:text-base">
          {pageTitle}
        </h1>

        <Button
          type="button"
          variant="outline"
          size="sm"
          onClick={() =>
            document.dispatchEvent(
              new KeyboardEvent("keydown", {
                key: "k",
                ctrlKey: true,
                bubbles: true,
              }),
            )
          }
          className="hidden min-w-[220px] justify-between rounded-lg lg:flex"
        >
          <span className="inline-flex items-center gap-2 text-muted-foreground">
            <Search data-icon="inline-start" />
            {m.common_quick_jump()}
          </span>
          <kbd className="pointer-events-none inline-flex h-6 items-center gap-1 rounded-md border border-border bg-background px-2 font-mono text-[10px] font-medium text-muted-foreground opacity-100 select-none">
            <span>Ctrl</span>
            <span>K</span>
          </kbd>
        </Button>

        <div className="ml-auto flex shrink-0 items-center gap-2">
          <ThemeToggle />
          <LanguageSwitcher />
        </div>
      </div>
    </header>
  );
}

function getPageTitle(
  pathname: string,
  indicatorNav: ReturnType<typeof useIndicatorNav>,
) {
  const indicator = indicatorNav.find((item) => item.to === pathname);

  if (indicator) return indicator.label;
  if (pathname === "/home") return m.common_home();
  if (pathname.startsWith("/suspicious-contracts"))
    return m.common_suspicious_contracts();
  if (pathname.startsWith("/visualization")) return m.common_visualization();
  if (pathname.startsWith("/unloads")) return m.common_unloads();
  if (pathname.startsWith("/account")) return m.common_account();
  if (pathname.startsWith("/admin")) return m.common_admin();
  if (pathname.startsWith("/faq")) return m.common_help();

  return m.app_name();
}
