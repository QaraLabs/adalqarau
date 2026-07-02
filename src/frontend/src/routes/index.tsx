import type { ComponentType, CSSProperties, SVGProps } from "react";
import { createFileRoute, Link } from "@tanstack/react-router";
import {
  ArrowRight,
  ArrowUpRight,
  BarChart3,
  BadgeAlert,
  Building2,
  Download,
  FileSearch,
  ShieldCheck,
} from "lucide-react";
import { useEffect, useRef, useState } from "react";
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
  const currentYear = new Date().getFullYear();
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
  const featureTiles = [
    ...quickLinks,
    {
      title: m.common_unloads(),
      description: m.unloads_page_description(),
      to: "/unloads",
      icon: Download,
    },
    {
      title: m.common_home(),
      description: m.landing_after_login_description(),
      to: authenticatedEntryPoint,
      icon: ShieldCheck,
    },
  ] as const;
  return (
    <main className="min-h-dvh overflow-x-clip bg-background text-foreground">
      <div className="relative isolate overflow-hidden bg-background">
        <YellowShaderBackground />
        <div className="mx-auto flex max-w-6xl flex-col px-4 sm:px-6 lg:px-8">
          <header className="flex items-center justify-between gap-4 py-4">
            <Link to="/" className="flex min-w-0 items-center">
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

          <section className="py-12 sm:py-16 lg:py-20">
            <div>
              <div className="max-w-3xl min-w-0">
                <h1 className="font-display text-4xl leading-[1.04] font-bold tracking-tight text-balance sm:text-5xl lg:text-6xl dark:[text-shadow:0_0_24px_rgb(255_255_255/0.2)]">
                  {m.landing_hero_title()}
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

              <CompanySearchPreview />
            </div>
          </section>
        </div>
      </div>

      <div className="bg-background">
        <section className="mx-auto flex max-w-7xl flex-col px-6 py-20">
          <div className="mx-auto max-w-4xl text-center">
            <h2 className="text-4xl font-medium tracking-normal text-pretty sm:text-5xl">
              {m.landing_sections_title()}
            </h2>
          </div>

          <div className="mt-20 grid grid-cols-1 gap-6 sm:grid-cols-2 lg:grid-cols-3">
            {featureTiles.map((item) => (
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
    {
      question: m.landing_faq_public_question(),
      answer: m.landing_faq_public_answer(),
    },
  ] as const;
  const splitIndex = Math.ceil(items.length / 2);
  const columns = [items.slice(0, splitIndex), items.slice(splitIndex)];

  return (
    <section className="bg-background px-6 py-20">
      <div className="mx-auto w-full max-w-7xl">
        <div className="max-w-3xl">
          <h2 className="text-4xl font-medium tracking-normal text-balance sm:text-5xl">
            {m.landing_faq_title()}
          </h2>
          <p className="mt-4 max-w-2xl text-lg leading-8 text-muted-foreground">
            {m.landing_faq_description()}
          </p>
        </div>

        <div className="mt-10 grid w-full gap-x-10 md:grid-cols-2">
          {columns.map((column, columnIndex) => (
            <Accordion
              key={columnIndex}
              className="w-full rounded-none border-0"
              collapsible
              onValueChange={setOpenQuestion}
              type="single"
              value={openQuestion}
            >
              {column.map((item, index) => {
                const value = `question-${columnIndex}-${index}`;

                return (
                  <AccordionItem
                    key={item.question}
                    value={value}
                    className="border-b border-border/80 data-open:bg-transparent"
                  >
                    <AccordionTrigger className="px-0 py-5 text-start text-base font-medium tracking-normal hover:no-underline sm:text-lg">
                      {item.question}
                    </AccordionTrigger>
                    <AccordionContent className="pb-5 text-base leading-7 whitespace-pre-line text-muted-foreground">
                      {item.answer}
                    </AccordionContent>
                  </AccordionItem>
                );
              })}
            </Accordion>
          ))}
        </div>
      </div>
    </section>
  );
}

function LandingCta({
  authenticatedEntryPoint,
  isAuthenticated,
}: {
  authenticatedEntryPoint: "/home" | "/visualization";
  isAuthenticated: boolean;
}) {
  return (
    <section className="px-0 py-16 sm:px-6">
      <div className="relative mx-auto flex max-w-5xl flex-col justify-between gap-0 overflow-hidden bg-card px-10 sm:rounded-xl md:flex-row md:gap-8">
        <div className="pt-14 pb-14">
          <h2 className="text-4xl font-medium tracking-normal lg:text-[2.75rem]">
            {m.login_flow_description()}
          </h2>
          <p className="mt-4 max-w-md text-xl/normal tracking-normal text-muted-foreground lg:text-2xl/normal">
            {m.landing_analytics_public_research_note()}
          </p>
          <Button
            asChild
            className="mt-10 bg-white text-black hover:bg-white/85 dark:bg-white dark:text-black dark:hover:bg-white/85"
            size="lg"
          >
            <Link to={isAuthenticated ? authenticatedEntryPoint : "/login"}>
              {isAuthenticated
                ? m.common_continue_work()
                : m.landing_cta_action()}
              <ArrowUpRight data-icon="inline-end" />
            </Link>
          </Button>
        </div>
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
  icon: ComponentType<{ className?: string }>;
} & ({ to: string; href?: never } | { href: string; to?: never });

const featureTileGridStyle: CSSProperties = {
  backgroundImage: `
    linear-gradient(to right, var(--border) 1px, transparent 1px),
    linear-gradient(to bottom, var(--border) 1px, transparent 1px)
  `,
  backgroundSize: "20px 20px",
  backgroundPosition: "0 0, 0 0",
  maskImage: `
    repeating-linear-gradient(
      to right,
      black 0px,
      black 3px,
      transparent 3px,
      transparent 8px
    ),
    repeating-linear-gradient(
      to bottom,
      black 0px,
      black 3px,
      transparent 3px,
      transparent 8px
    ),
    radial-gradient(ellipse 100% 80% at 100% 0%, #000 50%, transparent 100%)
  `,
  WebkitMaskImage: `
    repeating-linear-gradient(
      to right,
      black 0px,
      black 3px,
      transparent 3px,
      transparent 8px
    ),
    repeating-linear-gradient(
      to bottom,
      black 0px,
      black 3px,
      transparent 3px,
      transparent 8px
    ),
    radial-gradient(ellipse 80% 80% at 100% 0%, #000 50%, transparent 90%)
  `,
  maskComposite: "intersect",
  WebkitMaskComposite: "source-in",
};

function FeatureTile({ item }: { item: FeatureTileItem }) {
  const content = (
    <>
      <div className="relative z-10">
        <div className="flex size-10 items-center justify-center rounded-lg bg-muted text-muted-foreground dark:bg-white/10 dark:text-white/80">
          <item.icon className="size-5" />
        </div>
        <h3 className="mt-5 text-lg font-medium tracking-normal">
          {item.title}
        </h3>
        <p className="mt-2 text-foreground/80">{item.description}</p>
      </div>
      <div
        className="pointer-events-none absolute inset-0 -top-px z-0"
        style={featureTileGridStyle}
      />
    </>
  );

  const className =
    "group relative min-w-0 overflow-hidden rounded-xl border bg-card p-6 text-left transition-colors hover:border-foreground/20 focus-visible:ring-3 focus-visible:ring-ring/30 focus-visible:outline-none dark:border-card-foreground/7";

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

function YellowShaderBackground() {
  const canvasRef = useRef<HTMLCanvasElement>(null);

  useEffect(() => {
    const canvas = canvasRef.current;
    const gl = canvas?.getContext("webgl", {
      alpha: false,
      antialias: false,
      depth: false,
      stencil: false,
    });

    if (!canvas || !gl) {
      return;
    }

    const vertexSource = `
      attribute vec2 a_position;
      varying vec2 v_uv;

      void main() {
        v_uv = a_position * 0.5 + 0.5;
        gl_Position = vec4(a_position, 0.0, 1.0);
      }
    `;
    const fragmentSource = `
      precision highp float;

      varying vec2 v_uv;
      uniform vec2 u_resolution;
      uniform float u_time;
      uniform vec2 u_mouse;

      float hash(vec2 p) {
        p = fract(p * vec2(123.34, 456.21));
        p += dot(p, p + 45.32);
        return fract(p.x * p.y);
      }

      float noise(vec2 p) {
        vec2 i = floor(p);
        vec2 f = fract(p);
        vec2 u = f * f * (3.0 - 2.0 * f);

        float a = hash(i);
        float b = hash(i + vec2(1.0, 0.0));
        float c = hash(i + vec2(0.0, 1.0));
        float d = hash(i + vec2(1.0, 1.0));

        return mix(mix(a, b, u.x), mix(c, d, u.x), u.y);
      }

      float fbm(vec2 p) {
        float value = 0.0;
        float amplitude = 0.5;

        for (int i = 0; i < 5; i++) {
          value += amplitude * noise(p);
          p = p * 2.02 + vec2(13.1, 7.7);
          amplitude *= 0.5;
        }

        return value;
      }

      void main() {
        vec2 uv = gl_FragCoord.xy / u_resolution.xy;
        vec2 p = uv * 2.0 - 1.0;
        p.x *= u_resolution.x / u_resolution.y;

        vec2 mouse = u_mouse;
        mouse.x *= u_resolution.x / u_resolution.y;

        float t = u_time * 0.18;
        float field = fbm(p * 1.45 + vec2(t, -t * 0.7));
        float ripples = sin((p.x * 1.35 - p.y * 0.7 + field * 1.9 + t * 2.0) * 2.2) * 0.5 + 0.5;

        vec2 glowCenter = vec2(0.58, 0.12) + mouse * 0.18;
        float glow = exp(-length(p - glowCenter) * 1.45);
        float softBand = smoothstep(-0.65, 0.85, p.x + p.y * 0.35);
        float energy = smoothstep(0.18, 1.0, field * 0.58 + ripples * 0.18 + glow * 0.86 + softBand * 0.22);

        vec3 base = vec3(0.018, 0.017, 0.014);
        vec3 shadowGold = vec3(0.22, 0.14, 0.025);
        vec3 amber = vec3(0.95, 0.62, 0.08);
        vec3 gold = vec3(1.0, 0.82, 0.24);

        vec3 color = mix(base, shadowGold, energy * 0.58);
        color += amber * pow(glow, 2.2) * 0.42;
        color += gold * pow(max(ripples * glow, 0.0), 2.4) * 0.22;

        float vignette = smoothstep(1.35, 0.12, length((uv - 0.5) * vec2(1.1, 0.95)));
        color *= 0.42 + vignette * 0.8;

        gl_FragColor = vec4(color, 1.0);
      }
    `;

    const createShader = (type: number, source: string) => {
      const shader = gl.createShader(type);

      if (!shader) {
        return null;
      }

      gl.shaderSource(shader, source);
      gl.compileShader(shader);

      if (!gl.getShaderParameter(shader, gl.COMPILE_STATUS)) {
        gl.deleteShader(shader);
        return null;
      }

      return shader;
    };
    const vertexShader = createShader(gl.VERTEX_SHADER, vertexSource);
    const fragmentShader = createShader(gl.FRAGMENT_SHADER, fragmentSource);

    if (!vertexShader || !fragmentShader) {
      return;
    }

    const program = gl.createProgram();

    if (!program) {
      return;
    }

    gl.attachShader(program, vertexShader);
    gl.attachShader(program, fragmentShader);
    gl.linkProgram(program);

    if (!gl.getProgramParameter(program, gl.LINK_STATUS)) {
      gl.deleteProgram(program);
      return;
    }

    const buffer = gl.createBuffer();

    if (!buffer) {
      gl.deleteProgram(program);
      return;
    }

    gl.bindBuffer(gl.ARRAY_BUFFER, buffer);
    gl.bufferData(
      gl.ARRAY_BUFFER,
      new Float32Array([-1, -1, 1, -1, -1, 1, -1, 1, 1, -1, 1, 1]),
      gl.STATIC_DRAW,
    );

    const positionLocation = gl.getAttribLocation(program, "a_position");
    const resolutionLocation = gl.getUniformLocation(program, "u_resolution");
    const timeLocation = gl.getUniformLocation(program, "u_time");
    const mouseLocation = gl.getUniformLocation(program, "u_mouse");
    const targetMouse = { x: 0, y: 0 };
    const mouse = { x: 0, y: 0 };
    let animationFrame = 0;
    let startTime = 0;

    const resize = () => {
      const ratio = Math.min(window.devicePixelRatio || 1, 2);
      const width = Math.max(1, Math.floor(canvas.clientWidth * ratio));
      const height = Math.max(1, Math.floor(canvas.clientHeight * ratio));

      if (canvas.width !== width || canvas.height !== height) {
        canvas.width = width;
        canvas.height = height;
      }

      gl.viewport(0, 0, width, height);
    };
    const handlePointerMove = (event: PointerEvent) => {
      targetMouse.x = (event.clientX / window.innerWidth) * 2 - 1;
      targetMouse.y = -(event.clientY / window.innerHeight) * 2 + 1;
    };
    const render = (time: number) => {
      if (startTime === 0) {
        startTime = time;
      }

      resize();
      mouse.x += (targetMouse.x - mouse.x) * 0.025;
      mouse.y += (targetMouse.y - mouse.y) * 0.025;

      gl.useProgram(program);
      gl.bindBuffer(gl.ARRAY_BUFFER, buffer);
      gl.enableVertexAttribArray(positionLocation);
      gl.vertexAttribPointer(positionLocation, 2, gl.FLOAT, false, 0, 0);
      gl.uniform2f(resolutionLocation, canvas.width, canvas.height);
      gl.uniform1f(timeLocation, (time - startTime) * 0.001);
      gl.uniform2f(mouseLocation, mouse.x, mouse.y);
      gl.drawArrays(gl.TRIANGLES, 0, 6);

      animationFrame = window.requestAnimationFrame(render);
    };

    window.addEventListener("resize", resize);
    window.addEventListener("pointermove", handlePointerMove);
    animationFrame = window.requestAnimationFrame(render);

    return () => {
      window.cancelAnimationFrame(animationFrame);
      window.removeEventListener("resize", resize);
      window.removeEventListener("pointermove", handlePointerMove);
      gl.deleteBuffer(buffer);
      gl.deleteProgram(program);
      gl.deleteShader(vertexShader);
      gl.deleteShader(fragmentShader);
    };
  }, []);

  return (
    <div className="pointer-events-none absolute inset-0 -z-10 bg-background">
      <canvas
        ref={canvasRef}
        className="absolute inset-0 h-full w-full opacity-0 dark:opacity-100"
        aria-hidden="true"
      />
      <div className="absolute inset-0 bg-[radial-gradient(circle_at_68%_44%,rgb(234_179_8/0.24),transparent_34%),linear-gradient(90deg,var(--background)_0%,rgb(255_255_255/0.62)_34%,rgb(234_179_8/0.1)_70%,var(--background)_100%)] dark:bg-[linear-gradient(90deg,var(--background)_0%,rgb(0_0_0/0.68)_28%,rgb(0_0_0/0.2)_64%,var(--background)_100%)]" />
      <div className="absolute inset-0 bg-[linear-gradient(180deg,var(--background)_0%,transparent_18%,transparent_78%,var(--background)_100%)]" />
    </div>
  );
}

function CompanySearchPreview() {
  return (
    <div className="relative mt-10 overflow-hidden rounded-xl border border-border bg-card sm:mt-12 sm:rounded-2xl dark:border-white/12 dark:bg-black/40">
      <div className="pointer-events-none absolute inset-0 bg-[radial-gradient(circle_at_72%_0%,rgb(234_179_8/0.16),transparent_32%)]" />
      <div className="relative overflow-hidden rounded-[inherit]">
        <img
          src="/landing-company-search.png"
          alt={m.common_company_search()}
          className="block aspect-[2160/1468] w-full object-cover"
          loading="eager"
        />
      </div>
    </div>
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
