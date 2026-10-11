import { createFileRoute, Outlet, redirect } from "@tanstack/react-router";
import { Newspaper, Send } from "lucide-react";
import { AppNav } from "@/components/layout/app-nav";
import { RouteError } from "@/components/route-error";
import { Button } from "@/components/ui/button";
import {
  currentSessionQueryOptions,
  isParticipantOnlyUser,
} from "@/lib/api/auth";
import { m } from "@/paraglide/messages.js";

export const Route = createFileRoute("/_auth")({
  beforeLoad: async ({ context, location }) => {
    const session = await context.queryClient.ensureQueryData({
      ...currentSessionQueryOptions(),
      revalidateIfStale: true,
    });

    if (!session.user) {
      throw redirect({ to: "/login", search: { redirect: location.href } });
    }
    const participantOnly = isParticipantOnlyUser(session.user);
    if (
      participantOnly &&
      !["/account", "/faq"].some((path) => location.pathname.startsWith(path))
    ) {
      throw redirect({ to: "/account" });
    }
  },
  component: AuthLayout,
  errorComponent: (props) => <RouteError {...props} authenticated />,
});

function AuthLayout() {
  return (
    <div className="flex min-h-dvh flex-col bg-background">
      <AppNav />
      <main className="mx-auto flex w-full max-w-[1600px] min-w-0 flex-1 flex-col px-4 py-6 lg:px-8">
        <Outlet />
      </main>
      <AppFooter />
    </div>
  );
}

function AppFooter() {
  return (
    <footer className="mx-auto w-full max-w-[1600px] px-4 py-3 lg:px-8">
      <div className="flex flex-wrap items-center justify-between gap-4 border-t pt-3">
        <nav className="-ml-3 flex flex-wrap items-center gap-1">
          <FooterExternalLink href="https://t.me/daca_news">
            <Newspaper data-icon="inline-start" />
            {m.common_news()}
          </FooterExternalLink>
          <FooterExternalLink href="https://t.me/daca_news_chat">
            {m.common_support()}
          </FooterExternalLink>
          <FooterExternalLink href="https://t.me/daca_info_bot">
            <Send data-icon="inline-start" />
            Telegram
          </FooterExternalLink>
        </nav>
        <p className="text-xs text-muted-foreground">{m.footer_tagline()}</p>
      </div>
    </footer>
  );
}

function FooterExternalLink({
  children,
  href,
}: {
  children: React.ReactNode;
  href: string;
}) {
  return (
    <Button asChild variant="ghost" size="sm">
      <a href={href} target="_blank" rel="noopener noreferrer">
        {children}
      </a>
    </Button>
  );
}
