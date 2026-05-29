import { Link, useRouter, useRouterState } from "@tanstack/react-router";
import {
  HelpCircle,
  LayoutDashboard,
  LogOut,
  Search,
  Settings,
} from "lucide-react";
import { LanguageSwitcher } from "@/components/language-switcher";
import { Avatar, AvatarFallback } from "@/components/ui/avatar";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { Separator } from "@/components/ui/separator";
import { SidebarTrigger } from "@/components/ui/sidebar";
import { useAuth } from "@/lib/auth-context";
import {
  useIndicatorNav,
  useRegionLabels,
  useRoleLabels,
} from "@/lib/bindings";
import { useT } from "@/lib/i18n";
import ThemeToggle from "../theme-toggle";

export function AppHeader({ title }: { title?: string }) {
  const { user, logout } = useAuth();
  const t = useT();
  const indicatorNav = useIndicatorNav();
  const regionLabels = useRegionLabels();
  const roleLabels = useRoleLabels();
  const router = useRouter();
  const pathname = useRouterState({
    select: (state) => state.location.pathname,
  });

  function handleLogout() {
    logout();
    void router.invalidate().then(() => router.navigate({ to: "/login" }));
  }

  const initials = user?.name
    ? user.name
        .split(" ")
        .map((name) => name[0])
        .join("")
        .toUpperCase()
        .slice(0, 2)
    : "?";

  const roleLabel =
    user?.roles?.[0] != null ? (roleLabels[user.roles[0]] ?? "") : "";
  const userRegionLabels = user?.regions
    ?.map((region) => regionLabels[region])
    .filter(Boolean)
    .join(", ");
  const pageTitle = title ?? getPageTitle(pathname, indicatorNav, t);

  return (
    <header className="sticky top-0 z-20 shrink-0 border-b border-border bg-background transition-[width,height] ease-linear group-has-data-[collapsible=icon]/sidebar-wrapper:h-(--header-height)">
      <div className="flex h-(--header-height) w-full items-center gap-1 px-4 lg:gap-2 lg:px-6">
        <div className="flex min-w-0 flex-1 items-center gap-2">
          <SidebarTrigger className="-ml-1" />
          <Separator
            orientation="vertical"
            className="mx-2 data-[orientation=vertical]:h-4"
          />
          <h1 className="truncate text-base font-medium">{pageTitle}</h1>
        </div>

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
          className="hidden min-w-[220px] justify-between rounded-lg sm:flex"
        >
          <span className="inline-flex items-center gap-2 text-muted-foreground">
            <Search data-icon="inline-start" />
            {t("common.quickJump")}
          </span>
          <kbd className="pointer-events-none inline-flex h-6 items-center gap-1 rounded-md border border-border bg-background px-2 font-mono text-[10px] font-medium text-muted-foreground opacity-100 select-none">
            <span>Ctrl</span>
            <span>K</span>
          </kbd>
        </Button>

        <div className="ml-auto flex items-center gap-2">
          <ThemeToggle />
          <LanguageSwitcher />
          <Button
            asChild
            variant="outline"
            size="icon-sm"
            className="rounded-lg"
          >
            <Link
              to="/faq"
              aria-label={t("common.help")}
              title={t("common.help")}
            >
              <HelpCircle />
            </Link>
          </Button>

          <DropdownMenu>
            <DropdownMenuTrigger asChild>
              <Button variant="outline" size="icon-sm" className="rounded-lg">
                <Avatar className="size-7">
                  <AvatarFallback className="text-[10px]">
                    {initials}
                  </AvatarFallback>
                </Avatar>
              </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end" className="w-60 rounded-xl">
              <DropdownMenuLabel>
                <div className="flex flex-col gap-0.5">
                  <span className="font-medium">{user?.name}</span>
                  <span className="text-xs font-normal text-muted-foreground">
                    @{user?.username}
                  </span>
                  {roleLabel ? (
                    <span className="text-xs font-normal text-muted-foreground">
                      {roleLabel}
                    </span>
                  ) : null}
                  {userRegionLabels ? (
                    <span className="text-xs font-normal text-muted-foreground">
                      {userRegionLabels}
                    </span>
                  ) : null}
                </div>
              </DropdownMenuLabel>
              <DropdownMenuItem asChild>
                <Link to="/home">
                  <LayoutDashboard />
                  {t("common.home")}
                </Link>
              </DropdownMenuItem>
              <DropdownMenuItem asChild>
                <Link to="/account">
                  <Settings />
                  {t("common.account")}
                </Link>
              </DropdownMenuItem>
              <DropdownMenuSeparator />
              <DropdownMenuItem
                onClick={handleLogout}
                className="text-destructive focus:text-destructive"
              >
                <LogOut />
                {t("common.logout")}
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
        </div>
      </div>
    </header>
  );
}

function getPageTitle(
  pathname: string,
  indicatorNav: ReturnType<typeof useIndicatorNav>,
  t: ReturnType<typeof useT>,
) {
  const indicator = indicatorNav.find((item) => item.to === pathname);

  if (indicator) return indicator.label;
  if (pathname === "/home") return t("common.home");
  if (pathname.startsWith("/suspicious-contracts"))
    return t("common.suspiciousContracts");
  if (pathname.startsWith("/visualization")) return t("common.visualization");
  if (pathname.startsWith("/unloads")) return t("common.unloads");
  if (pathname.startsWith("/account")) return t("common.account");
  if (pathname.startsWith("/admin")) return t("common.admin");
  if (pathname.startsWith("/faq")) return t("common.help");

  return t("app.name");
}
