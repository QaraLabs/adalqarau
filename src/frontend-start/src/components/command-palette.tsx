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
import { INDICATOR_NAV } from "@/lib/bindings";

const NAV_ITEMS = [
  { label: "Главная", to: "/home", icon: Home },
  { label: "Визуализация", to: "/visualization", icon: BarChart3 },
  {
    label: "Подозрительные договоры",
    to: "/suspicious-contracts",
    icon: ShieldAlert,
  },
  { label: "Выгрузки и отчеты", to: "/unloads", icon: Frame },
  { label: "Аккаунт", to: "/account", icon: User },
  { label: "Справка", to: "/faq", icon: HelpCircle },
] as const;

export function CommandPalette() {
  const [open, setOpen] = useState(false);
  const navigate = useNavigate();
  const { isAdmin } = useAuth();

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
      <CommandInput placeholder="Раздел, индикатор или страница..." />
      <CommandList>
        <CommandEmpty>Ничего не найдено</CommandEmpty>
        <CommandGroup heading="Навигация">
          {NAV_ITEMS.map((item) => (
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
            <CommandItem value="Админ панель" onSelect={() => go("/admin")}>
              <Settings />
              Админ панель
            </CommandItem>
          )}
        </CommandGroup>
        <CommandGroup heading="Индикаторы">
          <CommandItem
            value="Поиск компании"
            onSelect={() => go("/indicators/company-search")}
          >
            <SquareTerminal />
            Поиск компании
          </CommandItem>
          {INDICATOR_NAV.map((item) => (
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
        <span>Ctrl+K открывает быстрый переход по системе</span>
        <CommandShortcut>
          <kbd className="ml-2">Ctrl+K</kbd>
        </CommandShortcut>
      </div>
    </CommandDialog>
  );
}
