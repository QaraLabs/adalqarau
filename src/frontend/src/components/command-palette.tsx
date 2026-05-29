import { useNavigate } from "@tanstack/react-router";
import {
  BarChart3,
  HelpCircle,
  Home,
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
import { useT } from "@/lib/i18n";

export function CommandPalette() {
  const [open, setOpen] = useState(false);
  const navigate = useNavigate();
  const { isAdmin } = useAuth();
  const t = useT();
  const indicatorNav = useIndicatorNav();

  const navItems = [
    { label: t("common.home"), to: "/home", icon: Home },
    { label: t("common.visualization"), to: "/visualization", icon: BarChart3 },
    {
      label: t("common.suspiciousContracts"),
      to: "/suspicious-contracts",
      icon: ShieldAlert,
    },
    { label: t("common.unloads"), to: "/unloads", icon: Frame },
    { label: t("common.account"), to: "/account", icon: User },
    { label: t("common.help"), to: "/faq", icon: HelpCircle },
  ] as const;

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

  function go(to: string) {
    setOpen(false);
    void navigate({ to });
  }

  return (
    <CommandDialog open={open} onOpenChange={setOpen}>
      <CommandInput placeholder={t("common.quickJumpPlaceholder")} />
      <CommandList>
        <CommandEmpty>{t("common.noResults")}</CommandEmpty>
        <CommandGroup heading={t("common.navigation")}>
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
            <CommandItem
              value={t("common.admin")}
              onSelect={() => go("/admin")}
            >
              <Settings />
              {t("common.admin")}
            </CommandItem>
          )}
        </CommandGroup>
        <CommandGroup heading={t("common.indicators")}>
          <CommandItem
            value={t("common.companySearch")}
            onSelect={() => go("/indicators/company-search")}
          >
            <SquareTerminal />
            {t("common.companySearch")}
          </CommandItem>
          {indicatorNav.map((item) => (
            <CommandItem
              key={item.to}
              value={item.label}
              onSelect={() => go(item.to)}
            >
              <SquareTerminal />
              {item.label}
            </CommandItem>
          ))}
        </CommandGroup>
      </CommandList>
      <div className="flex items-center justify-between border-t bg-muted/30 px-3 py-2 text-xs text-muted-foreground">
        <span>{t("common.ctrlKHelp")}</span>
        <CommandShortcut>
          <kbd className="ml-2">Ctrl+K</kbd>
        </CommandShortcut>
      </div>
    </CommandDialog>
  );
}
