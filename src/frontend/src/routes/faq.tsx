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
import { useLocale } from "@/lib/locale-context";
import { cn } from "@/lib/utils";
import { m } from "@/paraglide/messages.js";
import { getFaqEvidence } from "./-faq-evidence";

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

function FaqPage() {
  const { locale } = useLocale();
  const copy = getFaqCopy();
  const evidence = getFaqEvidence(locale);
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
                <div className="space-y-4 border-t p-4">
                  <div className="rounded-lg border bg-muted/40 p-4">
                    <p className="text-sm leading-6">
                      {evidence.labels.disclaimer}
                    </p>
                    <h3 className="mt-4 font-medium">
                      {evidence.labels.compositeTitle}
                    </h3>
                    <p className="mt-1 text-sm leading-6 text-muted-foreground">
                      {evidence.labels.compositeDescription}
                    </p>
                  </div>
                  <div className="grid grid-cols-[repeat(auto-fit,minmax(min(100%,36rem),1fr))] gap-4">
                    {evidence.items.map((item) => (
                      <article
                        id={item.slug}
                        key={item.slug}
                        className="scroll-mt-4 rounded-lg border bg-card p-5"
                      >
                        <h3 className="text-lg font-medium">
                          <a className="hover:underline" href={`#${item.slug}`}>
                            {item.title}
                          </a>
                        </h3>
                        <dl className="mt-4 space-y-4 text-sm leading-6">
                          <div>
                            <dt className="font-medium">
                              {evidence.labels.rule}
                            </dt>
                            <dd className="mt-1 text-muted-foreground">
                              {item.rule}
                            </dd>
                            {item.formula ? (
                              <dd className="mt-3 rounded-md bg-muted px-4 py-3 text-foreground">
                                <MathFormula value={item.formula} />
                              </dd>
                            ) : null}
                          </div>
                          <div>
                            <dt className="font-medium">
                              {evidence.labels.rationale}
                            </dt>
                            <dd className="mt-1 text-muted-foreground">
                              {item.rationale}
                            </dd>
                          </div>
                          <div>
                            <dt className="font-medium">
                              {evidence.labels.limitations}
                            </dt>
                            <dd className="mt-1 text-muted-foreground">
                              {item.limitations}
                            </dd>
                          </div>
                        </dl>
                        <h4 className="mt-5 text-sm font-medium">
                          {evidence.labels.sources}
                        </h4>
                        <ul className="mt-2 list-disc space-y-2 pl-5 text-sm leading-6 text-muted-foreground">
                          {item.sources.map((source) => (
                            <li key={source.id}>
                              <a
                                className="font-medium text-foreground underline underline-offset-4"
                                href={source.url}
                                target="_blank"
                                rel="noreferrer"
                              >
                                {source.title}
                              </a>{" "}
                              — {source.publisher}, {source.year};{" "}
                              {source.locator}; {evidence.labels.accessed}{" "}
                              {source.accessed}. {source.note}
                            </li>
                          ))}
                        </ul>
                      </article>
                    ))}
                  </div>
                </div>
              </AccordionPrimitive.Content>
            </AccordionPrimitive.Item>
          </AccordionPrimitive.Root>
        </Card>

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
