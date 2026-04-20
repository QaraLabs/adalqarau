import { Link, useRouterState } from "@tanstack/react-router";
import {
  AlertTriangle,
  BarChart3,
  Download,
  Eye,
  HelpCircle,
  LayoutDashboard,
  Search,
  ShieldAlert,
  Users,
} from "lucide-react";
import { Avatar, AvatarFallback } from "@/components/ui/avatar";
import {
  Sidebar,
  SidebarContent,
  SidebarFooter,
  SidebarGroup,
  SidebarGroupContent,
  SidebarGroupLabel,
  SidebarHeader,
  SidebarMenu,
  SidebarMenuBadge,
  SidebarMenuButton,
  SidebarMenuItem,
  SidebarMenuSub,
  SidebarMenuSubButton,
  SidebarMenuSubItem,
  SidebarRail,
  SidebarSeparator,
} from "@/components/ui/sidebar";
import { useAuth } from "@/lib/auth-context";
import { INDICATOR_NAV } from "@/lib/bindings";

export function AppSidebar() {
  const { isAdmin, user } = useAuth();
  const pathname = useRouterState({
    select: (state) => state.location.pathname,
  });

  const initials = user?.name
    ? user.name
        .split(" ")
        .map((name) => name[0])
        .join("")
        .toUpperCase()
        .slice(0, 2)
    : "?";

  const isActive = (to: string, exact = false) => {
    if (exact) return pathname === to;
    return pathname.startsWith(to);
  };

  return (
    <Sidebar collapsible="offcanvas" variant="inset">
      <SidebarHeader className="pb-1">
        <SidebarMenu>
          <SidebarMenuItem>
            <SidebarMenuButton
              asChild
              className="data-[slot=sidebar-menu-button]:h-auto data-[slot=sidebar-menu-button]:p-2"
            >
              <Link to="/">
                <div className="flex size-9 shrink-0 items-center justify-center rounded-full bg-sidebar-primary text-sidebar-primary-foreground">
                  <ShieldAlert />
                </div>
                <div className="min-w-0">
                  <p className="truncate text-base font-semibold tracking-tight">
                    AdalQarau
                  </p>
                  <p className="truncate text-xs text-sidebar-foreground/60">
                    Аналитика госзакупок Казахстана
                  </p>
                </div>
              </Link>
            </SidebarMenuButton>
          </SidebarMenuItem>
        </SidebarMenu>
      </SidebarHeader>

      <SidebarContent className="gap-0 px-2 pb-4">
        <SidebarGroup className="px-2 py-1">
          <SidebarGroupLabel>Обзор</SidebarGroupLabel>
          <SidebarGroupContent>
            <SidebarMenu>
              <NavLink
                to="/home"
                icon={<LayoutDashboard />}
                label="Кабинет аналитика"
                active={isActive("/home", true)}
              />
              <NavLink
                to="/visualization"
                icon={<BarChart3 />}
                label="Визуализация"
                active={isActive("/visualization")}
              />
              <NavLink
                to="/suspicious-contracts"
                icon={<Eye />}
                label="Подозрительные договоры"
                active={isActive("/suspicious-contracts")}
              />
              <NavLink
                to="/unloads"
                icon={<Download />}
                label="Выгрузки"
                active={isActive("/unloads")}
              />
              <NavLink
                to="/indicators/company-search"
                icon={<Search />}
                label="Поиск компаний"
                active={isActive("/indicators/company-search")}
              />
            </SidebarMenu>
          </SidebarGroupContent>
        </SidebarGroup>

        <SidebarSeparator />

        <SidebarGroup className="px-2 py-1">
          <SidebarGroupLabel>Индикаторы</SidebarGroupLabel>
          <SidebarGroupContent>
            <SidebarMenu>
              <SidebarMenuItem>
                <SidebarMenuButton
                  asChild
                  isActive={isActive("/indicators")}
                  tooltip="Индикаторы риска"
                >
                  <Link to="/indicators/contract-sum-increase">
                    <AlertTriangle />
                    <span>Индикаторы риска</span>
                  </Link>
                </SidebarMenuButton>
                <SidebarMenuBadge>{INDICATOR_NAV.length}</SidebarMenuBadge>
                <SidebarMenuSub>
                  {INDICATOR_NAV.map((item) => (
                    <SidebarMenuSubItem key={item.to}>
                      <SidebarMenuSubButton
                        asChild
                        isActive={pathname === item.to}
                        size="sm"
                      >
                        <Link to={item.to}>
                          <span>{item.label}</span>
                        </Link>
                      </SidebarMenuSubButton>
                    </SidebarMenuSubItem>
                  ))}
                </SidebarMenuSub>
              </SidebarMenuItem>
            </SidebarMenu>
          </SidebarGroupContent>
        </SidebarGroup>

        <SidebarSeparator />

        <SidebarGroup className="px-2 py-1">
          <SidebarGroupLabel>Система</SidebarGroupLabel>
          <SidebarGroupContent>
            <SidebarMenu>
              <NavLink
                to="/faq"
                icon={<HelpCircle />}
                label="Справка"
                active={isActive("/faq")}
              />
              {isAdmin ? (
                <NavLink
                  to="/admin"
                  icon={<Users />}
                  label="Администрирование"
                  active={isActive("/admin")}
                />
              ) : null}
            </SidebarMenu>
          </SidebarGroupContent>
        </SidebarGroup>
      </SidebarContent>

      <SidebarFooter className="px-3 pb-4">
        <SidebarMenu>
          <SidebarMenuItem>
            <SidebarMenuButton
              asChild
              size="lg"
              tooltip="Настройки аккаунта"
              className="h-14 px-2.5"
            >
              <Link to="/account">
                <Avatar className="size-9 rounded-full border border-sidebar-border">
                  <AvatarFallback className="bg-sidebar-primary text-[11px] font-semibold text-sidebar-primary-foreground">
                    {initials}
                  </AvatarFallback>
                </Avatar>
                <div className="grid min-w-0 flex-1 text-left leading-tight group-data-[collapsible=icon]:hidden">
                  <span className="truncate text-sm font-medium">
                    {user?.name ?? user?.username}
                  </span>
                  <span className="truncate text-xs text-sidebar-foreground/60">
                    Настройки аккаунта
                  </span>
                </div>
              </Link>
            </SidebarMenuButton>
          </SidebarMenuItem>
        </SidebarMenu>
      </SidebarFooter>

      <SidebarRail />
    </Sidebar>
  );
}

function NavLink({
  to,
  icon,
  label,
  active,
}: {
  to: string;
  icon: React.ReactNode;
  label: string;
  active: boolean;
}) {
  return (
    <SidebarMenuItem>
      <SidebarMenuButton asChild isActive={active} tooltip={label}>
        <Link to={to}>
          {icon}
          <span>{label}</span>
        </Link>
      </SidebarMenuButton>
    </SidebarMenuItem>
  );
}
