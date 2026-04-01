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
    <main className="min-h-dvh bg-[radial-gradient(circle_at_top_left,rgba(14,165,233,0.18),transparent_26%),radial-gradient(circle_at_top_right,rgba(99,102,241,0.16),transparent_24%),radial-gradient(circle_at_bottom_right,rgba(16,185,129,0.12),transparent_20%)]">
      <div className="mx-auto flex min-h-dvh w-full max-w-[96rem] flex-col px-5 py-5 sm:px-8">
        <header className="surface-glass flex items-center justify-between gap-4 rounded-xl border px-3 py-2.5 sm:px-4">
          <Link to="/" className="flex items-center gap-3 rounded-xl px-1 py-1">
            <div className="flex h-10 w-10 items-center justify-center rounded-xl bg-primary/12 text-primary shadow-[0_20px_40px_-28px_rgba(37,99,235,0.75)]">
              <ShieldAlert className="h-5 w-5" />
            </div>
            <div>
              <span className="text-lg font-semibold tracking-[-0.03em]">AdalQarau</span>
              <p className="text-sm text-muted-foreground/80">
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

         <section className="flex flex-1 items-center justify-center py-10 sm:py-12">
           <div className="w-full space-y-8">
             <div className="mx-auto max-w-3xl space-y-5 text-center">
              <span className="inline-flex rounded-full border border-border/70 bg-background/65 px-3 py-1 text-xs font-medium text-muted-foreground shadow-[inset_0_1px_0_rgba(255,255,255,0.05)] backdrop-blur-md">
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
                  <Button asChild size="lg" className="rounded-full px-5">
                    <Link to="/home">
                      Продолжить работу
                      <ArrowRight className="h-4 w-4" />
                    </Link>
                  </Button>
                ) : (
                  <Button asChild size="lg" className="rounded-full px-5">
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
                  className="rounded-full px-5"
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
                  className="surface-panel group rounded-xl border p-4 transition-all hover:-translate-y-0.5 hover:border-primary/35 hover:bg-card/90"
                >
                  <div className="mb-3.5 flex h-10 w-10 items-center justify-center rounded-xl bg-primary/12 text-primary shadow-[0_20px_40px_-30px_rgba(37,99,235,0.75)]">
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

        <footer className="surface-glass mt-6 flex flex-col gap-3 rounded-xl border px-4 py-3 text-xs text-muted-foreground sm:flex-row sm:items-center sm:justify-between">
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
