import { Link, useRouter } from "@tanstack/react-router";
import { LayoutDashboard, LogOut, Search, Settings } from "lucide-react";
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
    <header className="sticky top-0 z-20 px-2 pt-2 sm:px-3 sm:pt-3">
      <div className="surface-glass flex h-14 items-center rounded-xl border px-2.5 sm:px-3.5">
        <SidebarTrigger className="mr-2" />
        <div className="min-w-0">
          {title ? (
            <h1 className="truncate text-sm font-semibold tracking-[-0.02em] text-foreground">
              {title}
            </h1>
          ) : (
            <p className="text-xs font-medium uppercase tracking-[0.18em] text-muted-foreground">
              Analyst Workspace
            </p>
          )}
        </div>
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
          className="ml-5 hidden items-center gap-1.5 rounded-full border border-border/70 bg-background/55 px-3 py-1 text-xs text-muted-foreground shadow-[inset_0_1px_0_rgba(255,255,255,0.05)] backdrop-blur-md transition-colors hover:bg-muted/70 sm:flex"
        >
          <span className="inline-flex items-center gap-2">
            <Search className="h-3.5 w-3.5" />
            Быстрый переход
          </span>
          <kbd className="pointer-events-none inline-flex h-5 items-center gap-1 rounded border bg-background px-1.5 font-mono text-[10px] font-medium opacity-100 select-none">
            <span>Ctrl</span>
            <span>K</span>
          </kbd>
        </button>
        <div className="ml-auto flex items-center gap-2">
          <ThemeToggle />

          <DropdownMenu>
            <DropdownMenuTrigger asChild>
              <Button variant="ghost" className="h-9 gap-2 rounded-full px-2.5">
                <Avatar className="h-6 w-6">
                  <AvatarFallback className="text-[10px]">
                    {initials}
                  </AvatarFallback>
                </Avatar>
                <span className="text-sm">{user?.name ?? user?.username}</span>
              </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end" className="w-60 rounded-xl">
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
      </div>
    </header>
  );
}
