import { Link, useRouterState } from "@tanstack/react-router";
import {
  AlertTriangle,
  BarChart3,
  Download,
  Eye,
  HelpCircle,
  Home,
  Search,
  Settings,
  ShieldAlert,
  Users,
} from "lucide-react";
import { ScrollArea } from "@/components/ui/scroll-area";
import { useAuth } from "@/lib/auth-context";
import { cn } from "@/lib/utils";

const INDICATOR_ITEMS = [
  { label: "Изменение суммы", to: "/indicators/contract-sum-increase" },
  { label: "Дробление", to: "/indicators/contract-fragmentation" },
  { label: "Супер-демпинг", to: "/indicators/super-dumping" },
  { label: "Мин. демпинг", to: "/indicators/minimal-dumping" },
  { label: "Уск. платежи", to: "/indicators/accelerated-payments" },
  { label: "Аном. цены", to: "/indicators/anomalous-prices" },
  { label: "Партнёрство", to: "/indicators/partnership-intensity" },
  { label: "Совм. участники", to: "/indicators/joint-bidders" },
];

export function AppSidebar() {
  const { isAdmin } = useAuth();
  const pathname = useRouterState({ select: (s) => s.location.pathname });

  const isActive = (to: string, exact = false) => {
    if (exact) return pathname === to;
    return pathname.startsWith(to);
  };

  return (
    <aside className="fixed inset-y-0 left-0 z-30 flex w-60 flex-col border-r bg-sidebar">
      {/* Logo */}
      <div className="flex h-14 items-center gap-2 border-b px-4">
        <ShieldAlert className="h-5 w-5 text-sidebar-primary" />
        <div>
          <p className="text-sm leading-none font-semibold">Адал Қарау</p>
          <p className="text-[10px] text-muted-foreground">Госзакупки КЗ</p>
        </div>
      </div>

      <ScrollArea className="flex-1">
        <nav className="flex flex-col gap-0.5 p-2">
          {/* Home */}
          <NavLink
            to="/home"
            icon={<Home className="h-4 w-4" />}
            label="Главная"
            active={isActive("/home", true)}
          />

          {/* Indicators group - always open */}
          <div>
            <div
              className={cn(
                "flex w-full items-center gap-2 rounded-md px-3 py-2 text-sm font-medium",
                isActive("/indicators") && "text-sidebar-accent-foreground",
              )}
            >
              <AlertTriangle className="h-4 w-4 shrink-0" />
              <span className="flex-1 text-left">Индикаторы</span>
            </div>
            <div className="mt-0.5 ml-4 flex flex-col gap-0.5 border-l pl-3">
              {INDICATOR_ITEMS.map((item) => (
                <Link
                  key={item.to}
                  to={item.to}
                  className={cn(
                    "rounded-md px-2 py-1.5 text-xs transition-colors hover:bg-sidebar-accent hover:text-sidebar-accent-foreground",
                    pathname === item.to
                      ? "bg-sidebar-accent font-medium text-sidebar-accent-foreground"
                      : "text-muted-foreground",
                  )}
                >
                  {item.label}
                </Link>
              ))}
            </div>
          </div>

          <NavLink
            to="/indicators/company-search"
            icon={<Search className="h-4 w-4" />}
            label="Поиск компании"
            active={isActive("/indicators/company-search")}
          />

          <NavLink
            to="/suspicious-contracts"
            icon={<Eye className="h-4 w-4" />}
            label="Подозрительные"
            active={isActive("/suspicious-contracts")}
          />
          <NavLink
            to="/unloads"
            icon={<Download className="h-4 w-4" />}
            label="Выгрузки"
            active={isActive("/unloads")}
          />
          <NavLink
            to="/visualization"
            icon={<BarChart3 className="h-4 w-4" />}
            label="Аналитика"
            active={isActive("/visualization")}
          />

          <div className="my-1.5 border-t" />

          <NavLink
            to="/faq"
            icon={<HelpCircle className="h-4 w-4" />}
            label="Помощь"
            active={isActive("/faq")}
          />

          {isAdmin && (
            <NavLink
              to="/admin"
              icon={<Users className="h-4 w-4" />}
              label="Администрация"
              active={isActive("/admin")}
            />
          )}

          <NavLink
            to="/account"
            icon={<Settings className="h-4 w-4" />}
            label="Аккаунт"
            active={isActive("/account")}
          />
        </nav>
      </ScrollArea>
    </aside>
  );
}

function NavLink({
  to,
  icon,
  label,
  active,
  adminOnly,
  isAdmin,
}: {
  to: string;
  icon: React.ReactNode;
  label: string;
  active: boolean;
  adminOnly?: boolean;
  isAdmin?: boolean;
}) {
  if (adminOnly && !isAdmin) return null;
  return (
    <Link
      to={to}
      className={cn(
        "flex items-center gap-2 rounded-md px-3 py-2 text-sm font-medium transition-colors hover:bg-sidebar-accent hover:text-sidebar-accent-foreground",
        active
          ? "bg-sidebar-accent text-sidebar-accent-foreground"
          : "text-muted-foreground",
      )}
    >
      {icon}
      {label}
    </Link>
  );
}
