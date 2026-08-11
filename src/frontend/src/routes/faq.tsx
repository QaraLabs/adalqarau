import type { ReactNode } from "react";
import * as AccordionPrimitive from "@radix-ui/react-accordion";
import { createFileRoute, Link } from "@tanstack/react-router";
import katex from "katex";
import {
  ArrowLeft,
  ChevronDown,
  ChevronLeft,
  ChevronRight,
  LifeBuoy,
  Send,
} from "lucide-react";
import "katex/dist/katex.min.css";
import { useMemo, useState } from "react";
import { LanguageSwitcher } from "@/components/language-switcher";
import ThemeToggle from "@/components/theme-toggle";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { cn } from "@/lib/utils";
import { m } from "@/paraglide/messages.js";

export const Route = createFileRoute("/faq")({
  component: FaqPage,
});

const VIDEO_BASE_URL = "https://s3.adalqarau.kz/dacadb/video-lessons";

const videoObjectNames = [
  "visualization",
  "company-search",
  "suspicious-contracts",
  "contract-sum-increase",
  "contract-fragmentation",
  "super-dumping",
  "minimal-dumping",
  "accelerated-payments",
  "anomalous-prices",
  "partnership-intensity",
  "joint-bidders",
];

type FaqMethodologyItem = {
  title: string;
  description: string;
  formula?: string;
  constants: string[];
};

type FaqVideoLesson = {
  title: string;
  description: string;
};

type FaqItem = {
  question: string;
  answer: string;
};

function parseMessageJson<T>(value: string): T {
  const bytes = Uint8Array.from(atob(value), (char) => char.charCodeAt(0));
  return JSON.parse(new TextDecoder().decode(bytes)) as T;
}

function getFaqCopy() {
  return {
    title: m.faq_title(),
    subtitle: m.faq_subtitle(),
    description: m.faq_description(),
    videoTitle: m.faq_video_title(),
    previousVideo: m.faq_previous_video(),
    nextVideo: m.faq_next_video(),
    lessonCounter: (current: number, total: number) =>
      m.faq_lesson_counter({ current, total }),
    support: m.faq_support(),
    supportChat: m.faq_support_chat(),
    newsChannel: m.faq_news_channel(),
    telegramBot: m.faq_telegram_bot(),
    methodologyTitle: m.faq_methodology_title(),
    methodologySubtitle: m.faq_methodology_subtitle(),
    methodologyItems: parseMessageJson<FaqMethodologyItem[]>(
      m.faq_methodology_items_json(),
    ),
    videoLessons: parseMessageJson<FaqVideoLesson[]>(
      m.faq_video_lessons_json(),
    ),
    items: parseMessageJson<FaqItem[]>(m.faq_items_json()),
  };
}

function MathFormula({ value }: { value: string }) {
  const html = useMemo(
    () =>
      katex.renderToString(value, {
        displayMode: true,
        throwOnError: false,
        strict: false,
      }),
    [value],
  );

  return (
    <div
      className="flex min-w-0 justify-center [&_.katex]:text-[1rem] [&_.katex-display]:my-0 [&_.katex-display]:max-w-full"
      dangerouslySetInnerHTML={{ __html: html }}
    />
  );
}

function SupportButton({
  children,
  href,
}: {
  children: ReactNode;
  href: string;
}) {
  return (
    <button
      type="button"
      className="block w-full rounded-lg border p-3 text-left transition-colors hover:bg-muted/50"
      onClick={() => window.open(href, "_blank", "noopener,noreferrer")}
    >
      {children}
    </button>
  );
}

function NewIndicatorsHelp() {
  const indicators = [
    {
      title: m.indicator_seasonal_year_end_spike(),
      description: m.faq_seasonal_year_end_spike_description(),
    },
    {
      title: m.indicator_duplicate_plan_costs(),
      description: m.faq_duplicate_plan_costs_description(),
    },
    {
      title: m.indicator_unit_quantity_anomalies(),
      description: m.faq_unit_quantity_anomalies_description(),
    },
    {
      title: m.suspicious_contracts_factor_direct_award_concentration(),
      description: m.faq_direct_award_concentration_description(),
    },
    {
      title: m.suspicious_contracts_factor_repeated_need(),
      description: m.faq_repeated_need_description(),
    },
    {
      title: m.suspicious_contracts_factor_multi_supplier_fragmentation(),
      description: m.faq_multi_supplier_fragmentation_description(),
    },
    {
      title: m.suspicious_contracts_factor_payment_without_act(),
      description: m.faq_payment_without_act_description(),
    },
    {
      title: m.suspicious_contracts_factor_shared_supplier_contacts(),
      description: m.faq_shared_supplier_contacts_description(),
    },
    {
      title: m.suspicious_contracts_factor_anomalous_prepayment(),
      description: m.faq_anomalous_prepayment_description(),
    },
  ];

  return (
    <section className="space-y-4" data-testid="new-indicators-help">
      <div className="space-y-2">
        <h2 className="text-xl font-semibold">
          {m.faq_testing_indicators_title()}
        </h2>
        <p className="max-w-3xl text-sm leading-6 text-muted-foreground">
          {m.faq_testing_indicators_subtitle()}
        </p>
      </div>
      <div className="grid gap-3 md:grid-cols-2">
        {indicators.map((indicator) => (
          <article
            key={indicator.title}
            className="rounded-lg border bg-card p-4"
          >
            <h3 className="font-medium">{indicator.title}</h3>
            <p className="mt-2 text-sm leading-6 text-muted-foreground">
              {indicator.description}
            </p>
          </article>
        ))}
      </div>
    </section>
  );
}

function FaqPage() {
  const copy = getFaqCopy();
  const [activeLessonIndex, setActiveLessonIndex] = useState(0);
  const lessons = copy.videoLessons.map((lesson, index) => ({
    ...lesson,
    src: `${VIDEO_BASE_URL}/${String(index + 1).padStart(2, "0")}-${videoObjectNames[index]}.mp4`,
  }));
  const activeLesson = lessons[activeLessonIndex] ?? lessons[0];
  const showPreviousLesson = () => {
    setActiveLessonIndex(
      (index) => (index - 1 + lessons.length) % lessons.length,
    );
  };
  const showNextLesson = () => {
    setActiveLessonIndex((index) => (index + 1) % lessons.length);
  };

  return (
    <main className="min-h-dvh bg-background text-foreground">
      <header className="border-b border-border bg-background">
        <div className="mx-auto flex h-16 max-w-6xl items-center justify-between gap-4 px-4 sm:px-6 lg:px-8">
          <Button asChild variant="ghost" className="-ml-3 rounded-lg">
            <Link to="/">
              <ArrowLeft data-icon="inline-start" />
              {m.common_back_home()}
            </Link>
          </Button>
          <div className="flex shrink-0 items-center gap-2">
            <ThemeToggle />
            <LanguageSwitcher />
          </div>
        </div>
      </header>

      <div className="mx-auto flex w-full max-w-6xl flex-col gap-8 px-4 py-10 sm:px-6 lg:px-8">
        <section className="space-y-3">
          <div className="space-y-1">
            <h1 className="text-2xl font-semibold tracking-normal sm:text-3xl">
              {copy.title}
            </h1>
            <p className="text-base text-muted-foreground">{copy.subtitle}</p>
          </div>
          <p className="max-w-3xl text-sm leading-7 text-muted-foreground">
            {copy.description}
          </p>
        </section>

        <section className="space-y-4">
          <h2 className="text-xl font-semibold">{copy.videoTitle}</h2>
          <div className="grid gap-6 lg:grid-cols-[280px_minmax(0,1fr)]">
            <div className="min-w-0">
              <div className="h-full rounded-lg border p-1">
                <div className="h-full max-h-[720px] overflow-y-auto">
                  {lessons.map((lesson, index) => (
                    <button
                      key={lesson.src}
                      type="button"
                      className={cn(
                        "flex w-full items-start gap-3 rounded-md px-3 py-2.5 text-left transition-colors",
                        index === activeLessonIndex
                          ? "bg-muted text-foreground"
                          : "text-muted-foreground hover:bg-muted/60 hover:text-foreground",
                      )}
                      onClick={() => setActiveLessonIndex(index)}
                    >
                      <span className="flex h-7 w-7 shrink-0 items-center justify-center rounded-md border bg-background text-xs font-semibold">
                        {index + 1}
                      </span>
                      <span className="min-w-0">
                        <span className="block truncate text-sm font-medium">
                          {lesson.title}
                        </span>
                        <span className="mt-1 line-clamp-2 block text-xs leading-5">
                          {lesson.description}
                        </span>
                      </span>
                    </button>
                  ))}
                </div>
              </div>
            </div>

            <div className="min-w-0 space-y-4">
              <div className="overflow-hidden rounded-lg border bg-black">
                <video
                  key={activeLesson.src}
                  className="aspect-video h-full w-full object-contain"
                  controls
                  preload="metadata"
                  playsInline
                >
                  <source src={activeLesson.src} type="video/mp4" />
                </video>
              </div>
              <div className="flex flex-wrap items-start justify-between gap-3">
                <div className="min-w-0 space-y-1">
                  <p className="text-xs font-medium text-muted-foreground">
                    {copy.lessonCounter(activeLessonIndex + 1, lessons.length)}
                  </p>
                  <h3 className="text-base font-semibold">
                    {activeLesson.title}
                  </h3>
                  <p className="max-w-2xl text-sm leading-6 text-muted-foreground">
                    {activeLesson.description}
                  </p>
                </div>
                <div className="flex shrink-0 items-center gap-2">
                  <Button
                    type="button"
                    variant="outline"
                    size="icon"
                    aria-label={copy.previousVideo}
                    onClick={showPreviousLesson}
                  >
                    <ChevronLeft className="h-4 w-4" />
                  </Button>
                  <Button
                    type="button"
                    variant="outline"
                    size="icon"
                    aria-label={copy.nextVideo}
                    onClick={showNextLesson}
                  >
                    <ChevronRight className="h-4 w-4" />
                  </Button>
                </div>
              </div>
            </div>
          </div>
        </section>

        <Card className="p-0">
          <AccordionPrimitive.Root
            type="single"
            defaultValue="methodology"
            collapsible
          >
            <AccordionPrimitive.Item value="methodology">
              <AccordionPrimitive.Header>
                <AccordionPrimitive.Trigger className="flex w-full items-center justify-between gap-4 px-5 py-4 text-left transition-colors hover:bg-muted/40 [&[data-state=open]>svg]:rotate-180">
                  <div className="min-w-0 space-y-1">
                    <h2 className="text-xl font-semibold">
                      {copy.methodologyTitle}
                    </h2>
                    <p className="max-w-3xl text-sm leading-6 text-muted-foreground">
                      {copy.methodologySubtitle}
                    </p>
                  </div>
                  <ChevronDown className="h-4 w-4 shrink-0 transition-transform duration-200" />
                </AccordionPrimitive.Trigger>
              </AccordionPrimitive.Header>
              <AccordionPrimitive.Content className="overflow-hidden data-[state=closed]:animate-accordion-up data-[state=open]:animate-accordion-down">
                <div className="border-t p-4">
                  <div className="grid grid-cols-[repeat(auto-fit,minmax(min(100%,36rem),1fr))] gap-4">
                    {copy.methodologyItems.map((item) => (
                      <div
                        key={item.title}
                        className={cn(
                          "rounded-lg border bg-card p-5 text-base",
                          item.constants.length >= 4 &&
                            "min-[1500px]:col-span-2",
                        )}
                      >
                        <h3 className="text-lg font-medium">{item.title}</h3>
                        <p className="mt-3 text-sm leading-7 text-muted-foreground">
                          {item.description}
                        </p>
                        {item.formula ? (
                          <div className="mt-4 rounded-md bg-muted px-4 py-3 text-foreground">
                            <MathFormula value={item.formula} />
                          </div>
                        ) : null}
                        <ul className="mt-4 list-disc space-y-2 pl-5 text-sm leading-6 text-muted-foreground">
                          {item.constants.map((constant) => (
                            <li key={constant}>{constant}</li>
                          ))}
                        </ul>
                      </div>
                    ))}
                  </div>
                </div>
              </AccordionPrimitive.Content>
            </AccordionPrimitive.Item>
          </AccordionPrimitive.Root>
        </Card>

        <NewIndicatorsHelp />

        <div className="grid gap-6 lg:grid-cols-[minmax(0,1.25fr)_320px]">
          <Card>
            <CardContent className="p-0">
              <AccordionPrimitive.Root type="multiple" className="divide-y">
                {copy.items.map((item, i) => (
                  <AccordionPrimitive.Item
                    key={i}
                    value={String(i)}
                    className="px-4"
                  >
                    <AccordionPrimitive.Header>
                      <AccordionPrimitive.Trigger
                        className={cn(
                          "flex w-full items-center justify-between py-4 text-sm font-medium transition-all hover:underline [&[data-state=open]>svg]:rotate-180",
                        )}
                      >
                        {item.question}
                        <ChevronDown className="h-4 w-4 shrink-0 transition-transform duration-200" />
                      </AccordionPrimitive.Trigger>
                    </AccordionPrimitive.Header>
                    <AccordionPrimitive.Content className="overflow-hidden text-sm data-[state=closed]:animate-accordion-up data-[state=open]:animate-accordion-down">
                      <div className="pb-4 whitespace-pre-line text-muted-foreground">
                        {item.answer}
                      </div>
                    </AccordionPrimitive.Content>
                  </AccordionPrimitive.Item>
                ))}
              </AccordionPrimitive.Root>
            </CardContent>
          </Card>

          <div className="space-y-4">
            <Card>
              <CardHeader>
                <CardTitle className="flex items-center gap-2 text-base">
                  <LifeBuoy className="h-4 w-4" />
                  {copy.support}
                </CardTitle>
              </CardHeader>
              <CardContent className="space-y-3 text-sm">
                <SupportButton href="https://t.me/daca_news_chat">
                  {copy.supportChat}
                </SupportButton>
                <SupportButton href="https://t.me/daca_news">
                  {copy.newsChannel}
                </SupportButton>
                <SupportButton href="https://t.me/daca_info_bot">
                  <span className="flex items-center gap-2">
                    <Send className="h-4 w-4 text-primary" />
                    {copy.telegramBot}
                  </span>
                </SupportButton>
              </CardContent>
            </Card>
          </div>
        </div>
      </div>
    </main>
  );
}
