import { Link, useRouter, useRouterState } from "@tanstack/react-router";
import {
  CalendarDays,
  HelpCircle,
  LayoutDashboard,
  LogOut,
  Search,
  Settings,
} from "lucide-react";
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
import { INDICATOR_NAV, REGION_LABELS, ROLE_LABELS } from "@/lib/bindings";
import ThemeToggle from "../theme-toggle";

export function AppHeader({ title }: { title?: string }) {
  const { user, logout } = useAuth();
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
    user?.roles?.[0] != null ? (ROLE_LABELS[user.roles[0]] ?? "") : "";
  const regionLabels = user?.regions
    ?.map((region) => REGION_LABELS[region])
    .filter(Boolean)
    .join(", ");
  const pageTitle = title ?? getPageTitle(pathname);
  const today = new Intl.DateTimeFormat("ru-RU", {
    day: "numeric",
    month: "long",
  }).format(new Date());

  return (
    <header className="sticky top-0 z-20 shrink-0 border-b border-border bg-background">
      <div className="flex h-(--header-height) w-full items-center gap-2 px-4 lg:gap-3 lg:px-6">
        <div className="flex min-w-0 flex-1 items-center gap-2">
          <SidebarTrigger className="-ml-1" />
          <Separator
            orientation="vertical"
            className="mx-1 hidden h-4 sm:block"
          />
          <h1 className="truncate text-lg font-semibold tracking-tight">
            {pageTitle}
          </h1>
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
            Быстрый переход
          </span>
          <kbd className="pointer-events-none inline-flex h-6 items-center gap-1 rounded-md border border-border bg-background px-2 font-mono text-[10px] font-medium text-muted-foreground opacity-100 select-none">
            <span>Ctrl</span>
            <span>K</span>
          </kbd>
        </Button>

        <div className="ml-auto flex items-center gap-2">
          <Button
            type="button"
            variant="outline"
            size="sm"
            className="hidden rounded-lg md:inline-flex"
          >
            <CalendarDays data-icon="inline-start" />
            {today}
          </Button>
          <ThemeToggle />
          <Button
            asChild
            variant="outline"
            size="icon-sm"
            className="rounded-lg"
          >
            <Link to="/faq" aria-label="Справка" title="Справка">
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
                  {regionLabels ? (
                    <span className="text-xs font-normal text-muted-foreground">
                      {regionLabels}
                    </span>
                  ) : null}
                </div>
              </DropdownMenuLabel>
              <DropdownMenuItem asChild>
                <Link to="/home">
                  <LayoutDashboard />
                  Кабинет аналитика
                </Link>
              </DropdownMenuItem>
              <DropdownMenuItem asChild>
                <Link to="/account">
                  <Settings />
                  Аккаунт
                </Link>
              </DropdownMenuItem>
              <DropdownMenuSeparator />
              <DropdownMenuItem
                onClick={handleLogout}
                className="text-destructive focus:text-destructive"
              >
                <LogOut />
                Выйти
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
        </div>
      </div>
    </header>
  );
}

function getPageTitle(pathname: string) {
  const indicator = INDICATOR_NAV.find((item) => item.to === pathname);

  if (indicator) return indicator.label;
  if (pathname === "/home") return "Кабинет аналитика";
  if (pathname.startsWith("/suspicious-contracts"))
    return "Подозрительные договоры";
  if (pathname.startsWith("/visualization")) return "Визуализация";
  if (pathname.startsWith("/unloads")) return "Выгрузки";
  if (pathname.startsWith("/account")) return "Аккаунт";
  if (pathname.startsWith("/admin")) return "Администрирование";
  if (pathname.startsWith("/faq")) return "Справка";

  return "AdalQarau";
}
