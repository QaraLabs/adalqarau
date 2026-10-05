import { Link, useRouterState } from "@tanstack/react-router";
import {
  AlertTriangle,
  BarChart3,
  Building2,
  ClipboardList,
  Download,
  Eye,
  HelpCircle,
  LayoutDashboard,
  Users,
} from "lucide-react";
import { Fragment } from "react";
import { BrandMark } from "@/components/brand-mark";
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
import { getActiveIndicatorNavItem, useIndicatorNav } from "@/lib/bindings";
import { appVersion } from "@/lib/build-info";
import { getUserDisplayName, getUserInitials } from "@/lib/user-display";
import { m } from "@/paraglide/messages.js";

export function AppSidebar() {
  const { isAdmin, isParticipantOnly, user } = useAuth();
  const indicatorNav = useIndicatorNav();
  const location = useRouterState({
    select: (state) => state.location,
  });
  const { pathname, search } = location;
  const activeIndicator = getActiveIndicatorNavItem(
    indicatorNav,
    pathname,
    search.indicator,
  );

  const displayName = getUserDisplayName(user);
  const initials = getUserInitials(user);

  const isActive = (to: string, exact = false) => {
    if (exact) return pathname === to;
    return pathname.startsWith(to);
  };

  // The indicator lists form one section; its sub-navigation is shown only
  // inside the section so the sidebar stays short everywhere else.
  const isRiskIndicatorActive =
    pathname.startsWith("/indicators") &&
    !pathname.startsWith("/indicators/company-search");

  return (
    <Sidebar collapsible="offcanvas" className="border-sidebar-border/80">
      <SidebarHeader className="h-(--header-height) justify-center border-b border-sidebar-border/80 px-3 py-0">
        <SidebarMenu>
          <SidebarMenuItem>
            <SidebarMenuButton asChild className="h-9 rounded-lg px-2 py-1">
              <Link to="/">
                <BrandMark className="size-7" />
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
        {!isParticipantOnly ? (
          <>
            <SidebarGroup className="px-0 py-0">
              <SidebarGroupContent>
                <SidebarMenu className="gap-1">
                  <NavLink
                    to="/home"
                    icon={<LayoutDashboard />}
                    label={m.common_overview()}
                    active={isActive("/home")}
                  />
                  <NavLink
                    to="/suspicious-contracts"
                    icon={<Eye />}
                    label={m.common_suspicious_contracts()}
                    active={isActive("/suspicious-contracts")}
                  />
                  <NavLink
                    to="/indicators/company-search"
                    icon={<Building2 />}
                    label={m.common_company_search()}
                    active={isActive("/indicators/company-search")}
                  />
                </SidebarMenu>
              </SidebarGroupContent>
            </SidebarGroup>

            <SidebarSeparator className="my-3" />

            <SidebarGroup className="px-0 py-0">
              <SidebarGroupLabel className="h-7 px-2 text-[13px]">
                {m.nav_group_analysis()}
              </SidebarGroupLabel>
              <SidebarGroupContent>
                <SidebarMenu className="gap-1">
                  <SidebarMenuItem>
                    <SidebarMenuButton
                      asChild
                      isActive={isRiskIndicatorActive}
                      tooltip={m.common_risk_indicators()}
                      className="h-9 rounded-lg px-2.5 text-sm"
                    >
                      <Link to="/indicators">
                        <AlertTriangle />
                        <span>{m.common_risk_indicators()}</span>
                      </Link>
                    </SidebarMenuButton>
                    {isRiskIndicatorActive ? (
                      <SidebarMenuSub className="mx-0 mt-1.5 ml-[18px] gap-0.5 border-sidebar-border/80 py-1 pr-0 pl-3">
                        {indicatorNav.map((item, index) => (
                          <Fragment key={item.key}>
                            {indicatorNav[index - 1]?.group !== item.group ? (
                              <SidebarMenuSubItem className="px-2 pt-2 pb-1 text-[11px] font-medium text-sidebar-foreground/55 first:pt-0">
                                {item.group}
                              </SidebarMenuSubItem>
                            ) : null}
                            <SidebarMenuSubItem>
                              <SidebarMenuSubButton
                                asChild
                                isActive={activeIndicator?.key === item.key}
                                size="sm"
                                className="h-7 rounded-md px-2 text-[13px]"
                              >
                                <Link to={item.to} search={item.search ?? {}}>
                                  <span className="min-w-0 flex-1 truncate">
                                    {item.label}
                                  </span>
                                </Link>
                              </SidebarMenuSubButton>
                            </SidebarMenuSubItem>
                          </Fragment>
                        ))}
                      </SidebarMenuSub>
                    ) : null}
                  </SidebarMenuItem>
                  <NavLink
                    to="/visualization"
                    icon={<BarChart3 />}
                    label={m.common_visualization()}
                    active={isActive("/visualization")}
                  />
                </SidebarMenu>
              </SidebarGroupContent>
            </SidebarGroup>

            <SidebarSeparator className="my-3" />
          </>
        ) : null}

        <SidebarGroup className="px-0 py-0">
          <SidebarGroupLabel className="h-7 px-2 text-[13px]">
            {m.common_system()}
          </SidebarGroupLabel>
          <SidebarGroupContent>
            <SidebarMenu className="gap-1">
              {!isParticipantOnly ? (
                <NavLink
                  to="/unloads"
                  icon={<Download />}
                  label={m.common_unloads()}
                  active={isActive("/unloads")}
                />
              ) : null}
              {isAdmin ? (
                <NavLink
                  to="/active-tenders"
                  icon={<ClipboardList />}
                  label={m.active_tenders_title()}
                  active={isActive("/active-tenders")}
                />
              ) : null}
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
