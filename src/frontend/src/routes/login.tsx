import { createFileRoute, Link, redirect } from "@tanstack/react-router";
import { BrandLockup } from "@/components/brand-mark";
import { LanguageSwitcher } from "@/components/language-switcher";
import { LoginForm } from "@/components/login-form";
import ThemeToggle from "@/components/theme-toggle";
import { getCurrentSessionFn } from "@/lib/api/auth";

export const Route = createFileRoute("/login")({
  beforeLoad: async () => {
    const session = await getCurrentSessionFn();
    if (session.user) {
      throw redirect({
        to: "/visualization",
      });
    }
  },
  component: LoginPage,
});

function LoginPage() {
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
        <LoginForm className="w-full max-w-sm" />
      </main>
    </div>
  );
}
