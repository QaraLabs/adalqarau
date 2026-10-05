import { Link, Outlet } from "@tanstack/react-router";
import { FlaskConical } from "lucide-react";
import { LanguageSwitcher } from "@/components/language-switcher";
import ThemeToggle from "@/components/theme-toggle";
import { useLocale } from "@/lib/locale-context";
import { m } from "@/paraglide/messages.js";
import { LAB_METHODS, LabBanner } from "./lab-page";

export function LabLayout() {
  // Subscribes the lab to locale changes.
  useLocale();
  return (
    <main className="min-h-dvh bg-background text-foreground">
      <header className="border-b border-border bg-background">
        <div className="mx-auto flex h-16 max-w-6xl items-center justify-between gap-4 px-4 sm:px-6 lg:px-8">
          <Link
            to="/lab"
            className="flex min-w-0 items-center gap-2 rounded-md font-semibold focus-visible:ring-[3px] focus-visible:ring-ring/50 focus-visible:outline-none"
          >
            <FlaskConical aria-hidden className="size-5 shrink-0" />
            <span className="truncate">{m.lab_title()}</span>
          </Link>
          <div className="flex shrink-0 items-center gap-2">
            <ThemeToggle />
            <LanguageSwitcher />
          </div>
        </div>
      </header>
      <div className="mx-auto flex w-full max-w-6xl flex-col gap-6 px-4 py-6 sm:px-6 lg:px-8">
        <LabBanner />
        <nav aria-label={m.lab_nav_label()} className="-mx-1 overflow-x-auto">
          <ul className="flex w-max gap-1 px-1 pb-1">
            <li>
              <LabNavLink to="/lab" exact>
                {m.lab_nav_overview()}
              </LabNavLink>
            </li>
            {LAB_METHODS.map((method) => (
              <li key={method.code}>
                <LabNavLink to={method.to}>
                  {method.code} {method.title()}
                </LabNavLink>
              </li>
            ))}
          </ul>
        </nav>
        <Outlet />
      </div>
    </main>
  );
}

function LabNavLink({
  to,
  exact = false,
  children,
}: {
  to: "/lab" | (typeof LAB_METHODS)[number]["to"];
  exact?: boolean;
  children: React.ReactNode;
}) {
  return (
    <Link
      to={to}
      activeOptions={{ exact }}
      className="block rounded-lg px-3 py-1.5 text-sm whitespace-nowrap text-muted-foreground transition-colors hover:bg-muted hover:text-foreground focus-visible:ring-[3px] focus-visible:ring-ring/50 focus-visible:outline-none data-[status=active]:bg-muted data-[status=active]:font-medium data-[status=active]:text-foreground"
    >
      {children}
    </Link>
  );
}
