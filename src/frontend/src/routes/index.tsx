import type { ReactNode } from "react";
import { createFileRoute, Link } from "@tanstack/react-router";
import { ArrowRight } from "lucide-react";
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
import { currentSessionQueryOptions } from "@/lib/api/auth";
import { useAuth } from "@/lib/auth-context";
import { appVersion } from "@/lib/build-info";
import { m } from "@/paraglide/messages.js";
import {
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
const WORKSPACE_PATH = "/visualization";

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

function Container({ children }: { children: ReactNode }) {
  return (
    <div className="mx-auto w-full max-w-6xl px-4 sm:px-6 lg:px-8">
      {children}
    </div>
  );
}

function LandingHeader({ isAuthenticated }: { isAuthenticated: boolean }) {
  return (
    <header>
      <Container>
        <div className="flex h-16 items-center gap-8">
          <Link
            to="/"
            className="rounded-md focus-visible:ring-3 focus-visible:ring-ring/30 focus-visible:outline-none"
          >
            <BrandLockup />
          </Link>
          <nav className="hidden items-center gap-6 text-sm text-muted-foreground md:flex">
            <a href="#features" className="hover:text-foreground">
              {m.landing_nav_features()}
            </a>
            <a href="#faq" className="hover:text-foreground">
              {m.landing_nav_faq()}
            </a>
            <Link to="/faq" className="hover:text-foreground">
              {m.footer_faq()}
            </Link>
          </nav>
          <div className="ms-auto flex items-center gap-2">
            <ThemeToggle />
            <LanguageSwitcher />
            <Button asChild>
              <Link to={isAuthenticated ? WORKSPACE_PATH : "/login"}>
                {isAuthenticated
                  ? m.common_continue_work()
                  : m.common_sign_in()}
              </Link>
            </Button>
          </div>
        </div>
      </Container>
    </header>
  );
}

function Hero({ entry }: { entry: Entry }) {
  return (
    <section className="pt-16 pb-20 sm:pt-24">
      <Container>
        <div className="grid items-center gap-12 lg:grid-cols-[minmax(0,1fr)_minmax(0,1fr)]">
          <div>
            <h1 className="text-4xl leading-[1.08] font-semibold tracking-[-0.035em] text-balance sm:text-5xl lg:text-[3.5rem]">
              {m.landing_hero_title()}
            </h1>
            <p className="mt-6 max-w-xl text-lg leading-8 text-pretty text-muted-foreground">
              {m.landing_hero_description()}
            </p>
            <div className="mt-8 flex flex-wrap items-center gap-3">
              <Button asChild size="lg">
                <Link to={entry.to}>
                  {entry.label}
                  <ArrowRight data-icon="inline-end" />
                </Link>
              </Button>
              <Button asChild size="lg" variant="ghost">
                <a href="#features">{m.landing_hero_secondary_action()}</a>
              </Button>
            </div>
            <p className="mt-6 text-sm text-muted-foreground">
              {m.landing_access_note()}
            </p>
          </div>
          <DitheredMap className="aspect-[1000/549] w-full text-foreground" />
        </div>

        <figure className="mt-16 sm:mt-24">
          <PreviewFrame>
            <QueuePreview />
          </PreviewFrame>
          <figcaption className="mt-3 text-center text-sm text-muted-foreground">
            {m.landing_preview_caption()}
          </figcaption>
        </figure>
      </Container>
    </section>
  );
}

function Features() {
  const features = [
    {
      title: m.landing_feature_score_title(),
      description: m.landing_feature_score_description(),
      preview: <ScorePreview />,
    },
    {
      title: m.landing_feature_org_title(),
      description: m.landing_feature_org_description(),
      preview: <OrganizationPreview />,
    },
  ];

  return (
    <section id="features" className="scroll-mt-8 py-20 sm:py-28">
      <Container>
        <SectionHeading
          title={m.landing_features_title()}
          description={m.landing_features_description()}
        />
        <div className="mt-16 space-y-20 sm:space-y-24">
          {features.map((feature, index) => (
            <div
              key={feature.title}
              className="grid items-center gap-8 lg:grid-cols-2 lg:gap-16"
            >
              <div className={index % 2 === 1 ? "lg:order-last" : undefined}>
                <h3 className="text-2xl font-semibold tracking-tight">
                  {feature.title}
                </h3>
                <p className="mt-4 max-w-lg text-lg leading-8 text-muted-foreground">
                  {feature.description}
                </p>
              </div>
              <PreviewFrame>{feature.preview}</PreviewFrame>
            </div>
          ))}
        </div>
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
    <section className="bg-muted/50 py-20 sm:py-28">
      <Container>
        <h2 className="max-w-2xl text-3xl font-semibold tracking-[-0.03em] text-balance sm:text-4xl">
          {m.landing_principles_title()}
        </h2>
        <dl className="mt-12 grid gap-10 sm:grid-cols-3 sm:gap-8">
          {principles.map((principle) => (
            <div key={principle.title}>
              <dt className="font-semibold">{principle.title}</dt>
              <dd className="mt-2 leading-7 text-muted-foreground">
                {principle.description}
              </dd>
            </div>
          ))}
        </dl>
      </Container>
    </section>
  );
}

function Faq() {
  const items = [
    {
      question: m.landing_faq_what_question(),
      answer: m.landing_faq_what_answer(),
    },
    {
      question: m.landing_faq_score_question(),
      answer: m.landing_faq_score_answer(),
    },
    {
      question: m.landing_faq_source_question(),
      answer: m.landing_faq_source_answer(),
    },
    {
      question: m.landing_faq_access_question(),
      answer: m.landing_faq_access_answer(),
    },
  ];

  return (
    <section id="faq" className="scroll-mt-8 py-20 sm:py-28">
      <Container>
        <div className="grid gap-10 lg:grid-cols-[minmax(0,2fr)_minmax(0,3fr)] lg:gap-16">
          <div>
            <h2 className="text-3xl font-semibold tracking-[-0.03em] sm:text-4xl">
              {m.landing_faq_title()}
            </h2>
            <p className="mt-4 text-muted-foreground">
              {m.landing_faq_more_title()}{" "}
              <a
                href={TELEGRAM_BOT_URL}
                target="_blank"
                rel="noopener noreferrer"
                className="text-link"
              >
                {m.footer_telegram_bot()}
              </a>
              {" · "}
              <Link to="/faq" className="text-link">
                {m.footer_faq()}
              </Link>
            </p>
          </div>
          <Accordion
            type="single"
            collapsible
            className="gap-2 overflow-visible rounded-none border-0"
          >
            {items.map((item) => (
              <AccordionItem
                key={item.question}
                value={item.question}
                className="rounded-lg bg-muted/50 not-last:border-b-0 data-open:bg-muted/50"
              >
                <AccordionTrigger className="items-center px-5 py-4 text-base hover:no-underline">
                  {item.question}
                </AccordionTrigger>
                <AccordionContent className="px-5 text-base leading-7 text-muted-foreground">
                  {item.answer}
                </AccordionContent>
              </AccordionItem>
            ))}
          </Accordion>
        </div>
      </Container>
    </section>
  );
}

function ClosingCta({ entry }: { entry: Entry }) {
  return (
    <section className="pb-24 sm:pb-32">
      <Container>
        <div className="flex flex-col items-center text-center">
          <h2 className="max-w-2xl text-3xl font-semibold tracking-[-0.03em] text-balance sm:text-4xl">
            {m.landing_cta_title()}
          </h2>
          <Button asChild size="lg" className="mt-8">
            <Link to={entry.to}>
              {entry.to === WORKSPACE_PATH
                ? entry.label
                : m.landing_cta_action()}
              <ArrowRight data-icon="inline-end" />
            </Link>
          </Button>
          <p className="mt-4 text-sm text-muted-foreground">
            {m.landing_access_note()}
          </p>
        </div>
      </Container>
    </section>
  );
}

function SectionHeading({
  title,
  description,
}: {
  title: string;
  description: string;
}) {
  return (
    <div className="max-w-2xl">
      <h2 className="text-3xl font-semibold tracking-[-0.03em] text-balance sm:text-4xl">
        {title}
      </h2>
      <p className="mt-4 text-lg leading-8 text-pretty text-muted-foreground">
        {description}
      </p>
    </div>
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
    <div>
      <p className="text-sm font-medium">{title}</p>
      <ul className="mt-4 space-y-3 text-sm text-muted-foreground [&_a:hover]:text-foreground">
        {children}
      </ul>
    </div>
  );
}

function LandingFooter() {
  const [currentYear] = useState(() => new Date().getFullYear());

  return (
    <footer className="bg-muted/50">
      <Container>
        <div className="grid gap-10 py-14 sm:grid-cols-[minmax(0,2fr)_minmax(0,1fr)_minmax(0,1fr)]">
          <div className="space-y-4">
            <Link
              to="/"
              className="block w-fit rounded-md focus-visible:ring-3 focus-visible:ring-ring/30 focus-visible:outline-none"
            >
              <BrandLockup />
            </Link>
            <p className="max-w-xs text-sm leading-6 text-muted-foreground">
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
        <div className="flex flex-wrap justify-between gap-2 pb-10 text-sm text-muted-foreground">
          <span>{m.footer_rights({ year: currentYear })}</span>
          <span>{m.footer_version({ version: appVersion })}</span>
        </div>
      </Container>
    </footer>
  );
}
