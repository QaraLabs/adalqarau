import type { CSSProperties } from "react";
import { createFileRoute, Link, redirect } from "@tanstack/react-router";
import { useEffect, useRef } from "react";
import { LanguageSwitcher } from "@/components/language-switcher";
import ThemeToggle from "@/components/theme-toggle";
import { Button } from "@/components/ui/button";
import {
  getCurrentSessionFn,
  getGoogleAuthUrl,
  isViewerOnlyUser,
  useCompleteGoogleLogin,
} from "@/lib/api/auth";
import logoUrl from "@/logo.svg";
import { m } from "@/paraglide/messages.js";

export const Route = createFileRoute("/login")({
  beforeLoad: async () => {
    const session = await getCurrentSessionFn();
    if (session.user) {
      throw redirect({
        to: isViewerOnlyUser(session.user) ? "/visualization" : "/home",
      });
    }
  },
  component: LoginPage,
});

const loginCardGridStyle: CSSProperties = {
  backgroundImage: `
    linear-gradient(to right, color-mix(in srgb, var(--card-foreground) 8%, transparent) 1px, transparent 1px),
    linear-gradient(to bottom, color-mix(in srgb, var(--card-foreground) 8%, transparent) 1px, transparent 1px)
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
    radial-gradient(ellipse 70% 50% at 50% 0%, #000 60%, transparent 100%)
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
    radial-gradient(ellipse 70% 50% at 50% 0%, #000 60%, transparent 100%)
  `,
  maskComposite: "intersect",
  WebkitMaskComposite: "source-in",
};

function LoginPage() {
  const completeGoogleLogin = useCompleteGoogleLogin();
  const didStartCallback = useRef(false);

  useEffect(() => {
    const params = new URLSearchParams(window.location.search);
    if (params.get("auth") === "callback" && !didStartCallback.current) {
      didStartCallback.current = true;
      completeGoogleLogin.mutate();
    }
  }, [completeGoogleLogin]);

  const isCompleting = completeGoogleLogin.isPending;

  return (
    <main className="relative flex min-h-svh items-center justify-center bg-muted/70 p-4">
      <div className="absolute top-4 right-4 z-10 flex items-center gap-2">
        <ThemeToggle />
        <LanguageSwitcher />
      </div>

      <div className="relative w-full max-w-sm overflow-hidden rounded-xl border bg-card px-8 py-8 shadow-lg/5 dark:shadow-xl">
        <div
          className="absolute inset-0 -top-px -left-px z-0"
          style={loginCardGridStyle}
        />

        <div className="relative isolate flex flex-col items-center">
          <Link
            to="/"
            className="flex items-center gap-2 text-base font-medium"
          >
            <img src={logoUrl} alt="" className="size-9 rounded-lg" />
            <span>AdalQarau</span>
          </Link>

          <p className="mt-4 text-xl font-medium">{m.login_card_title()}</p>
          <p className="mt-2 text-center text-sm text-muted-foreground">
            {m.login_card_description()}
          </p>

          <Button
            type="button"
            className="mt-8 w-full gap-3 bg-white text-black shadow-sm ring-1 ring-black/10 hover:bg-white/90 dark:bg-white dark:text-black dark:hover:bg-white/90"
            disabled={isCompleting}
            onClick={() => {
              window.location.assign(getGoogleAuthUrl());
            }}
          >
            <GoogleLogo />
            {isCompleting ? m.login_submitting() : "Google"}
          </Button>

          <div className="mt-5 w-full space-y-5">
            <Button asChild variant="outline" className="w-full">
              <Link to="/">{m.login_back_home_button()}</Link>
            </Button>
            <p className="text-center text-sm text-muted-foreground">
              {m.login_access_help()}
            </p>
          </div>
        </div>
      </div>
    </main>
  );
}

function GoogleLogo() {
  return (
    <svg
      className="inline-block size-4 shrink-0"
      fill="none"
      viewBox="0 0 16 16"
      xmlns="http://www.w3.org/2000/svg"
      aria-hidden="true"
    >
      <g clipPath="url(#google-logo-clip)">
        <path
          d="M15.6823 8.18368C15.6823 7.63986 15.6382 7.0931 15.5442 6.55811H7.99829V9.63876H12.3194C12.1401 10.6323 11.564 11.5113 10.7203 12.0698V14.0687H13.2983C14.8122 12.6753 15.6823 10.6176 15.6823 8.18368Z"
          fill="#4285F4"
        />
        <path
          d="M7.99812 16C10.1558 16 11.9753 15.2915 13.3011 14.0687L10.7231 12.0698C10.0058 12.5578 9.07988 12.8341 8.00106 12.8341C5.91398 12.8341 4.14436 11.426 3.50942 9.53296H0.849121V11.5936C2.2072 14.295 4.97332 16 7.99812 16Z"
          fill="#34A853"
        />
        <path
          d="M3.50665 9.53295C3.17154 8.53938 3.17154 7.4635 3.50665 6.46993V4.4093H0.849292C-0.285376 6.66982 -0.285376 9.33306 0.849292 11.5936L3.50665 9.53295Z"
          fill="#FBBC04"
        />
        <path
          d="M7.99812 3.16589C9.13867 3.14825 10.241 3.57743 11.067 4.36523L13.3511 2.0812C11.9048 0.723121 9.98526 -0.0235266 7.99812 -0.0000102057C4.97332 -0.0000102057 2.2072 1.70493 0.849121 4.40932L3.50648 6.46995C4.13848 4.57394 5.91104 3.16589 7.99812 3.16589Z"
          fill="#EA4335"
        />
      </g>
      <defs>
        <clipPath id="google-logo-clip">
          <rect fill="white" height="16" width="15.6825" />
        </clipPath>
      </defs>
    </svg>
  );
}
