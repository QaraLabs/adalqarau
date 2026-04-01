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
    <Sidebar collapsible="icon" variant="floating" className="p-1">
      <SidebarHeader className="h-16 border-b border-sidebar-border/70 px-2.5 py-1">
        <Link
          to="/"
          className="flex h-full items-center gap-3 rounded-xl border border-transparent px-2 transition-all hover:border-sidebar-border/80 hover:bg-sidebar-accent/55 group-data-[collapsible=icon]:justify-center group-data-[collapsible=icon]:px-0"
        >
          <div className="flex size-9 shrink-0 items-center justify-center rounded-xl bg-[linear-gradient(135deg,color-mix(in_oklab,var(--sidebar-primary)_16%,transparent),color-mix(in_oklab,var(--sidebar-primary)_30%,white_8%))] text-sidebar-primary shadow-[0_18px_36px_-24px_rgba(37,99,235,0.65)]">
            <ShieldAlert className="size-4.5" />
          </div>
          <div className="min-w-0 group-data-[collapsible=icon]:hidden">
            <p className="truncate text-sm leading-none font-semibold tracking-[-0.02em]">
              AdalQarau
            </p>
            <p className="truncate pt-1 text-[10px] uppercase tracking-[0.16em] text-sidebar-foreground/55">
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
                <div className="ml-4 border-l border-sidebar-border/70 pl-3 group-data-[collapsible=icon]:hidden">
                  {INDICATOR_NAV.map((item) => (
                    <Link
                      key={item.to}
                      to={item.to}
                      className={
                        pathname === item.to
                          ? "mt-1 block rounded-lg bg-sidebar-accent px-2.5 py-1.5 text-xs font-medium text-sidebar-accent-foreground shadow-[inset_0_1px_0_rgba(255,255,255,0.06)]"
                          : "mt-1 block rounded-lg px-2.5 py-1.5 text-xs text-sidebar-foreground/70 transition-colors hover:bg-sidebar-accent hover:text-sidebar-accent-foreground"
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

      <SidebarFooter className="min-h-[64px] justify-center border-t border-sidebar-border/70 px-2 py-1">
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
        <Link to={to} className="rounded-xl">
          {icon}
          <span>{label}</span>
        </Link>
      </SidebarMenuButton>
    </SidebarMenuItem>
  );
}
