import type { ReactNode } from "react";
import { createFileRoute, Link } from "@tanstack/react-router";
import { ArrowRight, ArrowUpRight, Check, MessagesSquare } from "lucide-react";
import { useState } from "react";
import { BrandLockup } from "@/components/brand-mark";
import { DitheredMap } from "@/components/dithered-map";
import { LanguageSwitcher } from "@/components/language-switcher";
import ThemeToggle from "@/components/theme-toggle";
import {
  Accordion,
  AccordionContent,
  AccordionItem,
  AccordionTrigger,
} from "@/components/ui/accordion";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import {
  Item,
  ItemActions,
  ItemContent,
  ItemDescription,
  ItemMedia,
  ItemTitle,
} from "@/components/ui/item";
import { currentSessionQueryOptions } from "@/lib/api/auth";
import { useAuth } from "@/lib/auth-context";
import { appVersion } from "@/lib/build-info";
import { cn } from "@/lib/utils";
import { m } from "@/paraglide/messages.js";
import {
  HeroCluster,
  OrganizationPreview,
  PreviewFrame,
  QueuePreview,
  ScorePreview,
} from "./-landing/previews";

export const Route = createFileRoute("/")({
  beforeLoad: async ({ context }) => {
    await context.queryClient.ensureQueryData({
      ...currentSessionQueryOptions(),
      revalidateIfStale: true,
    });
  },
  component: LandingPage,
});

const TELEGRAM_BOT_URL = "https://t.me/daca_info_bot";
const TELEGRAM_NEWS_URL = "https://t.me/daca_news";
const TELEGRAM_SUPPORT_URL = "https://t.me/daca_news_chat";
const WORKSPACE_PATH = "/home";

type Entry = { to: typeof WORKSPACE_PATH | "/login"; label: string };

function LandingPage() {
  const { isAuthenticated } = useAuth();
  const entry: Entry = isAuthenticated
    ? { to: WORKSPACE_PATH, label: m.common_continue_work() }
    : { to: "/login", label: m.landing_hero_action() };

  return (
    <div className="min-h-dvh overflow-x-clip bg-background text-foreground">
      <LandingHeader isAuthenticated={isAuthenticated} />
      <main>
        <Hero entry={entry} />
        <Features />
        <Principles />
        <Faq />
        <ClosingCta entry={entry} />
      </main>
      <LandingFooter />
    </div>
  );
}

/** The 1024px page column. */
function Container({
  className,
  children,
}: {
  className?: string;
  children: ReactNode;
}) {
  return (
    <div className={cn("mx-auto w-full max-w-5xl px-6", className)}>
      {children}
    </div>
  );
}

function LandingHeader({ isAuthenticated }: { isAuthenticated: boolean }) {
  return (
    <header className="sticky top-0 z-30 bg-background">
      <Container className="flex h-20 items-center gap-6">
        <Link
          to="/"
          className="rounded-md focus-visible:ring-3 focus-visible:ring-ring/30 focus-visible:outline-none"
        >
          <BrandLockup />
        </Link>
        <nav className="hidden items-center md:flex">
          <Button asChild variant="ghost">
            <a href="#features">{m.landing_nav_features()}</a>
          </Button>
          <Button asChild variant="ghost">
            <a href="#faq">{m.landing_nav_faq()}</a>
          </Button>
          <Button asChild variant="ghost">
            <Link to="/faq">{m.footer_faq()}</Link>
          </Button>
        </nav>
        <div className="ms-auto flex items-center gap-2">
          <ThemeToggle />
          <LanguageSwitcher />
          <Button asChild>
            <Link to={isAuthenticated ? WORKSPACE_PATH : "/login"}>
              {isAuthenticated ? m.common_continue_work() : m.common_sign_in()}
            </Link>
          </Button>
        </div>
      </Container>
    </header>
  );
}

/** A centred headline between two clusters of product fragments. */
function Hero({ entry }: { entry: Entry }) {
  return (
    <section className="relative py-20 sm:py-28">
      <div className="absolute top-1/2 right-[calc(50%+21rem)] hidden -translate-y-1/2 xl:block">
        <HeroCluster side="start" />
      </div>
      <div className="absolute top-1/2 left-[calc(50%+21rem)] hidden -translate-y-1/2 xl:block">
        <HeroCluster side="end" />
      </div>
      <Container className="flex flex-col items-center gap-6 text-center">
        <h1 className="max-w-2xl type-headline-display text-balance">
          {m.landing_hero_title()}
        </h1>
        <p className="max-w-lg text-base font-medium text-pretty text-muted-foreground">
          {m.landing_hero_description()}
        </p>
        <div className="flex flex-wrap items-center justify-center gap-3">
          <Button asChild size="xl">
            <Link to={entry.to}>
              {entry.label}
              <ArrowRight data-icon="inline-end" />
            </Link>
          </Button>
          <Button asChild size="xl" variant="secondary">
            <a href="#features">{m.landing_hero_secondary_action()}</a>
          </Button>
        </div>
        <p className="text-sm text-muted-foreground">
          {m.landing_access_note()}
        </p>
      </Container>
    </section>
  );
}

/** One data hue per feature, used for the eyebrow mark and its ticks only. */
const FEATURE_HUES = ["text-chart-3", "text-chart-2", "text-chart-1"] as const;

function Features() {
  const features = [
    {
      eyebrow: m.landing_feature_queue_eyebrow(),
      title: m.landing_feature_queue_title(),
      description: m.landing_feature_queue_description(),
      ticks: [
        m.landing_feature_queue_tick_sorted(),
        m.landing_feature_queue_tick_levels(),
        m.landing_feature_queue_tick_factor(),
      ],
      preview: <QueuePreview />,
    },
    {
      eyebrow: m.landing_feature_score_eyebrow(),
      title: m.landing_feature_score_title(),
      description: m.landing_feature_score_description(),
      ticks: [
        m.landing_feature_score_tick_contribution(),
        m.landing_feature_score_tick_thresholds(),
        m.landing_feature_score_tick_decisive(),
      ],
      preview: <ScorePreview />,
    },
    {
      eyebrow: m.landing_feature_org_eyebrow(),
      title: m.landing_feature_org_title(),
      description: m.landing_feature_org_description(),
      ticks: [
        m.landing_feature_org_tick_search(),
        m.landing_feature_org_tick_signals(),
        m.landing_feature_org_tick_trend(),
      ],
      preview: <OrganizationPreview />,
    },
  ];

  return (
    <section id="features" className="scroll-mt-20">
      <Container>
        <div className="flex flex-col items-center gap-4 py-12 text-center sm:py-16">
          <h2 className="max-w-2xl type-headline-lg text-balance">
            {m.landing_features_title()}
          </h2>
          <p className="max-w-xl text-lg text-pretty text-muted-foreground">
            {m.landing_features_description()}
          </p>
        </div>
        {features.map((feature, index) => (
          <div
            key={feature.title}
            className="grid items-center gap-10 py-12 sm:py-16 lg:grid-cols-2 lg:gap-16"
          >
            <div
              className={cn(
                "flex flex-col gap-5",
                index % 2 === 1 && "lg:order-last",
              )}
            >
              <p className="flex items-center gap-2 type-label-md">
                <span
                  className={cn(
                    "size-2 rounded-full bg-current",
                    FEATURE_HUES[index],
                  )}
                />
                {feature.eyebrow}
              </p>
              <h3 className="type-headline-lg text-balance">{feature.title}</h3>
              <p className="max-w-md text-lg text-pretty text-muted-foreground">
                {feature.description}
              </p>
              <ul className="flex flex-col gap-3 text-base font-medium">
                {feature.ticks.map((tick) => (
                  <li key={tick} className="flex items-center gap-4">
                    <Check
                      aria-hidden="true"
                      className={cn("size-5 shrink-0", FEATURE_HUES[index])}
                    />
                    {tick}
                  </li>
                ))}
              </ul>
            </div>
            <PreviewFrame>{feature.preview}</PreviewFrame>
          </div>
        ))}
      </Container>
    </section>
  );
}

function Principles() {
  const principles = [
    {
      title: m.landing_principle_data_title(),
      description: m.landing_principle_data_description(),
    },
    {
      title: m.landing_principle_rules_title(),
      description: m.landing_principle_rules_description(),
    },
    {
      title: m.landing_principle_review_title(),
      description: m.landing_principle_review_description(),
    },
  ];

  return (
    <section>
      <Container>
        <div className="flex flex-col gap-12 py-20 sm:py-24">
          <h2 className="max-w-2xl type-headline-lg text-balance">
            {m.landing_principles_title()}
          </h2>
          <ul className="grid gap-6 md:grid-cols-3">
            {principles.map((principle) => (
              <li key={principle.title}>
                <Card className="h-full">
                  <CardHeader>
                    <CardTitle>{principle.title}</CardTitle>
                    <CardDescription>{principle.description}</CardDescription>
                  </CardHeader>
                </Card>
              </li>
            ))}
          </ul>
        </div>
      </Container>
    </section>
  );
}

/**
 * Centred heading, the questions in two independent columns so opening one
 * does not push the other, and a closing row with the two ways to get help.
 */
function Faq() {
  const columns = [
    [
      {
        question: m.landing_faq_what_question(),
        answer: m.landing_faq_what_answer(),
      },
      {
        question: m.landing_faq_score_question(),
        answer: m.landing_faq_score_answer(),
      },
      {
        question: m.landing_faq_signal_question(),
        answer: m.landing_faq_signal_answer(),
      },
    ],
    [
      {
        question: m.landing_faq_source_question(),
        answer: m.landing_faq_source_answer(),
      },
      {
        question: m.landing_faq_access_question(),
        answer: m.landing_faq_access_answer(),
      },
      {
        question: m.landing_faq_export_question(),
        answer: m.landing_faq_export_answer(),
      },
    ],
  ];

  return (
    <section id="faq" className="scroll-mt-20">
      <Container>
        <div className="flex flex-col gap-12 py-20 sm:py-24">
          <div className="flex flex-col items-center gap-4 text-center">
            <h2 className="max-w-2xl type-headline-lg text-balance">
              {m.landing_faq_title()}
            </h2>
            <p className="max-w-xl text-lg text-pretty text-muted-foreground">
              {m.landing_faq_description()}
            </p>
          </div>
          <div className="grid gap-x-16 md:grid-cols-2">
            {columns.map((items, index) => (
              <Accordion
                key={index}
                type="multiple"
                defaultValue={index === 0 ? [items[0].question] : []}
              >
                {items.map((item) => (
                  <AccordionItem key={item.question} value={item.question}>
                    <AccordionTrigger>{item.question}</AccordionTrigger>
                    <AccordionContent className="text-base text-muted-foreground">
                      {item.answer}
                    </AccordionContent>
                  </AccordionItem>
                ))}
              </Accordion>
            ))}
          </div>
          <Item variant="muted" className="bg-card">
            <ItemMedia variant="icon">
              <MessagesSquare />
            </ItemMedia>
            <ItemContent>
              <ItemTitle>{m.landing_faq_more_title()}</ItemTitle>
              <ItemDescription>
                {m.landing_faq_more_description()}
              </ItemDescription>
            </ItemContent>
            <ItemActions>
              <Button asChild variant="ghost">
                <Link to="/faq">{m.footer_faq()}</Link>
              </Button>
              <Button asChild variant="outline">
                <a
                  href={TELEGRAM_SUPPORT_URL}
                  target="_blank"
                  rel="noopener noreferrer"
                >
                  {m.faq_support_chat()}
                  <ArrowUpRight data-icon="inline-end" />
                </a>
              </Button>
            </ItemActions>
          </Item>
        </div>
      </Container>
    </section>
  );
}

/** Full-bleed beige band: headline and action left, the map right. */
function ClosingCta({ entry }: { entry: Entry }) {
  return (
    <section className="bg-card">
      <Container className="grid items-center gap-10 py-20 sm:py-24 lg:grid-cols-2 lg:gap-16">
        <div className="flex flex-col items-start gap-5">
          <h2 className="type-headline-lg text-balance">
            {m.landing_cta_title()}
          </h2>
          <p className="text-lg text-muted-foreground">
            {m.landing_access_note()}
          </p>
          <Button asChild size="xl">
            <Link to={entry.to}>
              {entry.to === WORKSPACE_PATH
                ? entry.label
                : m.landing_cta_action()}
              <ArrowRight data-icon="inline-end" />
            </Link>
          </Button>
        </div>
        <DitheredMap className="aspect-[1000/549] w-full text-foreground" />
      </Container>
    </section>
  );
}

function FooterLinks({
  title,
  children,
}: {
  title: string;
  children: ReactNode;
}) {
  return (
    <div className="flex flex-col gap-4 text-xs">
      <p className="font-medium">{title}</p>
      <ul className="flex flex-col gap-3 text-muted-foreground [&_a:hover]:text-foreground">
        {children}
      </ul>
    </div>
  );
}

function LandingFooter() {
  const [currentYear] = useState(() => new Date().getFullYear());

  return (
    <footer>
      <Container>
        <div className="grid gap-10 py-14 sm:grid-cols-[minmax(0,2fr)_minmax(0,1fr)_minmax(0,1fr)]">
          <div className="flex flex-col items-start gap-4">
            <Link
              to="/"
              className="rounded-md focus-visible:ring-3 focus-visible:ring-ring/30 focus-visible:outline-none"
            >
              <BrandLockup />
            </Link>
            <p className="max-w-xs text-xs leading-5 text-muted-foreground">
              {m.app_short_description()}
              <br />
              {m.landing_supported_by()}
            </p>
          </div>
          <FooterLinks title={m.footer_product()}>
            <li>
              <a href="#features">{m.landing_nav_features()}</a>
            </li>
            <li>
              <Link to="/faq">{m.footer_faq()}</Link>
            </li>
            <li>
              <Link to="/login">{m.common_sign_in()}</Link>
            </li>
          </FooterLinks>
          <FooterLinks title={m.footer_contact()}>
            <li>
              <a
                href={TELEGRAM_BOT_URL}
                target="_blank"
                rel="noopener noreferrer"
              >
                {m.footer_telegram_bot()}
              </a>
            </li>
            <li>
              <a
                href={TELEGRAM_NEWS_URL}
                target="_blank"
                rel="noopener noreferrer"
              >
                {m.footer_news()}
              </a>
            </li>
          </FooterLinks>
        </div>
        <div className="flex flex-wrap justify-between gap-2 border-t py-6 text-xs text-muted-foreground">
          <span>{m.footer_rights({ year: currentYear })}</span>
          <span>{m.footer_version({ version: appVersion })}</span>
        </div>
      </Container>
    </footer>
  );
}
