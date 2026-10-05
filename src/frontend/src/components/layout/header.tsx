import { useRouterState } from "@tanstack/react-router";
import { Search } from "lucide-react";
import { LanguageSwitcher } from "@/components/language-switcher";
import { Button } from "@/components/ui/button";
import { SidebarTrigger } from "@/components/ui/sidebar";
import { getActiveIndicatorNavItem, useIndicatorNav } from "@/lib/bindings";
import { useModifierShortcutLabel } from "@/lib/hooks/use-shortcut-label";
import { m } from "@/paraglide/messages.js";
import ThemeToggle from "../theme-toggle";

export function AppHeader({ title }: { title?: string }) {
  const indicatorNav = useIndicatorNav();
  const shortcut = useModifierShortcutLabel("K");
  const location = useRouterState({
    select: (state) => state.location,
  });
  const { pathname, search } = location;
  const indicator = title
    ? undefined
    : getActiveIndicatorNavItem(indicatorNav, pathname, search.indicator);

  const pageTitle = title ?? indicator?.label ?? getPageTitle(pathname);

  return (
    <header className="sticky top-0 z-20 flex h-(--header-height) shrink-0 items-center gap-2 border-b border-border bg-background transition-[width,height] ease-linear group-has-data-[collapsible=icon]/sidebar-wrapper:h-(--header-height)">
      <div className="flex w-full min-w-0 items-center gap-1 px-3 sm:px-4 lg:gap-2 lg:pr-3 lg:pl-6">
        <SidebarTrigger className="-ml-1 shrink-0" />
        <h1 className="ml-4 hidden min-w-0 flex-1 items-center gap-2 text-sm font-medium min-[420px]:flex sm:text-base lg:ml-6">
          <span className="truncate">{pageTitle}</span>
        </h1>

        <Button
          type="button"
          variant="outline"
          size="default"
          onClick={() =>
            document.dispatchEvent(
              new KeyboardEvent("keydown", {
                key: "k",
                ctrlKey: true,
                bubbles: true,
              }),
            )
          }
          className="hidden min-w-[320px] justify-between rounded-lg border-border bg-background lg:flex xl:min-w-[420px]"
        >
          <span className="inline-flex min-w-0 items-center gap-2 text-muted-foreground">
            <Search data-icon="inline-start" />
            {m.common_quick_jump()}
          </span>
          <kbd className="pointer-events-none inline-flex h-6 min-w-8 items-center justify-center rounded-md bg-muted py-0 pr-2.5 pl-2 font-mono text-[11px] font-medium text-muted-foreground opacity-100 select-none">
            <span>{shortcut}</span>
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

function getPageTitle(pathname: string) {
  if (pathname === "/home") return m.common_overview();
  if (pathname === "/indicators" || pathname === "/indicators/")
    return m.common_risk_indicators();
  if (pathname.startsWith("/suspicious-contracts"))
    return m.common_suspicious_contracts();
  if (pathname.startsWith("/visualization")) return m.common_visualization();
  if (pathname.startsWith("/unloads")) return m.common_unloads();
  if (pathname.startsWith("/indicators/company-search"))
    return m.common_company_search();
  if (pathname.startsWith("/active-tenders")) return m.active_tenders_title();
  if (pathname.startsWith("/account")) return m.common_account();
  if (pathname.startsWith("/admin")) return m.common_admin();

  return m.app_name();
}
