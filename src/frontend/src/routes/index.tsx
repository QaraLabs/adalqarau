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
    <main className="min-h-dvh bg-background">
      <div className="mx-auto flex min-h-dvh w-full max-w-[96rem] flex-col px-5 py-5 sm:px-8">
        <header className="flex items-center justify-between gap-4 rounded-md border border-border bg-card px-3 py-2.5 sm:px-4">
          <Link to="/" className="flex items-center gap-3">
            <div className="flex h-9 w-9 items-center justify-center rounded-sm bg-primary/12 text-primary">
              <ShieldAlert className="h-4.5 w-4.5" />
            </div>
            <div>
              <span className="text-base font-semibold tracking-tight">
                AdalQarau
              </span>
              <p className="text-xs text-muted-foreground">
                Анализ госзакупок Казахстана
              </p>
            </div>
          </Link>

          <div className="flex items-center gap-3">
            <ThemeToggle />
            <div className="hidden items-center gap-2 sm:flex">
              <Button asChild variant="ghost" size="sm">
                <Link to="/faq">Справка</Link>
              </Button>
              {isAuthenticated ? (
                <Button asChild size="sm">
                  <Link to="/home">Продолжить работу</Link>
                </Button>
              ) : (
                <Button asChild size="sm">
                  <Link to="/login">Войти</Link>
                </Button>
              )}
            </div>
          </div>
        </header>

        <section className="flex flex-1 items-center justify-center py-16 sm:py-20">
          <div className="w-full space-y-10">
            <div className="mx-auto max-w-3xl space-y-6 text-center">
              <span className="inline-flex rounded-sm border border-border px-3 py-1 text-xs text-muted-foreground">
                Честный взгляд на государственные закупки
              </span>
              <h1 className="font-display text-4xl leading-tight font-bold tracking-tight text-balance sm:text-5xl lg:text-6xl">
                Платформа для поиска рисков и анализа закупок.
              </h1>
              <p className="mx-auto max-w-xl text-base leading-7 text-muted-foreground">
                AdalQarau объединяет индикаторы коррупционных рисков,
                аналитические графики и поиск компаний в одном интерфейсе для
                аналитиков государственных закупок Казахстана.
              </p>
              <div className="flex flex-wrap items-center justify-center gap-3">
                {isAuthenticated ? (
                  <Button asChild size="lg">
                    <Link to="/home">
                      Продолжить работу
                      <ArrowRight className="h-4 w-4" />
                    </Link>
                  </Button>
                ) : (
                  <Button asChild size="lg">
                    <Link to="/login">
                      Перейти к входу
                      <ArrowRight className="h-4 w-4" />
                    </Link>
                  </Button>
                )}
                <Button asChild size="lg" variant="outline">
                  <Link to="/faq">Справка</Link>
                </Button>
              </div>
              <p className="text-xs text-muted-foreground/60">
                При поддержке ТОО &ldquo;Astana IT University&rdquo;
              </p>
            </div>

            <div className="grid gap-px border border-border bg-border md:grid-cols-2 xl:grid-cols-4">
              {quickLinks.map((item) => (
                <Link
                  key={item.title}
                  to={item.to}
                  className="group flex flex-col gap-4 bg-card p-5 transition-colors hover:bg-accent"
                >
                  <item.icon className="h-5 w-5 text-primary" />
                  <div className="space-y-1.5">
                    <div className="flex items-center justify-between gap-2">
                      <p className="text-sm font-medium">{item.title}</p>
                      <ArrowRight className="h-3.5 w-3.5 shrink-0 text-muted-foreground transition-transform group-hover:translate-x-0.5 group-hover:text-foreground" />
                    </div>
                    <p className="text-xs leading-5 text-muted-foreground">
                      {item.description}
                    </p>
                  </div>
                </Link>
              ))}
            </div>

            <PublicAnalyticsSection />
          </div>
        </section>

        <footer className="mt-4 flex flex-col gap-2 border-t border-border py-4 text-xs text-muted-foreground sm:flex-row sm:items-center sm:justify-between">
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
            <span>AdalQarau 2024–{currentYear}</span>
          </div>
          <p>Если доступ не работает, обратитесь к администратору системы.</p>
        </footer>
      </div>
    </main>
  );
}
