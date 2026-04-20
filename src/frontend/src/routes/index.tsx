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
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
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

const summary = [
  {
    label: "Публичные данные",
    value: "2016-2019",
    description: "Исторический срез без авторизации.",
  },
  {
    label: "После входа",
    value: "4 раздела",
    description: "Индикаторы, графы, выгрузки и расследования.",
  },
  {
    label: "Режим",
    value: "Live",
    description: "Единый интерфейс для ежедневной аналитики.",
  },
] as const;

function LandingPage() {
  const { isAuthenticated } = useAuth();
  const currentYear = new Date().getFullYear();

  return (
    <main className="min-h-dvh bg-background">
      <div className="mx-auto flex min-h-dvh w-full max-w-[88rem] flex-col px-4 py-4 sm:px-6 lg:px-8">
        <header className="surface-glass flex items-center justify-between gap-4 rounded-xl px-4 py-3 sm:px-5">
          <Link to="/" className="flex items-center gap-3">
            <div className="flex size-10 items-center justify-center rounded-full bg-primary text-primary-foreground">
              <ShieldAlert />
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

        <section className="flex flex-1 items-center py-12 sm:py-14">
          <div className="flex w-full flex-col gap-12">
            <div className="grid gap-8 lg:grid-cols-[minmax(0,1.08fr)_minmax(360px,0.92fr)] lg:items-start">
              <div className="flex flex-col gap-8">
                <Badge
                  variant="outline"
                  className="w-fit rounded-full px-3 py-1 text-[11px] tracking-[0.16em] uppercase"
                >
                  Честный взгляд на закупки
                </Badge>
                <div className="flex max-w-4xl flex-col gap-5">
                  <h1 className="font-display text-4xl font-semibold tracking-tight text-balance sm:text-5xl lg:text-6xl">
                    Аналитика рисков в государственных закупках без
                    перегруженного интерфейса.
                  </h1>
                  <p className="max-w-2xl text-base leading-8 text-muted-foreground sm:text-lg">
                    На главной доступны исторические данные 2016-2019. После
                    входа открываются рабочие разделы аналитика: индикаторы,
                    поиск компаний, визуализация и расследование контрактов.
                  </p>
                </div>
                <div className="flex flex-wrap items-center gap-3">
                  {isAuthenticated ? (
                    <Button asChild size="lg">
                      <Link to="/home">
                        Продолжить работу
                        <ArrowRight data-icon="inline-end" />
                      </Link>
                    </Button>
                  ) : (
                    <Button asChild size="lg">
                      <Link to="/login">
                        Перейти к входу
                        <ArrowRight data-icon="inline-end" />
                      </Link>
                    </Button>
                  )}
                  <Button asChild size="lg" variant="outline">
                    <Link to="/faq">Справка</Link>
                  </Button>
                </div>
                <div className="grid gap-4 border-t border-border pt-6 sm:grid-cols-3">
                  {summary.map((item) => (
                    <div key={item.label} className="flex flex-col gap-1">
                      <p className="text-sm text-muted-foreground">
                        {item.label}
                      </p>
                      <p className="text-2xl font-semibold tracking-tight">
                        {item.value}
                      </p>
                      <p className="text-sm leading-6 text-muted-foreground">
                        {item.description}
                      </p>
                    </div>
                  ))}
                </div>
              </div>

              <Card className="min-h-full rounded-xl">
                <CardHeader className="gap-2">
                  <div className="flex flex-col gap-2">
                    <CardTitle className="text-2xl">
                      Рабочие разделы после входа
                    </CardTitle>
                    <CardDescription>
                      Основные инструменты собраны в одном кабинете без лишних
                      переходов и дублирующих экранов.
                    </CardDescription>
                  </div>
                </CardHeader>
                <CardContent className="flex flex-col gap-4">
                  {quickLinks.map((item) => (
                    <Link
                      key={item.title}
                      to={item.to}
                      className="flex items-start justify-between gap-4 rounded-[1.25rem] border border-border bg-background/55 px-4 py-4 transition-colors hover:bg-accent"
                    >
                      <div className="flex items-start gap-3">
                        <div className="flex size-10 items-center justify-center rounded-xl bg-secondary text-foreground">
                          <item.icon />
                        </div>
                        <div className="flex flex-col gap-1">
                          <p className="font-medium">{item.title}</p>
                          <p className="text-sm leading-6 text-muted-foreground">
                            {item.description}
                          </p>
                        </div>
                      </div>
                      <ArrowRight className="mt-1 text-muted-foreground" />
                    </Link>
                  ))}
                  <div className="rounded-[1.25rem] border border-border bg-secondary px-4 py-4">
                    <p className="text-sm font-medium">
                      Публичные данные доступны сразу
                    </p>
                    <p className="mt-2 text-sm leading-6 text-muted-foreground">
                      Открытая историческая аналитика 2016-2019 остаётся
                      доступной без регистрации. Рабочие инструменты и свежие
                      годы доступны после входа.
                    </p>
                  </div>
                </CardContent>
              </Card>
            </div>

            <div className="rounded-xl border border-border bg-card p-4 sm:p-6">
              <PublicAnalyticsSection />
            </div>
          </div>
        </section>

        <footer className="mt-6 flex flex-col gap-2 border-t border-border py-5 text-xs text-muted-foreground sm:flex-row sm:items-center sm:justify-between">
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
          <p>При поддержке ТОО &ldquo;Astana IT University&rdquo;</p>
        </footer>
      </div>
    </main>
  );
}
