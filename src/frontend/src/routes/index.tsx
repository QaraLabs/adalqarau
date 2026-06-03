import { createFileRoute, Link } from "@tanstack/react-router";
import {
  ArrowRight,
  BarChart3,
  BadgeAlert,
  Building2,
  CircleDot,
  FileSearch,
  LockKeyhole,
  Map,
  ShieldAlert,
  Sparkles,
} from "lucide-react";
import { PublicAnalyticsSection } from "@/components/landing/public-analytics";
import { LanguageSwitcher } from "@/components/language-switcher";
import ThemeToggle from "@/components/theme-toggle";
import { Button } from "@/components/ui/button";
import { useAuth } from "@/lib/auth-context";
import type { Locale } from "@/lib/locale";
import { m } from "@/paraglide/messages.js";
import { getLocale } from "@/paraglide/runtime.js";

export const Route = createFileRoute("/")({
  component: LandingPage,
});

const evidenceRows = [
  {
    label: "BIN 050140004111",
    metric: "73",
    signal: "contract sum increase",
    tone: "bg-red-500",
  },
  {
    label: "BIN 090740019382",
    metric: "41",
    signal: "partnership intensity",
    tone: "bg-amber-500",
  },
  {
    label: "BIN 160540031249",
    metric: "28",
    signal: "accelerated payments",
    tone: "bg-cyan-500",
  },
] as const;

const riskBars = [64, 43, 78, 35, 92, 58, 49, 71] as const;

const previewCopy: Record<
  Locale,
  {
    title: string;
    riskScore: string;
    contracts: string;
    regions: string;
    signalQueue: string;
    signalQueueDescription: string;
    points: string;
    signals: [string, string, string];
  }
> = {
  ru: {
    title: "Пульт риск-анализа",
    riskScore: "оценка риска",
    contracts: "договоры",
    regions: "регионы",
    signalQueue: "Очередь сигналов",
    signalQueueDescription: "индикаторы для проверки аналитиком",
    points: "пт",
    signals: [
      "изменение суммы контракта",
      "интенсивность партнёрства",
      "ускоренные платежи",
    ],
  },
  en: {
    title: "Procurement risk desk",
    riskScore: "risk score",
    contracts: "contracts",
    regions: "regions",
    signalQueue: "Signal queue",
    signalQueueDescription: "ranked indicators for analyst review",
    points: "pts",
    signals: [
      "contract sum increase",
      "partnership intensity",
      "accelerated payments",
    ],
  },
  kk: {
    title: "Тәуекел талдау пульті",
    riskScore: "тәуекел бағасы",
    contracts: "шарттар",
    regions: "өңірлер",
    signalQueue: "Сигналдар кезегі",
    signalQueueDescription: "талдаушы тексеретін индикаторлар",
    points: "ұпай",
    signals: [
      "шарт сомасының өзгеруі",
      "серіктестік қарқындылығы",
      "жеделдетілген төлемдер",
    ],
  },
};

function LandingPage() {
  const { isAuthenticated } = useAuth();
  const locale = getLocale();
  const preview = previewCopy[locale];
  const currentYear = new Date().getFullYear();
  const quickLinks = [
    {
      title: m.common_visualization(),
      description: m.landing_quick_visualization_description(),
      to: "/visualization",
      icon: BarChart3,
    },
    {
      title: m.common_indicators(),
      description: m.landing_quick_indicators_description(),
      to: "/indicators/contract-sum-increase",
      icon: FileSearch,
    },
    {
      title: m.common_suspicious_contracts(),
      description: m.landing_quick_suspicious_description(),
      to: "/suspicious-contracts",
      icon: BadgeAlert,
    },
    {
      title: m.common_company_search(),
      description: m.landing_quick_company_description(),
      to: "/indicators/company-search",
      icon: Building2,
    },
  ] as const;
  const summary = [
    {
      label: m.landing_public_data(),
      value: m.landing_public_data_value(),
      description: m.landing_public_data_description(),
    },
    {
      label: m.landing_after_login(),
      value: m.landing_after_login_value(),
      description: m.landing_after_login_description(),
    },
    {
      label: m.landing_mode(),
      value: m.landing_mode_value(),
      description: m.landing_mode_description(),
    },
  ] as const;

  return (
    <main className="min-h-dvh bg-background text-foreground">
      <div className="container mx-auto flex flex-col px-4 sm:px-6 lg:px-8">
        <header className="flex items-center justify-between gap-4 py-4">
          <Link to="/" className="flex min-w-0 items-center gap-3">
            <div className="flex size-10 shrink-0 items-center justify-center rounded-lg bg-foreground text-background">
              <ShieldAlert className="size-5" />
            </div>
            <div className="min-w-0">
              <span className="block truncate text-base font-semibold tracking-tight">
                AdalQarau
              </span>
              <p className="hidden truncate text-xs text-muted-foreground sm:block">
                {m.app_short_description()}
              </p>
            </div>
          </Link>

          <div className="flex items-center gap-2 sm:gap-3">
            <ThemeToggle />
            <LanguageSwitcher />
            <Button
              asChild
              variant="ghost"
              size="sm"
              className="hidden sm:flex"
            >
              <Link to="/faq">{m.common_help()}</Link>
            </Button>
            {isAuthenticated ? (
              <Button asChild size="sm">
                <Link to="/home">{m.common_continue_work()}</Link>
              </Button>
            ) : (
              <Button asChild size="sm">
                <Link to="/login">{m.common_sign_in()}</Link>
              </Button>
            )}
          </div>
        </header>

        <section className="grid min-h-[calc(100dvh-73px)] gap-10 py-10 sm:py-14 lg:grid-cols-[minmax(0,0.95fr)_minmax(420px,1.05fr)] lg:items-center lg:gap-12">
          <div className="flex flex-col gap-8">
            <p className="text-sm font-medium text-muted-foreground">
              {m.landing_badge()}
            </p>

            <div className="max-w-4xl space-y-5">
              <h1 className="font-display text-4xl leading-[1.06] font-semibold tracking-tight text-balance sm:text-5xl lg:text-6xl">
                {m.landing_hero_title()}
              </h1>
              <p className="max-w-2xl text-base leading-8 text-muted-foreground sm:text-lg">
                {m.landing_hero_description()}
              </p>
            </div>

            <div className="flex flex-wrap items-center gap-3">
              {isAuthenticated ? (
                <Button asChild size="lg">
                  <Link to="/home">
                    {m.common_continue_work()}
                    <ArrowRight data-icon="inline-end" />
                  </Link>
                </Button>
              ) : (
                <Button asChild size="lg">
                  <Link to="/login">
                    {m.common_go_to_login()}
                    <ArrowRight data-icon="inline-end" />
                  </Link>
                </Button>
              )}
              <Button asChild size="lg" variant="outline">
                <Link to="/faq">{m.common_help()}</Link>
              </Button>
            </div>

            <div className="grid gap-0 sm:grid-cols-3">
              {summary.map((item) => (
                <div
                  key={item.label}
                  className="border-border py-5 sm:border-r sm:px-5 sm:first:pl-0 sm:last:border-r-0"
                >
                  <p className="text-sm font-medium text-muted-foreground">
                    {item.label}
                  </p>
                  <p className="mt-2 text-3xl font-semibold tracking-tight">
                    {item.value}
                  </p>
                  <p className="mt-2 text-sm leading-6 text-muted-foreground">
                    {item.description}
                  </p>
                </div>
              ))}
            </div>
          </div>

          <div className="overflow-hidden border border-border bg-background">
            <div className="flex items-center justify-between border-b border-border px-4 py-3">
              <div className="flex items-center gap-2">
                <CircleDot className="size-4 text-red-500" />
                <span className="text-sm font-semibold">{preview.title}</span>
              </div>
              <span className="text-xs text-muted-foreground">2016-2019</span>
            </div>

            <div className="grid gap-0 md:grid-cols-[0.88fr_1.12fr]">
              <div className="border-border p-5 md:border-r">
                <div className="mb-5 flex items-start justify-between gap-4">
                  <div>
                    <p className="text-xs font-medium tracking-[0.14em] text-muted-foreground uppercase">
                      {preview.riskScore}
                    </p>
                    <p className="mt-2 text-5xl font-semibold tracking-tight">
                      86
                    </p>
                  </div>
                  <Sparkles className="size-5 text-chart-4" />
                </div>
                <div className="flex h-44 items-end gap-2 border-b border-l border-border px-2 pb-2">
                  {riskBars.map((height, index) => (
                    <div
                      key={`${height}-${index}`}
                      className="w-full rounded-t-sm bg-foreground"
                      style={{
                        height: `${height}%`,
                        opacity: 0.22 + index * 0.07,
                      }}
                    />
                  ))}
                </div>
                <div className="mt-5 grid grid-cols-2 gap-3 text-sm">
                  <div className="border border-border p-3">
                    <p className="text-muted-foreground">{preview.contracts}</p>
                    <p className="mt-1 text-lg font-semibold">24.8k</p>
                  </div>
                  <div className="border border-border p-3">
                    <p className="text-muted-foreground">{preview.regions}</p>
                    <p className="mt-1 text-lg font-semibold">20</p>
                  </div>
                </div>
              </div>

              <div className="flex flex-col">
                <div className="border-b border-border p-5">
                  <div className="flex items-center justify-between gap-4">
                    <div>
                      <p className="text-sm font-semibold">
                        {preview.signalQueue}
                      </p>
                      <p className="text-xs text-muted-foreground">
                        {preview.signalQueueDescription}
                      </p>
                    </div>
                    <Map className="size-4 text-muted-foreground" />
                  </div>
                </div>
                <div className="divide-y divide-border">
                  {evidenceRows.map((row, index) => (
                    <div
                      key={row.label}
                      className="grid grid-cols-[1fr_auto] items-center gap-4 px-5 py-4"
                    >
                      <div className="min-w-0">
                        <div className="flex items-center gap-2">
                          <span className={`size-2 rounded-full ${row.tone}`} />
                          <p className="truncate text-sm font-medium">
                            {row.label}
                          </p>
                        </div>
                        <p className="mt-1 truncate text-xs text-muted-foreground">
                          {preview.signals[index] ?? row.signal}
                        </p>
                      </div>
                      <div className="text-right">
                        <p className="text-xl font-semibold">{row.metric}</p>
                        <p className="text-[11px] text-muted-foreground">
                          {preview.points}
                        </p>
                      </div>
                    </div>
                  ))}
                </div>
                <div className="mt-auto border-t border-border p-5">
                  <div className="flex items-start gap-3">
                    <LockKeyhole className="mt-0.5 size-4 shrink-0 text-muted-foreground" />
                    <p className="text-sm leading-6 text-muted-foreground">
                      {m.landing_public_available_description()}
                    </p>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </section>

        <section className="border-t border-border py-12 sm:py-16">
          <div className="grid gap-8 lg:grid-cols-[0.75fr_1.25fr] lg:items-start">
            <div className="max-w-xl space-y-3">
              <p className="text-sm font-medium text-muted-foreground">
                {m.landing_sections_title()}
              </p>
              <h2 className="text-3xl font-semibold tracking-tight sm:text-4xl">
                {m.landing_sections_description()}
              </h2>
            </div>
            <div className="grid gap-3 sm:grid-cols-2">
              {quickLinks.map((item) => (
                <Link
                  key={item.title}
                  to={item.to}
                  className="group min-h-40 border border-border p-5 transition-colors hover:bg-accent"
                >
                  <div className="flex items-start justify-between gap-4">
                    <div className="flex size-10 items-center justify-center bg-secondary text-foreground">
                      <item.icon className="size-5" />
                    </div>
                    <ArrowRight className="size-4 text-muted-foreground transition-transform group-hover:translate-x-1" />
                  </div>
                  <p className="mt-5 font-semibold">{item.title}</p>
                  <p className="mt-2 text-sm leading-6 text-muted-foreground">
                    {item.description}
                  </p>
                </Link>
              ))}
            </div>
          </div>
        </section>

        <section className="border-t border-border py-12 sm:py-16">
          <PublicAnalyticsSection />
        </section>

        <footer className="flex flex-col gap-3 border-t border-border py-6 text-xs text-muted-foreground sm:flex-row sm:items-center sm:justify-between">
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
              {m.common_bot()}
            </a>
            <span>AdalQarau 2024-{currentYear}</span>
          </div>
          <p>{m.landing_supported_by()}</p>
        </footer>
      </div>
    </main>
  );
}
