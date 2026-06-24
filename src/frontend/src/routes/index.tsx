import { createFileRoute, Link } from "@tanstack/react-router";
import {
  ArrowRight,
  BarChart3,
  BadgeAlert,
  Building2,
  FileSearch,
  Globe2,
  ShieldCheck,
} from "lucide-react";
import { PublicAnalyticsSection } from "@/components/landing/public-analytics";
import { LanguageSwitcher } from "@/components/language-switcher";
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
import { Separator } from "@/components/ui/separator";
import { usePublicMarketStats } from "@/lib/api/visualization";
import { currentSessionQueryOptions } from "@/lib/api/auth";
import { useAuth } from "@/lib/auth-context";
import logoUrl from "@/logo.svg";
import { m } from "@/paraglide/messages.js";
import { getLocale } from "@/paraglide/runtime.js";

export const Route = createFileRoute("/")({
  beforeLoad: async ({ context }) => {
    await context.queryClient.ensureQueryData({
      ...currentSessionQueryOptions(),
      revalidateIfStale: true,
    });
  },
  component: LandingPage,
});

function LandingPage() {
  const { isAuthenticated, isViewer } = useAuth();
  const locale = getLocale();
  const currentYear = new Date().getFullYear();
  const { data: marketStats } = usePublicMarketStats();
  const authenticatedEntryPoint = isViewer ? "/visualization" : "/home";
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
  const heroStats = [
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
  const publicStats = [
    {
      label: m.landing_analytics_contracts(),
      value: formatLandingStat(marketStats?.totalContracts, locale),
      description: m.landing_analytics_period(),
    },
    {
      label: m.landing_analytics_customers(),
      value: formatLandingStat(marketStats?.totalCustomers, locale),
      description: m.landing_analytics_period(),
    },
    {
      label: m.landing_analytics_suppliers(),
      value: formatLandingStat(marketStats?.totalSuppliers, locale),
      description: m.landing_analytics_period(),
    },
  ] as const;

  return (
    <main className="min-h-dvh overflow-x-clip bg-background text-foreground">
      <div className="bg-background">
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
                  <Link to={authenticatedEntryPoint}>
                    {m.common_continue_work()}
                  </Link>
                </Button>
              ) : (
                <Button asChild size="sm">
                  <Link to="/login">{m.common_sign_in()}</Link>
                </Button>
              )}
            </div>
          </header>

          <section className="py-10 sm:py-14 lg:py-16">
            <div className="grid gap-10 lg:grid-cols-[minmax(0,0.95fr)_minmax(360px,0.55fr)] lg:items-end">
              <div className="max-w-3xl min-w-0">
                <Badge variant="secondary" className="mb-5">
                  {m.landing_badge()}
                </Badge>
                <h1 className="font-display text-4xl leading-[1.06] font-semibold tracking-tight text-balance sm:text-5xl lg:text-6xl">
                  {m.landing_hero_title()}
                </h1>
                <p className="mt-5 max-w-2xl text-base leading-8 text-muted-foreground sm:text-lg">
                  {m.landing_hero_description()}
                </p>

                <div className="mt-7 flex flex-wrap items-center gap-3">
                  {isAuthenticated ? (
                    <Button asChild size="lg">
                      <Link to={authenticatedEntryPoint}>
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
                    <a href="#public-dashboard">{m.landing_public_data()}</a>
                  </Button>
                </div>
              </div>

              <Card size="sm" className="lg:mb-1">
                <CardHeader>
                  <div className="flex items-center gap-2 text-sm font-medium">
                    <ShieldCheck className="size-4 text-muted-foreground" />
                    {m.landing_public_available_title()}
                  </div>
                  <CardDescription className="leading-6">
                    {m.landing_public_available_description()}
                  </CardDescription>
                </CardHeader>
                <CardContent>
                  <div className="grid gap-0 sm:grid-cols-3 lg:grid-cols-1">
                    {heroStats.map((item, index) => (
                      <div key={item.label}>
                        {index > 0 ? (
                          <Separator className="my-4 sm:hidden lg:block" />
                        ) : null}
                        <div className="min-w-0 sm:px-4 sm:first:pl-0 sm:last:pr-0 lg:px-0">
                          <p className="text-sm text-muted-foreground">
                            {item.label}
                          </p>
                          <p className="mt-1 text-2xl font-semibold tracking-tight">
                            {item.value}
                          </p>
                          <p className="mt-1 text-sm leading-5 text-muted-foreground">
                            {item.description}
                          </p>
                        </div>
                      </div>
                    ))}
                  </div>
                </CardContent>
              </Card>
            </div>
          </section>
        </div>
      </div>

      <div className="bg-muted/20">
        <section className="container mx-auto px-4 py-14 sm:px-6 sm:py-18 lg:px-8 lg:py-20">
          <div className="mx-auto flex max-w-3xl flex-col items-center gap-3 text-center">
            <p className="text-sm font-semibold text-muted-foreground">
              {m.landing_sections_title()}
            </p>
            <h2 className="text-3xl leading-tight font-semibold tracking-tight sm:text-4xl">
              {m.landing_sections_description()}
            </h2>
          </div>

          <div className="mt-10 grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
            {quickLinks.map((item) => (
              <Card key={item.title} size="sm">
                <CardHeader>
                  <div className="flex items-start justify-between gap-4">
                    <div className="flex size-10 items-center justify-center rounded-lg bg-secondary text-foreground">
                      <item.icon className="size-5" />
                    </div>
                    <Button asChild variant="ghost" size="icon-sm">
                      <Link to={item.to} aria-label={item.title}>
                        <ArrowRight />
                      </Link>
                    </Button>
                  </div>
                  <CardTitle>{item.title}</CardTitle>
                  <CardDescription className="leading-6">
                    {item.description}
                  </CardDescription>
                </CardHeader>
                <CardContent className="mt-auto">
                  <Button asChild variant="outline" size="sm">
                    <Link to={item.to}>
                      {item.title}
                      <ArrowRight data-icon="inline-end" />
                    </Link>
                  </Button>
                </CardContent>
              </Card>
            ))}
          </div>
        </section>
      </div>

      <div className="bg-background">
        <section className="mx-auto max-w-7xl px-4 py-10 sm:px-6 sm:py-12 lg:px-8">
          <div className="grid w-full gap-10 lg:grid-cols-[0.8fr_1.2fr] lg:items-center">
            <div className="max-w-xl">
              <Badge variant="outline" className="mb-4">
                <Globe2 data-icon="inline-start" />
                {m.landing_analytics_open_data_badge()}
              </Badge>
              <h2 className="text-3xl leading-tight font-semibold tracking-tight sm:text-4xl">
                {m.landing_analytics_public_title()}
              </h2>
              <p className="mt-4 text-base leading-7 text-muted-foreground">
                {m.landing_analytics_public_description()}
              </p>
            </div>

            <div className="grid gap-3 sm:grid-cols-3">
              {publicStats.map((item) => (
                <Card key={item.label}>
                  <CardContent>
                    <p className="text-sm font-medium text-muted-foreground">
                      {item.label}
                    </p>
                    <p className="mt-2 text-3xl font-semibold tracking-tight tabular-nums">
                      {item.value}
                    </p>
                    <p className="text-sm text-muted-foreground">
                      {item.description}
                    </p>
                  </CardContent>
                </Card>
              ))}
            </div>
          </div>
        </section>
      </div>

      <div className="bg-background">
        <section id="public-dashboard" className="w-full">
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

function formatLandingStat(
  value: bigint | number | string | undefined,
  locale: string,
) {
  if (value == null) {
    return "—";
  }

  const numericValue = Number(value);
  return new Intl.NumberFormat(locale, {
    notation: numericValue >= 10000 ? "compact" : "standard",
    maximumFractionDigits: numericValue >= 10000 ? 1 : 0,
  }).format(numericValue);
}
