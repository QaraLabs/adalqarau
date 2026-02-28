import { useNavigate } from "@tanstack/react-router";
import {
  BarChart3,
  HelpCircle,
  Home,
  Settings,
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

const NAV_ITEMS = [
  { label: "Главная", to: "/home", icon: Home },
  { label: "Выгрузки и отчеты", to: "/unloads", icon: Frame },
  { label: "Аккаунт", to: "/account", icon: User },
  { label: "Справка", to: "/faq", icon: HelpCircle },
] as const;

const INDICATOR_ITEMS = [
  {
    label: "Поиск компании",
    to: "/indicators/company-search",
    icon: SquareTerminal,
  },
  {
    label: "Аномальные цены",
    to: "/indicators/anomalous-prices",
    icon: SquareTerminal,
  },
  {
    label: "Интенсивность партнерства",
    to: "/indicators/partnership-intensity",
    icon: SquareTerminal,
  },
  {
    label: "Совместные участники",
    to: "/indicators/joint-bidders",
    icon: SquareTerminal,
  },
  {
    label: "Ускоренные платежи",
    to: "/indicators/accelerated-payments",
    icon: SquareTerminal,
  },
  {
    label: "Фрагментация контракта",
    to: "/indicators/contract-fragmentation",
    icon: SquareTerminal,
  },
  {
    label: "Изменение суммы контракта",
    to: "/indicators/contract-sum-increase",
    icon: SquareTerminal,
  },
  {
    label: "Минимальный демпинг",
    to: "/indicators/minimal-dumping",
    icon: SquareTerminal,
  },
  {
    label: "Супер-демпинг",
    to: "/indicators/super-dumping",
    icon: SquareTerminal,
  },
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
      <CommandInput placeholder="Поиск..." />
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
          <CommandItem
            value="Визуализация"
            onSelect={() => go("/visualization")}
          >
            <BarChart3 />
            Визуализация
          </CommandItem>
          {isAdmin && (
            <CommandItem value="Админ панель" onSelect={() => go("/admin")}>
              <Settings />
              Админ панель
            </CommandItem>
          )}
        </CommandGroup>
        <CommandGroup heading="Индикаторы">
          {INDICATOR_ITEMS.map((item) => (
            <CommandItem
              key={item.to}
              value={item.label}
              onSelect={() => go(item.to)}
            >
              <item.icon />
              {item.label}
            </CommandItem>
          ))}
        </CommandGroup>
      </CommandList>
      <div className="flex items-center justify-end border-t px-3 py-2 text-xs text-muted-foreground">
        <span>Навигация</span>
        <CommandShortcut>
          <kbd className="ml-2">Ctrl+K</kbd>
        </CommandShortcut>
      </div>
    </CommandDialog>
  );
}
