import { createFileRoute, Link } from "@tanstack/react-router";
import {
  ArrowRight,
  BarChart3,
  BadgeAlert,
  Building2,
  FileSearch,
  ShieldAlert,
} from "lucide-react";
import { PublicAnalyticsSection } from "@/components/landing/public-analytics";
import ThemeToggle from "@/components/theme-toggle";
import { Button } from "@/components/ui/button";
import { useAuth } from "@/lib/auth-context";

export const Route = createFileRoute("/")({
  component: LandingPage,
});

const quickLinks = [
  {
    title: "Визуализация",
    description: "Графики, карта рисков и связи компаний.",
    to: "/visualization",
    icon: BarChart3,
  },
  {
    title: "Индикаторы",
    description: "Ключевые риск-индикаторы по закупкам и договорам.",
    to: "/indicators/contract-sum-increase",
    icon: FileSearch,
  },
  {
    title: "Подозрительные договоры",
    description: "Превентивный контроль закупок до завершения конкурса.",
    to: "/suspicious-contracts",
    icon: BadgeAlert,
  },
  {
    title: "Поиск компаний",
    description: "Профиль компании, связи и история срабатываний.",
    to: "/indicators/company-search",
    icon: Building2,
  },
] as const;

function LandingPage() {
  const { isAuthenticated } = useAuth();
  const currentYear = new Date().getFullYear();

  return (
    <main className="min-h-dvh bg-[radial-gradient(circle_at_top_left,rgba(14,165,233,0.16),transparent_26%),radial-gradient(circle_at_bottom_right,rgba(16,185,129,0.12),transparent_20%)]">
      <div className="mx-auto flex min-h-dvh w-full max-w-[96rem] flex-col px-6 py-8 sm:px-10">
        <header className="flex items-center justify-between gap-4">
          <Link to="/" className="flex items-center gap-3">
            <div className="flex h-11 w-11 items-center justify-center rounded-2xl bg-primary/10 text-primary">
              <ShieldAlert className="h-5 w-5" />
            </div>
            <div>
              <span className="text-lg font-semibold">AdalQarau</span>
              <p className="text-sm text-muted-foreground">
                Анализ госзакупок Казахстана
              </p>
            </div>
          </Link>

          <div className="flex items-center gap-3">
            <ThemeToggle />
            <div className="hidden items-center gap-3 sm:flex">
              <Button asChild variant="ghost">
                <Link to="/faq">Справка</Link>
              </Button>
              {isAuthenticated ? (
                <Button asChild>
                  <Link to="/home">Продолжить работу</Link>
                </Button>
              ) : (
                <Button asChild>
                  <Link to="/login">Войти</Link>
                </Button>
              )}
            </div>
          </div>
        </header>

        <section className="flex flex-1 items-center justify-center py-12">
          <div className="w-full space-y-10">
            <div className="mx-auto max-w-3xl space-y-6 text-center">
              <span className="inline-flex rounded-full border bg-background/70 px-3 py-1 text-xs font-medium text-muted-foreground">
                Честный взгляд на государственные закупки
              </span>
              <h1 className="text-4xl font-semibold tracking-tight text-balance sm:text-5xl lg:text-6xl">
                Платформа для поиска рисков и анализа закупок.
              </h1>
              <p className="mx-auto max-w-2xl text-base leading-8 text-muted-foreground sm:text-lg">
                AdalQarau объединяет индикаторы коррупционных рисков,
                аналитические графики и поиск компаний в одном интерфейсе.
              </p>
              <p className="mx-auto max-w-2xl text-sm leading-7 text-muted-foreground sm:text-base">
                Исследовательский проект по открытой аналитике государственных
                закупок Казахстана.
              </p>
              <div className="flex flex-wrap items-center justify-center gap-3">
                {isAuthenticated ? (
                  <Button asChild size="lg" className="rounded-full px-6">
                    <Link to="/home">
                      Продолжить работу
                      <ArrowRight className="h-4 w-4" />
                    </Link>
                  </Button>
                ) : (
                  <Button asChild size="lg" className="rounded-full px-6">
                    <Link to="/login">
                      Перейти к входу
                      <ArrowRight className="h-4 w-4" />
                    </Link>
                  </Button>
                )}
                <Button
                  asChild
                  size="lg"
                  variant="outline"
                  className="rounded-full px-6"
                >
                  <Link to="/faq">Справка</Link>
                </Button>
              </div>
              <p className="text-sm font-medium text-muted-foreground">
                При поддержке ТОО "Astana IT University"
              </p>
            </div>

            <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-4">
              {quickLinks.map((item) => (
                <Link
                  key={item.title}
                  to={item.to}
                  className="group rounded-[1.5rem] border bg-card/85 p-5 shadow-lg shadow-sky-950/5 transition-colors hover:border-primary/35 hover:bg-card"
                >
                  <div className="mb-4 flex h-11 w-11 items-center justify-center rounded-2xl bg-primary/10 text-primary">
                    <item.icon className="h-5 w-5" />
                  </div>
                  <div className="space-y-2">
                    <div className="flex items-center justify-between gap-2">
                      <p className="font-medium">{item.title}</p>
                      <ArrowRight className="h-4 w-4 shrink-0 text-muted-foreground transition-transform group-hover:translate-x-0.5 group-hover:text-foreground" />
                    </div>
                    <p className="text-sm leading-6 text-muted-foreground">
                      {item.description}
                    </p>
                  </div>
                </Link>
              ))}
            </div>

            <PublicAnalyticsSection />
          </div>
        </section>

        <footer className="flex flex-col gap-3 border-t border-border/60 pt-6 text-xs text-muted-foreground sm:flex-row sm:items-center sm:justify-between">
          <div className="flex flex-wrap items-center gap-4">
            <a
              href="https://t.me/daca_news"
              target="_blank"
              rel="noopener noreferrer"
              className="transition-colors hover:text-foreground"
            >
              Telegram
            </a>
            <a
              href="https://t.me/daca_info_bot"
              target="_blank"
              rel="noopener noreferrer"
              className="transition-colors hover:text-foreground"
            >
              Бот
            </a>
            <span>AdalQarau 2024-{currentYear}</span>
          </div>
          <p>Если доступ не работает, обратитесь к администратору системы.</p>
        </footer>
      </div>
    </main>
  );
}
