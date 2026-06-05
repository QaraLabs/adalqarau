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
import { LanguageSwitcher } from "@/components/language-switcher";
import ThemeToggle from "@/components/theme-toggle";
import { Button } from "@/components/ui/button";
import { useAuth } from "@/lib/auth-context";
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
    <main className="min-h-dvh bg-background text-foreground">
      <div className="bg-[linear-gradient(180deg,color-mix(in_oklch,var(--background)_96%,var(--chart-2)),var(--background)_72%)]">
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

          <section className="flex min-h-[calc(100dvh-73px)] flex-col justify-center gap-8 py-12 sm:py-16">
            <div className="max-w-4xl space-y-5">
              <h1 className="font-display text-4xl leading-[1.06] font-semibold tracking-tight text-balance sm:text-5xl lg:text-6xl">
                {m.landing_hero_title()}
              </h1>
              <p className="max-w-2xl text-base leading-8 text-muted-foreground sm:text-lg lg:text-xl lg:leading-9">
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
          </section>
        </div>
      </div>

      <div className="bg-muted/28">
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

      <div className="bg-background">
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
