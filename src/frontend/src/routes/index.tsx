import type { ComponentType } from "react";
import { createFileRoute, Link } from "@tanstack/react-router";
import {
  ArrowRight,
  BarChart3,
  BadgeAlert,
  Building2,
  Download,
  FileSearch,
  ShieldCheck,
} from "lucide-react";
import { useEffect, useRef } from "react";
import { LanguageSwitcher } from "@/components/language-switcher";
import ThemeToggle from "@/components/theme-toggle";
import { Button } from "@/components/ui/button";
import { currentSessionQueryOptions } from "@/lib/api/auth";
import { useAuth } from "@/lib/auth-context";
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
                <p className="mt-5 max-w-2xl text-base leading-8 text-muted-foreground sm:text-lg lg:text-2xl">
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
                </div>
              </div>

              <CompanySearchPreview />
            </div>
          </section>
        </div>
      </div>

      <div className="bg-background px-3 py-4 sm:px-4 lg:px-6">
        <section className="mx-auto max-w-7xl overflow-hidden rounded-xl px-4 py-16 text-white shadow-2xl shadow-black/10 sm:px-8 sm:py-20 lg:px-12 lg:py-24">
          <div className="mx-auto flex max-w-4xl flex-col items-center gap-4 text-center">
            <h2 className="text-3xl leading-tight font-semibold tracking-tight text-balance sm:text-5xl">
              {m.landing_sections_description()}
            </h2>
          </div>

          <div className="mt-12 grid gap-4 md:grid-cols-2 xl:grid-cols-3">
            {featureTiles.map((item) => (
              <FeatureTile key={item.title} item={item} />
            ))}
          </div>
        </section>
      </div>

      <LandingCta
        authenticatedEntryPoint={authenticatedEntryPoint}
        isAuthenticated={isAuthenticated}
      />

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

function LandingCta({
  authenticatedEntryPoint,
  isAuthenticated,
}: {
  authenticatedEntryPoint: "/home" | "/visualization";
  isAuthenticated: boolean;
}) {
  return (
    <section className="px-3 py-6 sm:px-4 lg:px-6">
      <div className="mx-auto max-w-7xl overflow-hidden px-6 py-20 text-center text-white sm:px-10 sm:py-24 lg:py-28">
        <div className="mx-auto flex max-w-3xl flex-col items-center">
          <h2 className="text-3xl leading-tight font-semibold tracking-tight text-balance sm:text-5xl lg:text-6xl">
            {m.login_flow_description()}
          </h2>
          <p className="mt-6 max-w-2xl text-base leading-7 text-white/58 sm:text-xl sm:leading-8">
            {m.landing_analytics_public_research_note()}
          </p>
          <div className="mt-10">
            <Button asChild size="lg" className="rounded-lg">
              <Link to={isAuthenticated ? authenticatedEntryPoint : "/login"}>
                {isAuthenticated
                  ? m.common_continue_work()
                  : m.common_go_to_login()}
                <ArrowRight data-icon="inline-end" />
              </Link>
            </Button>
          </div>
        </div>
      </div>
    </section>
  );
}

type FeatureTileItem = {
  title: string;
  description: string;
  icon: ComponentType<{ className?: string }>;
} & ({ to: string; href?: never } | { href: string; to?: never });

function FeatureTile({ item }: { item: FeatureTileItem }) {
  const content = (
    <>
      <div className="pointer-events-none absolute inset-0 bg-[linear-gradient(to_right,rgb(255_255_255/0.055)_1px,transparent_1px),linear-gradient(to_bottom,rgb(255_255_255/0.045)_1px,transparent_1px)] bg-[size:28px_28px] opacity-70" />
      <div className="pointer-events-none absolute inset-0 bg-[radial-gradient(circle_at_16%_18%,rgb(255_255_255/0.13),transparent_18%),linear-gradient(to_bottom,transparent_0%,rgb(0_0_0/0.78)_92%)]" />
      <div className="relative z-10 flex min-h-[260px] flex-col p-7 sm:min-h-[280px]">
        <div className="flex items-start justify-between gap-4">
          <div className="flex size-10 items-center justify-center rounded-lg bg-white/10 text-white ring-1 ring-white/10">
            <item.icon className="size-5" />
          </div>
          <ArrowRight className="size-5 text-white/70" />
        </div>
        <div className="mt-16 min-w-0">
          <h3 className="line-clamp-2 text-xl leading-7 font-semibold tracking-tight">
            {item.title}
          </h3>
          <p className="mt-5 line-clamp-2 min-h-16 text-lg leading-8 text-white/55">
            {item.description}
          </p>
        </div>
      </div>
    </>
  );

  const className =
    "group relative min-w-0 overflow-hidden rounded-xl border border-white/10 bg-[#151515] text-left transition-colors hover:border-white/20 hover:bg-[#181818] focus-visible:ring-3 focus-visible:ring-white/20 focus-visible:outline-none";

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
        className="absolute inset-0 h-full w-full"
        aria-hidden="true"
      />
      <div className="absolute inset-0 bg-[linear-gradient(90deg,var(--background)_0%,rgb(0_0_0/0.68)_28%,rgb(0_0_0/0.2)_64%,var(--background)_100%)]" />
      <div className="absolute inset-0 bg-[linear-gradient(180deg,var(--background)_0%,transparent_18%,transparent_78%,var(--background)_100%)]" />
    </div>
  );
}

function CompanySearchPreview() {
  return (
    <div className="relative mt-10 overflow-hidden rounded-xl border border-white/12 bg-black/40 shadow-2xl shadow-black/25 sm:mt-12 sm:rounded-2xl">
      <div className="pointer-events-none absolute inset-0 bg-[radial-gradient(circle_at_72%_0%,rgb(234_179_8/0.16),transparent_32%)]" />
      <div className="relative overflow-hidden rounded-[inherit]">
        <img
          src="/landing-company-search.png"
          alt={m.common_company_search()}
          className="block aspect-[2304/1524] w-full object-cover"
          loading="eager"
        />
      </div>
    </div>
  );
}
