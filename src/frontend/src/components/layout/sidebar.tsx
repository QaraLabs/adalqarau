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
import { TestingFeatureBadge } from "@/components/testing-feature-badge";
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
  SidebarMenuButton,
  SidebarMenuItem,
  SidebarMenuSub,
  SidebarMenuSubButton,
  SidebarMenuSubItem,
  SidebarSeparator,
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

  const isRiskIndicatorActive =
    pathname.startsWith("/indicators/") &&
    pathname !== "/indicators/company-search";

  return (
    <Sidebar collapsible="offcanvas" className="border-sidebar-border/80">
      <SidebarHeader className="h-(--header-height) justify-center border-b border-sidebar-border/80 px-3 py-0">
        <SidebarMenu>
          <SidebarMenuItem>
            <SidebarMenuButton asChild className="h-9 rounded-lg px-2 py-1">
              <Link to="/">
                <img src={logoUrl} alt="" className="size-7 shrink-0" />
                <div className="min-w-0">
                  <p className="truncate text-[13px] leading-4 font-semibold">
                    AdalQarau
                  </p>
                  <p className="truncate text-[11px] leading-3 text-sidebar-foreground/55">
                    {appVersion}
                  </p>
                </div>
              </Link>
            </SidebarMenuButton>
          </SidebarMenuItem>
        </SidebarMenu>
      </SidebarHeader>

      <SidebarContent className="gap-0 px-2 py-3">
        <SidebarGroup className="px-0 py-0">
          <SidebarGroupLabel className="h-7 px-2 text-[13px]">
            {m.common_overview()}
          </SidebarGroupLabel>
          <SidebarGroupContent>
            <SidebarMenu className="gap-1">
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

        <SidebarSeparator className="my-3" />

        <SidebarGroup className="px-0 py-0">
          <SidebarGroupContent>
            <SidebarMenu className="gap-1">
              <SidebarMenuItem>
                <SidebarMenuButton
                  asChild
                  isActive={isRiskIndicatorActive}
                  tooltip={m.common_risk_indicators()}
                  className="h-9 rounded-lg px-2.5 font-medium"
                >
                  <Link to="/indicators/contract-sum-increase">
                    <AlertTriangle />
                    <span>{m.common_risk_indicators()}</span>
                  </Link>
                </SidebarMenuButton>
                <SidebarMenuSub className="mx-0 mt-1.5 ml-[18px] gap-0.5 border-sidebar-border/80 py-1 pr-0 pl-3">
                  {indicatorNav.map((item) => (
                    <SidebarMenuSubItem key={item.to}>
                      <SidebarMenuSubButton
                        asChild
                        isActive={pathname === item.to}
                        size="sm"
                        className="h-7 rounded-md px-2 text-[13px]"
                      >
                        <Link to={item.to}>
                          <span className="min-w-0 flex-1 truncate">
                            {item.label}
                          </span>
                          {item.testing ? (
                            <TestingFeatureBadge compact className="ml-auto" />
                          ) : null}
                        </Link>
                      </SidebarMenuSubButton>
                    </SidebarMenuSubItem>
                  ))}
                </SidebarMenuSub>
              </SidebarMenuItem>
            </SidebarMenu>
          </SidebarGroupContent>
        </SidebarGroup>

        <SidebarSeparator className="my-3" />

        <SidebarGroup className="px-0 py-0">
          <SidebarGroupLabel className="h-7 px-2 text-[13px]">
            {m.common_system()}
          </SidebarGroupLabel>
          <SidebarGroupContent>
            <SidebarMenu className="gap-1">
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

      <SidebarFooter className="border-t border-sidebar-border/80 p-3">
        <SidebarMenu>
          <SidebarMenuItem>
            <SidebarMenuButton
              asChild
              size="default"
              tooltip={m.common_account_settings()}
              className="h-12 rounded-lg px-2"
            >
              <Link to="/account">
                <Avatar className="size-8">
                  <AvatarFallback className="text-xs font-medium">
                    {initials || "U"}
                  </AvatarFallback>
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
      <SidebarMenuButton
        asChild
        isActive={active}
        tooltip={label}
        className="h-9 rounded-lg px-2.5 text-sm"
      >
        <Link to={to}>
          {icon}
          <span>{label}</span>
        </Link>
      </SidebarMenuButton>
    </SidebarMenuItem>
  );
}
