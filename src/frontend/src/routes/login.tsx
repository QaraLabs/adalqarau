import { createFileRoute, Link, redirect } from "@tanstack/react-router";
import * as z from "zod";
import { BrandLockup } from "@/components/brand-mark";
import { LanguageSwitcher } from "@/components/language-switcher";
import { LoginForm } from "@/components/login-form";
import ThemeToggle from "@/components/theme-toggle";
import { currentSessionQueryOptions } from "@/lib/api/auth";
import { resolveAuthRedirect, safeRedirectPath } from "@/lib/auth-redirect";
import { pageHead } from "@/lib/page-title";
import { m } from "@/paraglide/messages.js";

export const Route = createFileRoute("/login")({
  head: () => pageHead(m.common_sign_in()),
  validateSearch: z.object({
    // Page the user tried to open before sign-in; validated before use.
    redirect: z.string().optional().catch(undefined),
  }),
  beforeLoad: async ({ context, search }) => {
    const session = await context.queryClient.ensureQueryData({
      ...currentSessionQueryOptions(),
      revalidateIfStale: true,
    });
    if (session.user) {
      throw redirect({ href: resolveAuthRedirect(search.redirect) });
    }
  },
  component: LoginPage,
});

function LoginPage() {
  const { redirect: redirectTo } = Route.useSearch();

  return (
    <div className="flex min-h-svh flex-col bg-background">
      <header className="flex h-16 items-center justify-between gap-4 px-4 sm:px-6">
        <Link
          to="/"
          className="rounded-md focus-visible:ring-3 focus-visible:ring-ring/30 focus-visible:outline-none"
        >
          <BrandLockup />
        </Link>
        <div className="flex items-center gap-2">
          <ThemeToggle />
          <LanguageSwitcher />
        </div>
      </header>

      <main className="flex flex-1 items-center justify-center px-4 pt-8 pb-24">
        <LoginForm
          className="w-full max-w-sm"
          redirectTo={safeRedirectPath(redirectTo)}
        />
      </main>
    </div>
  );
}
