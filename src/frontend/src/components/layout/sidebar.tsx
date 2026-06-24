import { Link, useRouterState } from "@tanstack/react-router";
import {
  AlertTriangle,
  BarChart3,
  Download,
  Eye,
  HelpCircle,
  LayoutDashboard,
  Search,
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
} from "@/components/ui/sidebar";
import { useAuth } from "@/lib/auth-context";
import { useIndicatorNav } from "@/lib/bindings";
import { appVersion } from "@/lib/build-info";
import { getUserDisplayName, getUserInitials } from "@/lib/user-display";
import logoUrl from "@/logo.svg";
import { m } from "@/paraglide/messages.js";

export function AppSidebar() {
  const { isAdmin, isViewer, user } = useAuth();
  const indicatorNav = useIndicatorNav();
  const pathname = useRouterState({
    select: (state) => state.location.pathname,
  });

  const displayName = getUserDisplayName(user);
  const initials = getUserInitials(user);

  const isActive = (to: string, exact = false) => {
    if (exact) return pathname === to;
    return pathname.startsWith(to);
  };

  return (
    <Sidebar collapsible="offcanvas">
      <SidebarHeader className="pb-1">
        <SidebarMenu>
          <SidebarMenuItem>
            <SidebarMenuButton
              asChild
              className="data-[slot=sidebar-menu-button]:h-auto data-[slot=sidebar-menu-button]:p-1.5"
            >
              <Link to="/">
                <div className="flex size-9 shrink-0 items-center justify-center">
                  <img src={logoUrl} alt="" className="size-8" />
                </div>
                <div className="min-w-0">
                  <p className="truncate text-sm font-semibold">AdalQarau</p>
                  <p className="truncate text-xs text-sidebar-foreground/60">
                    {appVersion}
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
              {!isViewer ? (
                <NavLink
                  to="/home"
                  icon={<LayoutDashboard />}
                  label={m.common_home()}
                  active={isActive("/home", true)}
                />
              ) : null}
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

        <SidebarGroup className="py-1">
          <SidebarGroupContent>
            <SidebarMenu>
              <SidebarMenuItem>
                <SidebarMenuButton
                  asChild
                  isActive={false}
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
                <Avatar>
                  <AvatarFallback>{initials || "U"}</AvatarFallback>
                </Avatar>
                <div className="grid min-w-0 flex-1 text-left leading-tight group-data-[collapsible=icon]:hidden">
                  <span className="truncate text-sm font-medium">
                    {displayName}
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
