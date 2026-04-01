import { Link, useRouterState } from "@tanstack/react-router";
import {
  AlertTriangle,
  BarChart3,
  Download,
  Eye,
  HelpCircle,
  LayoutDashboard,
  Search,
  Settings,
  ShieldAlert,
  UserCog,
  Users,
} from "lucide-react";
import {
  Sidebar,
  SidebarContent,
  SidebarFooter,
  SidebarGroup,
  SidebarGroupContent,
  SidebarGroupLabel,
  SidebarHeader,
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
  SidebarRail,
  SidebarSeparator,
} from "@/components/ui/sidebar";
import { useAuth } from "@/lib/auth-context";
import { INDICATOR_NAV } from "@/lib/bindings";

export function AppSidebar() {
  const { isAdmin } = useAuth();
  const pathname = useRouterState({ select: (s) => s.location.pathname });

  const isActive = (to: string, exact = false) => {
    if (exact) return pathname === to;
    return pathname.startsWith(to);
  };

  return (
    <Sidebar collapsible="icon" variant="sidebar">
      <SidebarHeader className="flex h-14 justify-center px-3">
        <Link
          to="/"
          className="flex items-center gap-2.5 group-data-[collapsible=icon]:justify-center"
        >
          <div className="flex size-8 shrink-0 items-center justify-center rounded-md bg-sidebar-primary/15 text-sidebar-primary">
            <ShieldAlert className="size-4" />
          </div>
          <div className="min-w-0 group-data-[collapsible=icon]:hidden">
            <p className="truncate text-sm leading-none font-semibold tracking-tight">
              AdalQarau
            </p>
            <p className="truncate pt-1 text-[10px] tracking-[0.14em] text-sidebar-foreground/45 uppercase">
              Госзакупки Казахстана
            </p>
          </div>
        </Link>
      </SidebarHeader>

      <SidebarContent className="py-2.5">
        <SidebarGroup>
          <SidebarGroupLabel>Навигация</SidebarGroupLabel>
          <SidebarGroupContent>
            <SidebarMenu>
              <NavLink
                to="/home"
                icon={<LayoutDashboard className="size-4" />}
                label="Кабинет аналитика"
                active={isActive("/home", true)}
              />
              <SidebarMenuItem>
                <SidebarMenuButton
                  isActive={isActive("/indicators")}
                  tooltip="Индикаторы"
                  className="cursor-default"
                >
                  <AlertTriangle className="size-4" />
                  <span>Индикаторы</span>
                </SidebarMenuButton>
                <div className="ml-4 border-l border-sidebar-border pl-3 group-data-[collapsible=icon]:hidden">
                  {INDICATOR_NAV.map((item) => (
                    <Link
                      key={item.to}
                      to={item.to}
                      className={
                        pathname === item.to
                          ? "mt-1 block rounded-sm bg-sidebar-accent px-2.5 py-1.5 text-xs font-medium text-sidebar-accent-foreground"
                          : "mt-1 block rounded-sm px-2.5 py-1.5 text-xs text-sidebar-foreground/60 transition-colors hover:bg-sidebar-accent hover:text-sidebar-accent-foreground"
                      }
                    >
                      {item.label}
                    </Link>
                  ))}
                </div>
              </SidebarMenuItem>
              <NavLink
                to="/indicators/company-search"
                icon={<Search className="size-4" />}
                label="Поиск компаний"
                active={isActive("/indicators/company-search")}
              />
              <NavLink
                to="/suspicious-contracts"
                icon={<Eye className="size-4" />}
                label="Подозрительные договоры"
                active={isActive("/suspicious-contracts")}
              />
              <NavLink
                to="/unloads"
                icon={<Download className="size-4" />}
                label="Выгрузки"
                active={isActive("/unloads")}
              />
              <NavLink
                to="/visualization"
                icon={<BarChart3 className="size-4" />}
                label="Визуализация"
                active={isActive("/visualization")}
              />
            </SidebarMenu>
          </SidebarGroupContent>
        </SidebarGroup>

        <SidebarSeparator />

        <SidebarGroup>
          <SidebarGroupLabel>Система</SidebarGroupLabel>
          <SidebarGroupContent>
            <SidebarMenu>
              <NavLink
                to="/faq"
                icon={<HelpCircle className="size-4" />}
                label="Справка"
                active={isActive("/faq")}
              />
              {isAdmin ? (
                <NavLink
                  to="/admin"
                  icon={<Users className="size-4" />}
                  label="Администрация"
                  active={isActive("/admin")}
                />
              ) : null}
            </SidebarMenu>
          </SidebarGroupContent>
        </SidebarGroup>
      </SidebarContent>

      <SidebarFooter className="border-t border-sidebar-border px-2 py-2">
        <SidebarMenu>
          <NavLink
            to="/account"
            icon={
              isAdmin ? (
                <UserCog className="size-4" />
              ) : (
                <Settings className="size-4" />
              )
            }
            label="Аккаунт"
            active={isActive("/account")}
          />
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
        <Link to={to} className="rounded-sm">
          {icon}
          <span>{label}</span>
        </Link>
      </SidebarMenuButton>
    </SidebarMenuItem>
  );
}
