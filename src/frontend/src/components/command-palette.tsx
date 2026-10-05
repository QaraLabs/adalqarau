import { useNavigate } from "@tanstack/react-router";
import {
  AlertTriangle,
  BarChart3,
  Building2,
  ClipboardList,
  HelpCircle,
  LayoutDashboard,
  Settings,
  ShieldAlert,
  SquareTerminal,
  User,
  Frame,
} from "lucide-react";
import { useEffect, useState } from "react";
import {
  CommandDialog,
  CommandEmpty,
  CommandGroup,
  CommandInput,
  CommandItem,
  CommandList,
  CommandShortcut,
} from "@/components/ui/command";
import { useSearchCompanies } from "@/lib/api/company-indicators";
import { useAuth } from "@/lib/auth-context";
import { useIndicatorNav } from "@/lib/bindings";
import { useDebouncedValue } from "@/lib/hooks/use-debounced-value";
import { useModifierShortcutLabel } from "@/lib/hooks/use-shortcut-label";
import { localizedName } from "@/lib/localized-domain";
import { m } from "@/paraglide/messages.js";
import { getLocale } from "@/paraglide/runtime.js";

export function CommandPalette() {
  const { isAdmin, isParticipantOnly } = useAuth();
  const locale = getLocale();
  const [open, setOpen] = useState(false);
  const [query, setQuery] = useState("");
  const companyQuery = useDebouncedValue(query.trim(), 250);
  const companySearch = useSearchCompanies(
    { query: companyQuery },
    open && !isParticipantOnly && companyQuery.length >= 2,
  );
  const companies = (companySearch.data?.companies ?? []).slice(0, 6);
  const typedBin = /^\d{12}$/.test(companyQuery) ? companyQuery : undefined;
  const navigate = useNavigate();
  const indicatorNav = useIndicatorNav();
  const shortcut = useModifierShortcutLabel("K");

  const analystNavItems = [
    { label: m.common_overview(), to: "/home", icon: LayoutDashboard },
    {
      label: m.common_suspicious_contracts(),
      to: "/suspicious-contracts",
      icon: ShieldAlert,
    },
    {
      label: m.common_company_search(),
      to: "/organizations",
      icon: Building2,
    },
    {
      label: m.common_risk_indicators(),
      to: "/indicators",
      icon: AlertTriangle,
    },
    { label: m.common_visualization(), to: "/visualization", icon: BarChart3 },
    { label: m.common_unloads(), to: "/unloads", icon: Frame },
    { label: m.common_account(), to: "/account", icon: User },
    { label: m.common_help(), to: "/faq", icon: HelpCircle },
  ] as const;
  const navItems = isParticipantOnly
    ? ([
        { label: m.common_account(), to: "/account", icon: User },
        { label: m.common_help(), to: "/faq", icon: HelpCircle },
      ] as const)
    : [
        ...(isAdmin
          ? [
              {
                label: m.active_tenders_title(),
                to: "/active-tenders",
                icon: ClipboardList,
              } as const,
            ]
          : []),
        ...analystNavItems,
      ];

  useEffect(() => {
    function handleKeydown(e: KeyboardEvent) {
      if ((e.metaKey || e.ctrlKey) && e.key === "k") {
        e.preventDefault();
        setOpen((v) => !v);
      }
    }
    document.addEventListener("keydown", handleKeydown);
    return () => document.removeEventListener("keydown", handleKeydown);
  }, []);

  function go(to: string, search: Record<string, string> = {}) {
    setOpen(false);
    void navigate({ to, search });
  }

  function openCompany(bin: string) {
    setOpen(false);
    void navigate({ to: "/organizations/$bin", params: { bin } });
  }

  return (
    <CommandDialog
      open={open}
      onOpenChange={(next) => {
        setOpen(next);
        if (!next) setQuery("");
      }}
    >
      <CommandInput
        placeholder={m.common_quick_jump_placeholder()}
        value={query}
        onValueChange={setQuery}
      />
      <CommandList>
        {companies.length === 0 && !typedBin ? (
          <CommandEmpty>{m.common_no_results()}</CommandEmpty>
        ) : null}
        {/* Organizations come from the server search, so they skip the
            palette's local text filter. */}
        {companies.length > 0 || typedBin ? (
          <CommandGroup heading={m.common_company_search()} forceMount>
            {companies.map((item) => {
              const bin = item.company?.bin ?? "";
              return (
                <CommandItem
                  key={bin}
                  value={`organization-${bin}`}
                  forceMount
                  onSelect={() => openCompany(bin)}
                >
                  <Building2 />
                  <span className="min-w-0 flex-1 truncate">
                    {localizedName(item.company, locale) || bin}
                  </span>
                  <span className="font-mono text-xs text-muted-foreground">
                    {bin}
                  </span>
                </CommandItem>
              );
            })}
            {typedBin &&
            !companies.some((item) => item.company?.bin === typedBin) ? (
              <CommandItem
                value={`organization-${typedBin}`}
                forceMount
                onSelect={() => openCompany(typedBin)}
              >
                <Building2 />
                <span className="font-mono">{typedBin}</span>
              </CommandItem>
            ) : null}
          </CommandGroup>
        ) : null}
        <CommandGroup heading={m.common_navigation()}>
          {navItems.map((item) => (
            <CommandItem
              key={item.to}
              value={item.label}
              onSelect={() => go(item.to)}
            >
              <item.icon />
              {item.label}
            </CommandItem>
          ))}
          {isAdmin && (
            <CommandItem value={m.common_admin()} onSelect={() => go("/admin")}>
              <Settings />
              {m.common_admin()}
            </CommandItem>
          )}
        </CommandGroup>
        {!isParticipantOnly ? (
          <CommandGroup heading={m.common_indicators()}>
            {indicatorNav.map((item) => (
              <CommandItem
                key={item.key}
                value={item.label}
                onSelect={() => go(item.to, item.search)}
              >
                <SquareTerminal />
                <span className="min-w-0 flex-1 truncate">{item.label}</span>
              </CommandItem>
            ))}
          </CommandGroup>
        ) : null}
      </CommandList>
      <div className="flex items-center justify-between border-t bg-muted/30 px-3 py-2 text-xs text-muted-foreground">
        <span>{m.common_ctrl_khelp({ shortcut })}</span>
        <CommandShortcut>
          <kbd className="ml-2">{shortcut}</kbd>
        </CommandShortcut>
      </div>
    </CommandDialog>
  );
}
