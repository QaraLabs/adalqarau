import type { SVGProps } from "react";
import logoUrl from "@branding/icon.svg";
import { createFileRoute, Link } from "@tanstack/react-router";
import {
  ArrowRight,
  ArrowUpRight,
  BarChart3,
  Building2,
  Search,
} from "lucide-react";
import { useLayoutEffect, useRef, useState } from "react";
import kazakhstanUrl from "@/assets/kazakhstan.svg";
import { LanguageSwitcher } from "@/components/language-switcher";
import ThemeToggle from "@/components/theme-toggle";
import {
  Accordion,
  AccordionContent,
  AccordionItem,
  AccordionTrigger,
} from "@/components/ui/accordion";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { currentSessionQueryOptions } from "@/lib/api/auth";
import { useAuth } from "@/lib/auth-context";
import { appVersion } from "@/lib/build-info";
import { cn } from "@/lib/utils";
import { m } from "@/paraglide/messages.js";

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
  const { isAuthenticated } = useAuth();
  const currentYear = new Date().getFullYear();
  const authenticatedEntryPoint = "/visualization";
  const quickLinks = [
    {
      title: m.common_visualization(),
      description: m.landing_quick_visualization_description(),
      to: "/visualization",
      illustration: "visualization",
    },
    {
      title: m.common_indicators(),
      description: m.landing_quick_indicators_description(),
      to: "/indicators/contract-sum-increase",
      illustration: "indicators",
    },
    {
      title: m.common_suspicious_contracts(),
      description: m.landing_quick_suspicious_description(),
      to: "/suspicious-contracts",
      illustration: "contracts",
    },
    {
      title: m.common_company_search(),
      description: m.landing_quick_company_description(),
      to: "/indicators/company-search",
      illustration: "companies",
    },
  ] as const;
  return (
    <main className="min-h-dvh overflow-x-clip bg-card/80 text-foreground">
      <div className="relative isolate overflow-hidden">
        <DitheredRiskField />
        <div className="relative mx-auto flex max-w-6xl flex-col px-4 sm:px-6 lg:px-8">
          <header className="flex items-center justify-between gap-4 py-4">
            <Link to="/" className="flex min-w-0 items-center gap-2">
              <img src={logoUrl} alt="" className="size-7 shrink-0" />
              <span className="block truncate text-base font-semibold tracking-tight">
                AdalQarau
              </span>
            </Link>

            <div className="flex items-center gap-2 sm:gap-3">
              <ThemeToggle />
              <LanguageSwitcher />
              {isAuthenticated ? (
                <Button asChild className="rounded-lg">
                  <Link to={authenticatedEntryPoint}>
                    {m.common_continue_work()}
                  </Link>
                </Button>
              ) : (
                <Button asChild className="rounded-lg">
                  <Link to="/login">{m.common_sign_in()}</Link>
                </Button>
              )}
            </div>
          </header>

          <section className="py-14 sm:pt-20 sm:pb-48 lg:pt-24 lg:pb-80">
            <div>
              <div className="max-w-5xl min-w-0">
                <h1 className="font-display text-4xl leading-[1.08] font-semibold tracking-[-0.035em] text-balance sm:text-5xl lg:text-start lg:text-6xl">
                  <span className="lg:block">
                    {m.landing_hero_title_primary()}
                  </span>{" "}
                  <span className="lg:block">
                    {m.landing_hero_title_secondary()}
                  </span>
                </h1>
                <LandingHeroDescription />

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
                        {m.landing_hero_action()}
                        <ArrowRight data-icon="inline-end" />
                      </Link>
                    </Button>
                  )}
                </div>
              </div>
            </div>
          </section>
        </div>
      </div>

      <div>
        <section className="mx-auto flex max-w-5xl flex-col px-4 py-20 sm:px-6 lg:px-8 lg:py-24">
          <div className="mx-auto max-w-3xl text-center">
            <Badge variant="landingBrand" className="mb-5 md:mb-7">
              {m.landing_sections_badge()}
            </Badge>
            <h2 className="text-4xl font-semibold tracking-tight text-pretty sm:text-5xl">
              {m.landing_sections_title()}
            </h2>
            <p className="mx-auto mt-5 max-w-2xl text-lg leading-8 text-muted-foreground">
              {m.landing_sections_description()}
            </p>
          </div>

          <div className="mt-12 grid grid-cols-1 gap-4 md:grid-cols-2">
            {quickLinks.map((item) => (
              <FeatureTile key={item.title} item={item} />
            ))}
          </div>
        </section>
      </div>

      <LandingFaq />

      <LandingCta
        authenticatedEntryPoint={authenticatedEntryPoint}
        isAuthenticated={isAuthenticated}
      />

      <div className="px-4 sm:px-6 lg:px-8">
        <footer className="mx-auto max-w-6xl py-12 sm:py-14">
          <div className="flex flex-col gap-6 sm:flex-row sm:items-center sm:justify-between">
            <Link to="/" className="flex min-w-0 items-center gap-3">
              <img src={logoUrl} alt="" className="size-8 shrink-0" />
              <span className="block truncate text-xl font-semibold tracking-tight">
                {m.app_name()}
              </span>
            </Link>

            <a
              href="https://t.me/daca_news"
              target="_blank"
              rel="noopener noreferrer"
              aria-label={m.common_telegram()}
              className="text-muted-foreground opacity-70 transition-opacity hover:opacity-100 focus-visible:ring-3 focus-visible:ring-ring/30 focus-visible:outline-none"
            >
              <Telegram className="size-6 grayscale" />
            </a>
          </div>

          <div className="mt-10 border-t border-border pt-8">
            <nav
              aria-label={m.footer_product()}
              className="grid max-w-4xl gap-3 text-base sm:grid-cols-3"
            >
              <div className="space-y-4">
                <h2 className="font-medium text-foreground">
                  {m.footer_product()}
                </h2>
                <a
                  href="https://t.me/daca_info_bot"
                  target="_blank"
                  rel="noopener noreferrer"
                  className="block text-muted-foreground transition-colors hover:text-foreground"
                >
                  {m.footer_telegram_bot()}
                </a>
              </div>
            </nav>

            <p className="mt-16 text-center text-sm text-muted-foreground">
              {m.footer_copyright({
                year: currentYear,
                version: appVersion,
              })}
            </p>
          </div>
        </footer>
      </div>
    </main>
  );
}

function LandingFaq() {
  const [openQuestion, setOpenQuestion] = useState<string>();
  const items = [
    {
      question: m.landing_faq_what_question(),
      answer: m.landing_faq_what_answer(),
    },
    {
      question: m.landing_faq_indicators_question(),
      answer: m.landing_faq_indicators_answer(),
    },
    {
      question: m.landing_faq_proof_question(),
      answer: m.landing_faq_proof_answer(),
    },
    {
      question: m.landing_faq_score_question(),
      answer: m.landing_faq_score_answer(),
    },
    {
      question: m.landing_faq_source_question(),
      answer: m.landing_faq_source_answer(),
    },
  ] as const;
  return (
    <section className="px-4 py-20 sm:px-6 lg:py-24">
      <div className="mx-auto w-full max-w-4xl">
        <div className="mx-auto max-w-2xl text-center">
          <Badge variant="landingBrand" className="mb-5 md:mb-7">
            {m.landing_faq_badge()}
          </Badge>
          <h2 className="text-4xl font-semibold tracking-tight text-balance sm:text-5xl">
            {m.landing_faq_title()}
          </h2>
          <p className="mt-5 text-lg leading-8 text-muted-foreground">
            {m.landing_faq_description()}
          </p>
        </div>

        <Accordion
          className="mt-12 gap-3 overflow-visible rounded-none border-0"
          collapsible
          onValueChange={setOpenQuestion}
          type="single"
          value={openQuestion}
        >
          {items.map((item, index) => (
            <AccordionItem
              key={item.question}
              value={`question-${index}`}
              className="rounded-2xl border-none bg-muted/70 px-2 shadow-none not-last:border-b-0 data-open:bg-muted/70"
            >
              <AccordionTrigger className="items-center px-4 py-5 text-start text-base font-medium tracking-normal hover:no-underline sm:px-5 sm:py-6 sm:text-lg">
                {item.question}
              </AccordionTrigger>
              <AccordionContent className="px-4 pb-6 text-base leading-7 whitespace-pre-line text-muted-foreground sm:px-5">
                {item.answer}
              </AccordionContent>
            </AccordionItem>
          ))}
        </Accordion>
      </div>
    </section>
  );
}

function LandingCta({
  authenticatedEntryPoint,
  isAuthenticated,
}: {
  authenticatedEntryPoint: "/visualization";
  isAuthenticated: boolean;
}) {
  return (
    <section className="px-4 py-20 sm:px-6 lg:py-28">
      <div className="mx-auto max-w-4xl text-center">
        <h2 className="text-4xl font-semibold tracking-tight text-balance sm:text-5xl">
          {m.landing_cta_title()}
        </h2>
        <p className="mx-auto mt-5 max-w-2xl text-lg leading-8 text-muted-foreground sm:text-xl">
          {m.landing_cta_description()}
        </p>
        <Button asChild className="mt-10" size="xl">
          <Link to={isAuthenticated ? authenticatedEntryPoint : "/login"}>
            {isAuthenticated
              ? m.common_continue_work()
              : m.landing_cta_action()}
            <ArrowUpRight data-icon="inline-end" />
          </Link>
        </Button>
      </div>
    </section>
  );
}

function LandingHeroDescription() {
  const description = m.landing_hero_description();
  const separatorIndex = description.indexOf(". ");

  if (separatorIndex === -1) {
    return (
      <p className="mt-5 max-w-2xl text-base leading-8 text-muted-foreground sm:text-lg lg:text-2xl">
        {description}
      </p>
    );
  }

  return (
    <p className="mt-5 max-w-2xl text-base leading-8 text-muted-foreground sm:text-lg lg:text-2xl">
      <span className="block">{description.slice(0, separatorIndex + 1)}</span>
      <span className="block">{description.slice(separatorIndex + 2)}</span>
    </p>
  );
}

type FeatureTileItem = {
  title: string;
  description: string;
  illustration: "visualization" | "indicators" | "contracts" | "companies";
} & ({ to: string; href?: never } | { href: string; to?: never });

function FeatureTile({ item }: { item: FeatureTileItem }) {
  const content = (
    <>
      <FeatureIllustration type={item.illustration} />
      <div className="px-8 py-8 text-center">
        <h3 className="text-xl font-semibold tracking-tight">{item.title}</h3>
        <p className="mx-auto mt-2 max-w-md leading-7 text-muted-foreground">
          {item.description}
        </p>
      </div>
    </>
  );

  const className =
    "min-w-0 overflow-hidden rounded-xl bg-muted/70 text-left focus-visible:ring-3 focus-visible:ring-ring/30 focus-visible:outline-none";

  if ("href" in item) {
    return (
      <a href={item.href} className={className}>
        {content}
      </a>
    );
  }

  return (
    <Link to={item.to} className={className}>
      {content}
    </Link>
  );
}

function FeatureIllustration({
  type,
}: {
  type: FeatureTileItem["illustration"];
}) {
  return (
    <div className="flex items-center justify-center overflow-hidden px-8 py-8">
      {type === "visualization" && <VisualizationIllustration />}
      {type === "indicators" && <IndicatorsIllustration />}
      {type === "contracts" && <ContractsIllustration />}
      {type === "companies" && <CompaniesIllustration />}
    </div>
  );
}

function VisualizationIllustration() {
  return (
    <div className="w-full max-w-sm rounded-xl bg-background p-5 shadow-sm">
      <div className="flex items-center justify-between gap-4">
        <div>
          <div className="h-2 w-20 rounded-full bg-foreground/20" />
          <div className="mt-2 h-4 w-28 rounded-full bg-foreground/70" />
        </div>
        <BarChart3 className="size-5 text-primary" />
      </div>
      <div className="mt-8 flex h-24 items-end gap-3 border-b border-border px-2">
        {[42, 68, 50, 86, 62, 94, 74].map((height, index) => (
          <div
            key={index}
            className="flex-1 rounded-t-sm bg-muted-foreground/45"
            style={{ height: `${height}%` }}
          />
        ))}
      </div>
    </div>
  );
}

function IndicatorsIllustration() {
  return (
    <div className="w-full max-w-sm rounded-xl bg-background p-4 shadow-sm">
      {[72, 48, 86].map((score, index) => (
        <div
          key={score}
          className="flex items-center gap-3 border-b border-border py-3 last:border-0"
        >
          <div className="flex size-9 items-center justify-center rounded-lg bg-primary/15 text-sm font-semibold text-primary">
            {index + 1}
          </div>
          <div className="min-w-0 flex-1">
            <div
              className="h-2.5 rounded-full bg-foreground/25"
              style={{ width: `${score}%` }}
            />
            <div className="mt-2 h-2 w-2/5 rounded-full bg-foreground/10" />
          </div>
          <Badge variant={index === 1 ? "secondary" : "default"}>{score}</Badge>
        </div>
      ))}
    </div>
  );
}

function ContractsIllustration() {
  return (
    <div className="w-full max-w-sm rounded-xl bg-background p-4 shadow-sm">
      <div className="mb-3 flex items-center gap-2 rounded-lg bg-muted px-3 py-2 text-muted-foreground">
        <Search className="size-4" />
        <div className="h-2 w-28 rounded-full bg-foreground/15" />
      </div>
      {["91", "84", "76"].map((score, index) => (
        <div key={score} className="flex items-center gap-3 py-2.5">
          <div className="min-w-0 flex-1">
            <div className="h-2.5 w-4/5 rounded-full bg-foreground/25" />
            <div className="mt-2 h-2 w-1/2 rounded-full bg-foreground/10" />
          </div>
          <Badge variant={index === 2 ? "secondary" : "default"}>{score}</Badge>
        </div>
      ))}
    </div>
  );
}

function CompaniesIllustration() {
  return (
    <div className="relative h-48 w-full max-w-sm">
      <svg
        className="absolute inset-0 size-full text-border"
        aria-hidden="true"
      >
        <line x1="50%" y1="50%" x2="15%" y2="21%" stroke="currentColor" />
        <line x1="50%" y1="50%" x2="87%" y2="75%" stroke="currentColor" />
        <line x1="50%" y1="50%" x2="24%" y2="81%" stroke="currentColor" />
      </svg>
      <CompanyNode className="top-1/2 left-1/2 -translate-x-1/2 -translate-y-1/2 bg-primary text-primary-foreground" />
      <CompanyNode className="top-3 left-8" />
      <CompanyNode className="right-5 bottom-5" />
      <CompanyNode className="bottom-2 left-16" />
    </div>
  );
}

function CompanyNode({ className }: { className: string }) {
  return (
    <div
      className={cn(
        "absolute flex size-14 items-center justify-center rounded-xl bg-background text-muted-foreground shadow-sm",
        className,
      )}
    >
      <Building2 className="size-6" />
    </div>
  );
}

function DitheredRiskField() {
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const [isReady, setIsReady] = useState(false);

  useLayoutEffect(() => {
    const canvas = canvasRef.current;
    const context = canvas?.getContext("2d", { alpha: true });

    if (!canvas || !context) {
      return;
    }

    const maskCanvas = document.createElement("canvas");
    const maskContext = maskCanvas.getContext("2d", {
      willReadFrequently: true,
    });
    const maskImage = new Image();
    const reduceMotion = window.matchMedia(
      "(prefers-reduced-motion: reduce)",
    ).matches;
    let animationFrame = 0;
    let lastFrame = -Infinity;
    let isVisible = true;
    let image: ImageData | undefined;
    let mask: ImageData | undefined;
    let hasDrawn = false;

    const cellHash = (x: number, y: number) => {
      const value = Math.sin(x * 127.1 + y * 311.7) * 43_758.545_312_3;

      return value - Math.floor(value);
    };

    const isInsideMask = (horizontal: number, vertical: number) => {
      if (
        !mask ||
        horizontal < 0 ||
        horizontal > 1 ||
        vertical < 0 ||
        vertical > 1
      ) {
        return false;
      }

      const maskX = Math.min(999, Math.floor(horizontal * 1000));
      const maskY = Math.min(548, Math.floor(vertical * 549));

      return mask.data[(maskY * 1000 + maskX) * 4 + 3] >= 128;
    };

    const draw = (time: number) => {
      const { width, height } = canvas;

      if (width === 0 || height === 0 || !mask) {
        return;
      }

      image ??= context.createImageData(width, height);
      image.data.fill(0);
      const seconds = time * 0.001;
      const canvasScale = width / canvas.clientWidth;
      const mapWidth = Math.min(canvas.clientWidth * 0.47, 600) * canvasScale;
      const mapHeight = mapWidth * (549 / 1000);
      const mapLeft = (width - mapWidth) / 2;
      const mapTop = Math.min(height * 0.59, 520 * canvasScale);
      const highlightCycle = seconds / 1.8;
      const cycle = Math.floor(highlightCycle);
      const cycleProgress = highlightCycle - cycle;
      const blend = cycleProgress ** 2 * (3 - 2 * cycleProgress);

      for (let y = 0; y < height; y += 1) {
        const vertical = (y - mapTop) / mapHeight;

        if (vertical < 0 || vertical > 1) {
          continue;
        }

        for (let x = 0; x < width; x += 1) {
          const horizontal = (x - mapLeft) / mapWidth;

          if (!isInsideMask(horizontal, vertical)) {
            continue;
          }

          const isBorder =
            !isInsideMask(horizontal - 1 / mapWidth, vertical) ||
            !isInsideMask(horizontal + 1 / mapWidth, vertical) ||
            !isInsideMask(horizontal, vertical - 1 / mapHeight) ||
            !isInsideMask(horizontal, vertical + 1 / mapHeight);
          const currentHighlight =
            cellHash(x + cycle * 101, y - cycle * 53) > 0.985;
          const nextHighlight =
            cellHash(x + (cycle + 1) * 101, y - (cycle + 1) * 53) > 0.985;
          const brightness = Math.sqrt(
            (currentHighlight ? 1 - blend : 0) + (nextHighlight ? blend : 0),
          );
          const offset = (y * width + x) * 4;
          image.data[offset] = 234;
          image.data[offset + 1] = 179;
          image.data[offset + 2] = 8;
          image.data[offset + 3] = Math.max(
            isBorder ? 110 : 30,
            Math.round(30 + brightness * 185),
          );
        }
      }

      context.putImageData(image, 0, 0);

      if (!hasDrawn) {
        hasDrawn = true;
        setIsReady(true);
      }
    };

    const resize = () => {
      const cellSize = Math.max(3, Math.ceil(canvas.clientWidth / 480));
      const width = Math.max(1, Math.ceil(canvas.clientWidth / cellSize));
      const height = Math.max(1, Math.ceil(canvas.clientHeight / cellSize));

      if (canvas.width !== width || canvas.height !== height) {
        canvas.width = width;
        canvas.height = height;
        image = context.createImageData(width, height);
        context.imageSmoothingEnabled = false;
      }

      draw(reduceMotion ? 0 : performance.now());
    };

    const tick = (time: number) => {
      if (time - lastFrame >= 83) {
        draw(time);
        lastFrame = time;
      }

      animationFrame = window.requestAnimationFrame(tick);
    };

    const start = () => {
      if (
        reduceMotion ||
        animationFrame !== 0 ||
        !isVisible ||
        document.hidden
      ) {
        return;
      }

      animationFrame = window.requestAnimationFrame(tick);
    };

    const stop = () => {
      window.cancelAnimationFrame(animationFrame);
      animationFrame = 0;
    };

    const handleVisibilityChange = () => {
      if (document.hidden) {
        stop();
      } else {
        start();
      }
    };

    const resizeObserver = new ResizeObserver(resize);
    const intersectionObserver = new IntersectionObserver(([entry]) => {
      isVisible = entry?.isIntersecting ?? true;

      if (isVisible) {
        start();
      } else {
        stop();
      }
    });

    resizeObserver.observe(canvas);
    intersectionObserver.observe(canvas);
    document.addEventListener("visibilitychange", handleVisibilityChange);
    maskImage.onload = () => {
      if (!maskContext) {
        return;
      }

      maskCanvas.width = 1000;
      maskCanvas.height = 549;
      maskContext.drawImage(maskImage, 0, 0, 1000, 549);
      mask = maskContext.getImageData(0, 0, 1000, 549);
      resize();
      start();
    };
    maskImage.src = kazakhstanUrl;
    resize();

    return () => {
      stop();
      maskImage.onload = null;
      resizeObserver.disconnect();
      intersectionObserver.disconnect();
      document.removeEventListener("visibilitychange", handleVisibilityChange);
    };
  }, []);

  return (
    <canvas
      ref={canvasRef}
      aria-hidden="true"
      className={cn(
        "pointer-events-none absolute inset-0 size-full [image-rendering:pixelated]",
        isReady
          ? "animate-dither-reveal motion-reduce:animate-none motion-reduce:opacity-35"
          : "opacity-0",
      )}
    />
  );
}

function Telegram(props: SVGProps<SVGSVGElement>) {
  return (
    <svg {...props} viewBox="0 0 256 256" preserveAspectRatio="xMidYMid">
      <defs>
        <linearGradient id="telegram__a" x1="50%" x2="50%" y1="0%" y2="100%">
          <stop offset="0%" stopColor="#2AABEE" />
          <stop offset="100%" stopColor="#229ED9" />
        </linearGradient>
      </defs>
      <path
        fill="url(#telegram__a)"
        d="M128 0C94.06 0 61.48 13.494 37.5 37.49A128.038 128.038 0 0 0 0 128c0 33.934 13.5 66.514 37.5 90.51C61.48 242.506 94.06 256 128 256s66.52-13.494 90.5-37.49c24-23.996 37.5-56.576 37.5-90.51 0-33.934-13.5-66.514-37.5-90.51C194.52 13.494 161.94 0 128 0Z"
      />
      <path
        fill="#FFF"
        d="M57.94 126.648c37.32-16.256 62.2-26.974 74.64-32.152 35.56-14.786 42.94-17.354 47.76-17.441 1.06-.017 3.42.245 4.96 1.49 1.28 1.05 1.64 2.47 1.82 3.467.16.996.38 3.266.2 5.038-1.92 20.24-10.26 69.356-14.5 92.026-1.78 9.592-5.32 12.808-8.74 13.122-7.44.684-13.08-4.912-20.28-9.63-11.26-7.386-17.62-11.982-28.56-19.188-12.64-8.328-4.44-12.906 2.76-20.386 1.88-1.958 34.64-31.748 35.26-34.45.08-.338.16-1.598-.6-2.262-.74-.666-1.84-.438-2.64-.258-1.14.256-19.12 12.152-54 35.686-5.1 3.508-9.72 5.218-13.88 5.128-4.56-.098-13.36-2.584-19.9-4.708-8-2.606-14.38-3.984-13.82-8.41.28-2.304 3.46-4.662 9.52-7.072Z"
      />
    </svg>
  );
}
