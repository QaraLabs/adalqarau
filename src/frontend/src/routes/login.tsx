import { createFileRoute, Link, redirect } from "@tanstack/react-router";
import { ArrowLeft, Network, ShieldAlert, Workflow } from "lucide-react";
import { useEffect, useRef } from "react";
import { LanguageSwitcher } from "@/components/language-switcher";
import ThemeToggle from "@/components/theme-toggle";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import {
  getCurrentSessionFn,
  getGoogleAuthUrl,
  isViewerOnlyUser,
  useCompleteGoogleLogin,
} from "@/lib/api/auth";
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
    <main className="min-h-dvh bg-background">
      <div className="mx-auto grid min-h-dvh max-w-[92rem] gap-6 px-5 py-5 sm:px-8 lg:grid-cols-[minmax(0,1fr)_440px]">
        <section className="surface-glass flex flex-col justify-between rounded-[2rem] p-6 sm:p-8 lg:p-10">
          <div className="flex items-center justify-between gap-4">
            <Link to="/" className="flex items-center gap-3">
              <div className="flex size-11 items-center justify-center rounded-2xl bg-primary text-primary-foreground">
                <ShieldAlert />
              </div>
              <div>
                <span className="text-lg font-semibold tracking-tight">
                  AdalQarau
                </span>
                <p className="text-sm text-muted-foreground">
                  {m.app_short_description()}
                </p>
              </div>
            </Link>
            <div className="flex items-center gap-2">
              <ThemeToggle />
              <LanguageSwitcher />
            </div>
          </div>

          <div className="flex max-w-2xl flex-col gap-6">
            <div className="flex flex-col gap-4">
              <p className="text-xs font-medium tracking-[0.18em] text-muted-foreground uppercase">
                {m.login_eyebrow()}
              </p>
              <h1 className="font-display text-4xl font-semibold tracking-tight text-balance sm:text-5xl">
                {m.login_hero_title()}
              </h1>
              <p className="max-w-xl text-base leading-8 text-muted-foreground">
                {m.login_hero_description()}
              </p>
            </div>

            <div className="grid gap-4 sm:grid-cols-2">
              <Card size="sm">
                <CardContent className="flex flex-col gap-3 pt-1">
                  <div className="flex size-10 items-center justify-center rounded-2xl bg-secondary text-foreground">
                    <Workflow />
                  </div>
                  <div className="flex flex-col gap-1">
                    <p className="font-medium">{m.login_flow_title()}</p>
                    <p className="text-sm leading-6 text-muted-foreground">
                      {m.login_flow_description()}
                    </p>
                  </div>
                </CardContent>
              </Card>
              <Card size="sm">
                <CardContent className="flex flex-col gap-3 pt-1">
                  <div className="flex size-10 items-center justify-center rounded-2xl bg-secondary text-foreground">
                    <Network />
                  </div>
                  <div className="flex flex-col gap-1">
                    <p className="font-medium">{m.login_network_title()}</p>
                    <p className="text-sm leading-6 text-muted-foreground">
                      {m.login_network_description()}
                    </p>
                  </div>
                </CardContent>
              </Card>
            </div>
          </div>

          <div className="flex flex-wrap items-center gap-4 text-xs text-muted-foreground">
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
          </div>
        </section>

        <div className="flex items-center justify-center">
          <Card className="w-full max-w-md">
            <CardHeader className="gap-4">
              <Link
                to="/"
                className="inline-flex items-center gap-2 text-sm text-muted-foreground transition-colors hover:text-foreground"
              >
                <ArrowLeft />
                {m.common_back_home()}
              </Link>
              <div className="flex flex-col gap-2">
                <CardTitle className="text-2xl">
                  {m.login_card_title()}
                </CardTitle>
                <CardDescription>{m.login_card_description()}</CardDescription>
              </div>
            </CardHeader>
            <CardContent className="flex flex-col gap-6">
              <Button asChild className="w-full" disabled={isCompleting}>
                <a href={getGoogleAuthUrl()}>
                  {isCompleting ? m.login_submitting() : "Google"}
                </a>
              </Button>
              <Button asChild variant="outline" className="w-full">
                <Link to="/">{m.login_back_home_button()}</Link>
              </Button>
              <p className="text-center text-xs leading-6 text-muted-foreground">
                {m.login_access_help()}
              </p>
            </CardContent>
          </Card>
        </div>
      </div>
    </main>
  );
}
