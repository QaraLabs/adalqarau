import { createFileRoute, Outlet, redirect } from "@tanstack/react-router";
import { Newspaper, Send } from "lucide-react";
import { AppNav } from "@/components/layout/app-nav";
import { RouteError } from "@/components/route-error";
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
  const linkClassName =
    "flex items-center gap-2 rounded-lg px-3 py-2 text-sm text-muted-foreground transition-colors hover:bg-accent hover:text-foreground";

  return (
    <footer className="mx-auto w-full max-w-[1600px] px-4 py-3 lg:px-8">
      <div className="flex min-h-[52px] flex-wrap items-center justify-between gap-4">
        <nav className="flex flex-wrap items-center gap-2">
          <FooterExternalLink
            href="https://t.me/daca_news"
            className={linkClassName}
          >
            <Newspaper className="h-4 w-4" />
            <span>{m.common_news()}</span>
          </FooterExternalLink>
          <FooterExternalLink
            href="https://t.me/daca_news_chat"
            className={linkClassName}
          >
            <span>{m.common_support()}</span>
          </FooterExternalLink>
          <FooterExternalLink
            href="https://t.me/daca_info_bot"
            className={linkClassName}
          >
            <Send className="h-4 w-4" />
            <span>Telegram</span>
          </FooterExternalLink>
        </nav>
        <p className="text-xs text-muted-foreground">{m.footer_tagline()}</p>
      </div>
    </footer>
  );
}

function FooterExternalLink({
  children,
  className,
  href,
}: {
  children: React.ReactNode;
  className?: string;
  href: string;
}) {
  return (
    <a
      href={href}
      target="_blank"
      rel="noopener noreferrer"
      className={className}
    >
      {children}
    </a>
  );
}
