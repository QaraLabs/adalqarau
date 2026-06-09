import { createFileRoute, Link } from "@tanstack/react-router";
import {
  ArrowRight,
  BarChart3,
  BadgeAlert,
  Building2,
  FileSearch,
  Network,
  Search,
} from "lucide-react";
import { PublicAnalyticsSection } from "@/components/landing/public-analytics";
import { LanguageSwitcher } from "@/components/language-switcher";
import ThemeToggle from "@/components/theme-toggle";
import { Button } from "@/components/ui/button";
import { useAuth } from "@/lib/auth-context";
import logoUrl from "@/logo.svg";
import { m } from "@/paraglide/messages.js";

export const Route = createFileRoute("/")({
  component: LandingPage,
});

function LandingPage() {
  const { isAuthenticated } = useAuth();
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
  return (
    <main className="min-h-dvh overflow-x-hidden bg-background text-foreground">
      <div className="bg-muted/35 dark:bg-card">
        <div className="container mx-auto flex flex-col px-4 sm:px-6 lg:px-8">
          <header className="flex items-center justify-between gap-4 py-4">
            <Link to="/" className="flex min-w-0 items-center gap-3">
              <div className="flex size-10 shrink-0 items-center justify-center">
                <img src={logoUrl} alt="" className="size-9" />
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

          <section className="grid gap-10 py-14 sm:py-20 lg:grid-cols-[0.9fr_1fr] lg:items-center lg:py-28">
            <div className="max-w-2xl min-w-0 space-y-7">
              <div className="space-y-5">
                <p className="text-sm font-medium text-muted-foreground">
                  {m.landing_badge()}
                </p>
                <h1 className="font-display text-4xl leading-[1.06] font-semibold tracking-tight text-balance sm:text-5xl lg:text-6xl">
                  {m.landing_hero_title()}
                </h1>
                <p className="max-w-2xl text-base leading-8 text-muted-foreground sm:text-lg lg:leading-8">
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
            </div>

            <div className="min-w-0 lg:ml-auto lg:w-full lg:max-w-[760px]">
              <ProductPreview />
            </div>
          </section>
        </div>
      </div>

      <div className="bg-background">
        <section className="container mx-auto px-4 py-14 sm:px-6 sm:py-20 lg:px-8">
          <div className="grid gap-8 lg:grid-cols-[0.75fr_1.25fr] lg:items-start">
            <div className="max-w-xl space-y-3">
              <p className="text-sm font-semibold text-muted-foreground">
                {m.landing_sections_title()}
              </p>
              <h2 className="text-3xl leading-tight font-semibold tracking-tight sm:text-4xl">
                {m.landing_sections_description()}
              </h2>
            </div>
            <div className="grid gap-3 sm:grid-cols-2">
              {quickLinks.map((item) => (
                <Link
                  key={item.title}
                  to={item.to}
                  className="group min-h-40 rounded-lg border border-border/70 bg-background/70 p-5 transition-colors hover:bg-background"
                >
                  <div className="flex items-start justify-between gap-4">
                    <div className="flex size-10 items-center justify-center rounded-md bg-secondary text-foreground">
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
      </div>

      <div className="bg-muted/35 dark:bg-card">
        <section className="container mx-auto px-4 py-14 sm:px-6 sm:py-20 lg:px-8">
          <PublicAnalyticsSection />
        </section>
      </div>

      <div className="container mx-auto px-4 sm:px-6 lg:px-8">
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

function ProductPreview() {
  const metrics = [
    { label: m.landing_analytics_contracts(), value: "1.8M" },
    { label: m.landing_analytics_customers(), value: "42K" },
    { label: m.landing_analytics_suppliers(), value: "96K" },
  ];

  return (
    <div className="rounded-lg border border-border bg-background shadow-sm">
      <div className="flex items-center justify-between gap-3 border-b border-border px-4 py-3">
        <div className="flex min-w-0 items-center gap-2">
          <div className="flex size-8 shrink-0 items-center justify-center rounded-md bg-primary text-primary-foreground">
            <BarChart3 className="size-4" />
          </div>
          <div className="min-w-0">
            <p className="truncate text-sm font-semibold">
              {m.common_visualization()}
            </p>
            <p className="truncate text-xs text-muted-foreground">
              {m.landing_analytics_period()}
            </p>
          </div>
        </div>
        <div className="hidden items-center gap-2 text-xs text-muted-foreground sm:flex">
          <Search className="size-4" />
          {m.common_company_search()}
        </div>
      </div>

      <div className="grid gap-0 md:grid-cols-[0.38fr_0.62fr]">
        <div className="space-y-3 p-4">
          <div className="grid gap-2">
            {metrics.map((metric) => (
              <div
                key={metric.label}
                className="flex items-center justify-between gap-3 rounded-lg border border-border px-3 py-2.5"
              >
                <p className="min-w-0 truncate text-xs text-muted-foreground">
                  {metric.label}
                </p>
                <p className="shrink-0 text-sm font-semibold tabular-nums">
                  {metric.value}
                </p>
              </div>
            ))}
          </div>

          <div className="h-48 rounded-lg border border-border p-4">
            <div className="flex h-full items-end gap-2">
              {[44, 61, 53, 78, 58, 86, 69, 92].map((height, index) => (
                <div
                  key={`${height}-${index}`}
                  className="min-w-0 flex-1 rounded-t-sm bg-primary/80"
                  style={{ height: `${height}%` }}
                />
              ))}
            </div>
          </div>
        </div>

        <div className="border-t border-border p-4 md:border-t-0 md:border-l">
          <div className="flex items-center gap-2">
            <Network className="size-4 text-muted-foreground" />
            <p className="text-sm font-medium">
              {m.landing_analytics_risk_by_year_title()}
            </p>
          </div>
          <div className="mt-4 space-y-3">
            {[
              m.landing_quick_indicators_description(),
              m.landing_quick_company_description(),
              m.landing_quick_suspicious_description(),
            ].map((label, index) => (
              <div key={label} className="space-y-2">
                <div className="flex items-center justify-between gap-3 text-xs">
                  <span className="min-w-0 truncate text-muted-foreground">
                    {label}
                  </span>
                  <span className="shrink-0 font-medium tabular-nums">
                    {[82, 64, 47][index]}%
                  </span>
                </div>
                <div className="h-2 rounded-full bg-muted">
                  <div
                    className="h-full rounded-full bg-foreground"
                    style={{ width: `${[82, 64, 47][index]}%` }}
                  />
                </div>
              </div>
            ))}
          </div>
        </div>
      </div>
    </div>
  );
}
