import { createFileRoute, Link, redirect } from "@tanstack/react-router";
import { LanguageSwitcher } from "@/components/language-switcher";
import { LoginForm } from "@/components/login-form";
import ThemeToggle from "@/components/theme-toggle";
import { getCurrentSessionFn, isViewerOnlyUser } from "@/lib/api/auth";
import logoUrl from "@/logo.svg";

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
  return (
    <main className="relative flex min-h-svh flex-col items-center justify-center gap-6 bg-muted p-6 md:p-10">
      <div className="absolute top-4 right-4 flex items-center gap-2">
        <ThemeToggle />
        <LanguageSwitcher />
      </div>

      <div className="flex w-full max-w-sm flex-col gap-6">
        <Link
          to="/"
          className="flex items-center gap-2 self-center font-medium"
        >
          <img src={logoUrl} alt="" className="size-7 rounded-md" />
          <span>AdalQarau</span>
        </Link>
        <LoginForm />
      </div>
    </main>
  );
}
