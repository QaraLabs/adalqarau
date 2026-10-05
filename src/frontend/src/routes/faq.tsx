import type { ReactNode } from "react";
import {
  createFileRoute,
  Link,
  useCanGoBack,
  useRouter,
} from "@tanstack/react-router";
import katex from "katex";
import { ArrowLeft, ChevronDown, LifeBuoy, Send } from "lucide-react";
import "katex/dist/katex.min.css";
import { Accordion as AccordionPrimitive } from "radix-ui";
import { useMemo } from "react";
import { LanguageSwitcher } from "@/components/language-switcher";
import ThemeToggle from "@/components/theme-toggle";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { getFaqEvidence } from "@/lib/indicator-evidence";
import { useLocale } from "@/lib/locale-context";
import { parseMessageJson } from "@/lib/message-json";
import { cn } from "@/lib/utils";
import { m } from "@/paraglide/messages.js";

export const Route = createFileRoute("/faq")({
  component: FaqPage,
});

type FaqItem = {
  question: string;
  answer: string;
};

function getFaqCopy() {
  return {
    title: m.faq_title(),
    subtitle: m.faq_subtitle(),
    description: m.faq_description(),
    support: m.faq_support(),
    supportChat: m.faq_support_chat(),
    newsChannel: m.faq_news_channel(),
    telegramBot: m.faq_telegram_bot(),
    methodologyTitle: m.faq_methodology_title(),
    methodologySubtitle: m.faq_methodology_subtitle(),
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

function SupportLink({
  children,
  href,
}: {
  children: ReactNode;
  href: string;
}) {
  return (
    <a
      href={href}
      target="_blank"
      rel="noopener noreferrer"
      className="block w-full rounded-lg border p-3 text-left transition-colors hover:bg-muted/50"
    >
      {children}
    </a>
  );
}

// Return to the in-app page that opened the FAQ (for example an indicator
// "How this rule works" link); direct visits fall back to the dashboard.
function FaqBackButton() {
  const router = useRouter();
  const canGoBack = useCanGoBack();

  if (canGoBack) {
    return (
      <Button
        type="button"
        variant="ghost"
        className="-ml-3 rounded-lg"
        onClick={() => router.history.back()}
      >
        <ArrowLeft data-icon="inline-start" />
        {m.common_back()}
      </Button>
    );
  }

  return (
    <Button asChild variant="ghost" className="-ml-3 rounded-lg">
      <Link to="/visualization">
        <ArrowLeft data-icon="inline-start" />
        {m.common_visualization()}
      </Link>
    </Button>
  );
}

function FaqPage() {
  const { locale } = useLocale();
  const copy = getFaqCopy();
  const evidence = getFaqEvidence(locale);

  return (
    <main className="min-h-dvh bg-background text-foreground">
      <header className="border-b border-border bg-background">
        <div className="mx-auto flex h-16 max-w-6xl items-center justify-between gap-4 px-4 sm:px-6 lg:px-8">
          <FaqBackButton />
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
                <SupportLink href="https://t.me/daca_news_chat">
                  {copy.supportChat}
                </SupportLink>
                <SupportLink href="https://t.me/daca_news">
                  {copy.newsChannel}
                </SupportLink>
                <SupportLink href="https://t.me/daca_info_bot">
                  <span className="flex items-center gap-2">
                    <Send className="h-4 w-4 text-primary" />
                    {copy.telegramBot}
                  </span>
                </SupportLink>
              </CardContent>
            </Card>
          </div>
        </div>
      </div>
    </main>
  );
}
