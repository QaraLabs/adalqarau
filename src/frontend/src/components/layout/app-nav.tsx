import { Link, useRouter, useRouterState } from "@tanstack/react-router";
import {
  Download,
  HelpCircle,
  LogOut,
  Search,
  User,
  Users,
} from "lucide-react";
import { BrandMark } from "@/components/brand-mark";
import { LanguageSwitcher } from "@/components/language-switcher";
import { Avatar, AvatarFallback } from "@/components/ui/avatar";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { Kbd } from "@/components/ui/kbd";
import { useAuth } from "@/lib/auth-context";
import { appVersion } from "@/lib/build-info";
import { useModifierShortcutLabel } from "@/lib/hooks/use-shortcut-label";
import { getUserDisplayName, getUserInitials } from "@/lib/user-display";
import { cn } from "@/lib/utils";
import { m } from "@/paraglide/messages.js";
import ThemeToggle from "../theme-toggle";

type Section = {
  to: string;
  label: string;
  /** Path prefixes that belong to the section. */
  matches: readonly string[];
};

function getSections(): Section[] {
  return [
    { to: "/home", label: m.common_overview(), matches: ["/home"] },
    {
      to: "/organizations",
      label: m.common_company_search(),
      matches: ["/organizations"],
    },
    {
      to: "/statistics",
      label: m.common_visualization(),
      matches: ["/statistics"],
    },
    {
      to: "/indicators",
      label: m.common_risk_indicators(),
      matches: ["/indicators"],
    },
    {
      to: "/suspicious-contracts",
      label: m.common_suspicious_contracts(),
      matches: ["/suspicious-contracts"],
    },
  ];
}

/**
 * A section tab: plain text with the current section underlined on the
 * header's bottom border. The focus ring is inset because the scrollable
 * row would clip an outer one.
 */
const NAV_TAB_CLASS =
  "relative flex h-10 shrink-0 items-center gap-1.5 text-sm font-medium whitespace-nowrap text-muted-foreground transition-colors after:absolute after:inset-x-0 after:bottom-0 after:h-0.5 after:bg-foreground after:opacity-0 hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:outline-none focus-visible:ring-inset aria-[current=page]:text-foreground aria-[current=page]:after:opacity-100";

function isSectionActive(section: Section, pathname: string) {
  return section.matches.some((prefix) => pathname.startsWith(prefix));
}

/**
 * Application header: brand, search and account on the first row, and the
 * main sections as tabs on the second. Pages get the full width below it;
 * a section with many pages (indicators) adds its own local navigation.
 */
export function AppNav() {
  const { isAdmin, isParticipantOnly } = useAuth();
  const pathname = useRouterState({
    select: (state) => state.location.pathname,
  });
  const sections = isParticipantOnly ? [] : getSections();

  return (
    <header className="sticky top-0 z-30 border-b bg-background">
      <div className="flex h-14 items-center gap-3 px-4 lg:px-6">
        <Link
          to={isParticipantOnly ? "/account" : "/home"}
          className="flex shrink-0 items-center gap-2 rounded-md focus-visible:ring-3 focus-visible:ring-ring/30 focus-visible:outline-none"
        >
          <BrandMark className="size-7" />
          <span className="hidden flex-col leading-tight sm:flex">
            <span className="text-base font-bold">AdalQarau</span>
            <span className="text-[11px] text-muted-foreground">
              {appVersion}
            </span>
          </span>
        </Link>
        <div className="ml-auto flex min-w-0 items-center gap-2">
          {isParticipantOnly ? null : <SearchButton />}
          <ThemeToggle />
          <LanguageSwitcher />
          <AccountMenu
            isAdmin={isAdmin}
            isParticipantOnly={isParticipantOnly}
          />
        </div>
      </div>
      {sections.length > 0 ? (
        <nav
          aria-label={m.common_navigation()}
          className="flex items-stretch gap-6 overflow-x-auto px-4 lg:px-6"
        >
          {sections.map((section) => (
            <Link
              key={section.to}
              to={section.to}
              aria-current={
                isSectionActive(section, pathname) ? "page" : undefined
              }
              className={NAV_TAB_CLASS}
            >
              {section.label}
            </Link>
          ))}
          <Link
            to="/unloads"
            aria-current={pathname.startsWith("/unloads") ? "page" : undefined}
            className={cn(NAV_TAB_CLASS, "ml-auto")}
          >
            <Download className="size-4" />
            {m.common_unloads()}
          </Link>
        </nav>
      ) : null}
    </header>
  );
}

function SearchButton() {
  const shortcut = useModifierShortcutLabel("K");
  return (
    <Button
      type="button"
      variant="outline"
      onClick={() =>
        document.dispatchEvent(
          new KeyboardEvent("keydown", {
            key: "k",
            ctrlKey: true,
            bubbles: true,
          }),
        )
      }
      aria-label={m.nav_search()}
      className="md:w-72 md:justify-start xl:w-96"
    >
      <Search data-icon="inline-start" />
      <span className="hidden truncate text-muted-foreground md:inline">
        {m.nav_search()}
      </span>
      <Kbd className="ml-auto hidden md:inline-flex">{shortcut}</Kbd>
    </Button>
  );
}

function AccountMenu({
  isAdmin,
  isParticipantOnly,
}: {
  isAdmin: boolean;
  isParticipantOnly: boolean;
}) {
  const { user, logout } = useAuth();
  const router = useRouter();
  const displayName = getUserDisplayName(user);
  const initials = getUserInitials(user);

  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <Button
          variant="ghost"
          size="icon"
          aria-label={m.common_account_settings()}
        >
          <Avatar>
            <AvatarFallback>{initials || "U"}</AvatarFallback>
          </Avatar>
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end" className="w-60">
        <DropdownMenuLabel className="truncate">
          {displayName}
        </DropdownMenuLabel>
        <DropdownMenuSeparator />
        <DropdownMenuGroup>
          <DropdownMenuItem asChild>
            <Link to="/account">
              <User />
              {m.common_account()}
            </Link>
          </DropdownMenuItem>
          <DropdownMenuItem asChild>
            <Link to="/faq">
              <HelpCircle />
              {m.common_help()}
            </Link>
          </DropdownMenuItem>
          {!isParticipantOnly ? (
            <DropdownMenuItem asChild>
              <Link to="/unloads">
                <Download />
                {m.common_unloads()}
              </Link>
            </DropdownMenuItem>
          ) : null}
        </DropdownMenuGroup>
        {isAdmin ? (
          <>
            <DropdownMenuSeparator />
            <DropdownMenuGroup>
              <DropdownMenuItem asChild>
                <Link to="/admin">
                  <Users />
                  {m.common_admin()}
                </Link>
              </DropdownMenuItem>
            </DropdownMenuGroup>
          </>
        ) : null}
        <DropdownMenuSeparator />
        <DropdownMenuItem
          onSelect={() => {
            logout();
            void router
              .invalidate()
              .then(() => router.navigate({ to: "/login" }));
          }}
        >
          <LogOut />
          {m.common_logout()}
        </DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
