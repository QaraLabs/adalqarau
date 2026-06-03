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
import { useIndicatorNav } from "@/lib/bindings";
import { m } from "@/paraglide/messages.js";

export function AppSidebar() {
  const { isAdmin, user } = useAuth();
  const indicatorNav = useIndicatorNav();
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
              className="data-[slot=sidebar-menu-button]:h-auto data-[slot=sidebar-menu-button]:p-1.5"
            >
              <Link to="/">
                <div className="flex size-8 shrink-0 items-center justify-center rounded-lg border border-sidebar-border bg-sidebar text-sidebar-foreground">
                  <ShieldAlert className="size-4" />
                </div>
                <div className="min-w-0">
                  <p className="truncate text-base font-semibold">AdalQarau</p>
                  <p className="truncate text-xs text-sidebar-foreground/60">
                    {m.app_short_description()}
                  </p>
                </div>
              </Link>
            </SidebarMenuButton>
          </SidebarMenuItem>
        </SidebarMenu>
      </SidebarHeader>

      <SidebarContent className="gap-0 pb-4">
        <SidebarGroup className="py-1">
          <SidebarGroupLabel>{m.common_overview()}</SidebarGroupLabel>
          <SidebarGroupContent>
            <SidebarMenu>
              <NavLink
                to="/home"
                icon={<LayoutDashboard />}
                label={m.common_home()}
                active={isActive("/home", true)}
              />
              <NavLink
                to="/visualization"
                icon={<BarChart3 />}
                label={m.common_visualization()}
                active={isActive("/visualization")}
              />
              <NavLink
                to="/suspicious-contracts"
                icon={<Eye />}
                label={m.common_suspicious_contracts()}
                active={isActive("/suspicious-contracts")}
              />
              <NavLink
                to="/unloads"
                icon={<Download />}
                label={m.common_unloads()}
                active={isActive("/unloads")}
              />
              <NavLink
                to="/indicators/company-search"
                icon={<Search />}
                label={m.common_company_search()}
                active={isActive("/indicators/company-search")}
              />
            </SidebarMenu>
          </SidebarGroupContent>
        </SidebarGroup>

        <SidebarSeparator />

        <SidebarGroup className="py-1">
          <SidebarGroupLabel>{m.common_indicators()}</SidebarGroupLabel>
          <SidebarGroupContent>
            <SidebarMenu>
              <SidebarMenuItem>
                <SidebarMenuButton
                  asChild
                  isActive={isActive("/indicators")}
                  tooltip={m.common_risk_indicators()}
                >
                  <Link to="/indicators/contract-sum-increase">
                    <AlertTriangle />
                    <span>{m.common_risk_indicators()}</span>
                  </Link>
                </SidebarMenuButton>
                <SidebarMenuBadge>{indicatorNav.length}</SidebarMenuBadge>
                <SidebarMenuSub>
                  {indicatorNav.map((item) => (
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

        <SidebarGroup className="py-1">
          <SidebarGroupLabel>{m.common_system()}</SidebarGroupLabel>
          <SidebarGroupContent>
            <SidebarMenu>
              <NavLink
                to="/faq"
                icon={<HelpCircle />}
                label={m.common_help()}
                active={isActive("/faq")}
              />
              {isAdmin ? (
                <NavLink
                  to="/admin"
                  icon={<Users />}
                  label={m.common_admin()}
                  active={isActive("/admin")}
                />
              ) : null}
            </SidebarMenu>
          </SidebarGroupContent>
        </SidebarGroup>
      </SidebarContent>

      <SidebarFooter className="pb-4">
        <SidebarMenu>
          <SidebarMenuItem>
            <SidebarMenuButton
              asChild
              size="default"
              tooltip={m.common_account_settings()}
              className="h-auto px-2"
            >
              <Link to="/account">
                <Avatar className="size-8 rounded-lg border border-sidebar-border">
                  <AvatarFallback className="rounded-lg bg-sidebar text-[11px] font-semibold text-sidebar-foreground">
                    {initials}
                  </AvatarFallback>
                </Avatar>
                <div className="grid min-w-0 flex-1 text-left leading-tight group-data-[collapsible=icon]:hidden">
                  <span className="truncate text-sm font-medium">
                    {user?.name ?? user?.username}
                  </span>
                  <span className="truncate text-xs text-sidebar-foreground/60">
                    {m.common_account_settings()}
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
