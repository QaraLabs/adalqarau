import { Link, useRouter } from "@tanstack/react-router";
import {
  Globe2,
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
import { SidebarTrigger } from "@/components/ui/sidebar";
import { useAuth } from "@/lib/auth-context";
import { REGION_LABELS, ROLE_LABELS } from "@/lib/bindings";
import ThemeToggle from "../theme-toggle";

export function AppHeader({ title }: { title?: string }) {
  const { user, logout } = useAuth();

  const router = useRouter();

  function handleLogout() {
    logout();
    void router.invalidate().then(() => router.navigate({ to: "/login" }));
  }

  const initials = user?.name
    ? user.name
        .split(" ")
        .map((n) => n[0])
        .join("")
        .toUpperCase()
        .slice(0, 2)
    : "?";

  const roleLabel =
    user?.roles?.[0] != null ? (ROLE_LABELS[user.roles[0]] ?? "") : "";
  const regionLabels = user?.regions
    ?.map((r) => REGION_LABELS[r])
    .filter(Boolean)
    .join(", ");

  return (
    <header className="sticky top-0 z-20 flex h-14 items-center border-b bg-background/80 px-4 backdrop-blur sm:px-6">
      <SidebarTrigger className="mr-2" />
      {title ? (
        <h1 className="text-sm font-semibold text-foreground">{title}</h1>
      ) : null}
      <button
        onClick={() =>
          document.dispatchEvent(
            new KeyboardEvent("keydown", {
              key: "k",
              ctrlKey: true,
              bubbles: true,
            }),
          )
        }
        className="ml-6 hidden items-center gap-1.5 rounded-md border bg-muted/50 px-3 py-1 text-xs text-muted-foreground transition-colors hover:bg-muted sm:flex"
      >
        <span className="inline-flex items-center gap-2">
          <Search className="h-3.5 w-3.5" />
          Быстрый переход по разделам и индикаторам
        </span>
        <kbd className="pointer-events-none inline-flex h-5 items-center gap-1 rounded border bg-background px-1.5 font-mono text-[10px] font-medium opacity-100 select-none">
          <span>Ctrl</span>
          <span>K</span>
        </kbd>
      </button>
      <div className="ml-auto flex items-center gap-2">
        {/* <Button
          variant="ghost"
          size="icon"
          onClick={() => setTheme(theme === "dark" ? "light" : "dark")}
          className="h-8 w-8"
        >
          {theme === "dark" ? (
            <Sun className="h-4 w-4" />
          ) : (
            <Moon className="h-4 w-4" />
          )}
        </Button> */}
        <ThemeToggle />

        <DropdownMenu>
          <DropdownMenuTrigger asChild>
            <Button variant="ghost" className="h-8 gap-2 px-2">
              <Avatar className="h-6 w-6">
                <AvatarFallback className="text-[10px]">
                  {initials}
                </AvatarFallback>
              </Avatar>
              <span className="text-sm">{user?.name ?? user?.username}</span>
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end" className="w-56">
            <DropdownMenuLabel>
              <div className="flex flex-col gap-0.5">
                <span className="font-medium">{user?.name}</span>
                <span className="text-xs font-normal text-muted-foreground">
                  @{user?.username}
                </span>
                {roleLabel && (
                  <span className="text-xs font-normal text-muted-foreground">
                    {roleLabel}
                  </span>
                )}
                {regionLabels && (
                  <span className="text-xs font-normal text-muted-foreground">
                    {regionLabels}
                  </span>
                )}
              </div>
            </DropdownMenuLabel>
            <DropdownMenuSeparator />
            <DropdownMenuItem asChild>
              <Link to="/">
                <Globe2 className="mr-2 h-4 w-4" />
                Назад к открытой аналитике
              </Link>
            </DropdownMenuItem>
            <DropdownMenuItem asChild>
              <Link to="/home">
                <LayoutDashboard className="mr-2 h-4 w-4" />
                Кабинет аналитика
              </Link>
            </DropdownMenuItem>
            <DropdownMenuItem asChild>
              <Link to="/account">
                <Settings className="mr-2 h-4 w-4" />
                Аккаунт
              </Link>
            </DropdownMenuItem>
            <DropdownMenuSeparator />
            <DropdownMenuItem
              onClick={handleLogout}
              className="text-destructive focus:text-destructive"
            >
              <LogOut className="mr-2 h-4 w-4" />
              Выйти
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
      </div>
    </header>
  );
}
