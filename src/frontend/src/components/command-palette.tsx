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
import { useAuth } from "@/lib/auth-context";
import { useIndicatorNav } from "@/lib/bindings";
import { useModifierShortcutLabel } from "@/lib/hooks/use-shortcut-label";
import { m } from "@/paraglide/messages.js";

export function CommandPalette() {
  const [open, setOpen] = useState(false);
  const navigate = useNavigate();
  const { isAdmin, isParticipantOnly } = useAuth();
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
      to: "/indicators/company-search",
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

  return (
    <CommandDialog open={open} onOpenChange={setOpen}>
      <CommandInput placeholder={m.common_quick_jump_placeholder()} />
      <CommandList>
        <CommandEmpty>{m.common_no_results()}</CommandEmpty>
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
