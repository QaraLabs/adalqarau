import type { CSSProperties } from "react";
import { createFileRoute, Link, redirect } from "@tanstack/react-router";
import { useEffect, useRef } from "react";
import { LanguageSwitcher } from "@/components/language-switcher";
import ThemeToggle from "@/components/theme-toggle";
import { Button } from "@/components/ui/button";
import { env } from "@/env";
import {
  getCurrentSessionFn,
  isViewerOnlyUser,
  useGoogleCredentialLogin,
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
  const googleLogin = useGoogleCredentialLogin();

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

          <GoogleSignInButton
            disabled={googleLogin.isPending}
            onCredential={googleLogin.mutate}
          />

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

type GoogleCredentialResponse = { credential?: string };

type GoogleIdentityServices = {
  accounts: {
    id: {
      initialize: (options: {
        client_id: string;
        callback: (response: GoogleCredentialResponse) => void;
      }) => void;
      renderButton: (
        parent: HTMLElement,
        options: Record<string, string | number>,
      ) => void;
    };
  };
};

declare global {
  interface Window {
    google?: GoogleIdentityServices;
  }
}

function GoogleSignInButton({
  disabled,
  onCredential,
}: {
  disabled: boolean;
  onCredential: (credential: string) => void;
}) {
  const containerRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    let cancelled = false;
    const render = () => {
      if (cancelled || !window.google || !containerRef.current) {
        return;
      }
      window.google.accounts.id.initialize({
        client_id: env.VITE_GOOGLE_CLIENT_ID,
        callback: (response) => {
          if (response.credential) {
            onCredential(response.credential);
          }
        },
      });
      containerRef.current.replaceChildren();
      window.google.accounts.id.renderButton(containerRef.current, {
        type: "standard",
        theme: "outline",
        size: "large",
        text: "continue_with",
        shape: "rectangular",
        width: 320,
      });
    };

    const existing = document.querySelector<HTMLScriptElement>(
      'script[src="https://accounts.google.com/gsi/client"]',
    );
    if (existing) {
      if (window.google) {
        render();
      } else {
        existing.addEventListener("load", render, { once: true });
      }
    } else {
      const script = document.createElement("script");
      script.src = "https://accounts.google.com/gsi/client";
      script.async = true;
      script.addEventListener("load", render, { once: true });
      document.head.append(script);
    }

    return () => {
      cancelled = true;
      existing?.removeEventListener("load", render);
    };
  }, [onCredential]);

  return (
    <div
      className={disabled ? "pointer-events-none mt-8 opacity-60" : "mt-8"}
      aria-busy={disabled}
      ref={containerRef}
    />
  );
}
