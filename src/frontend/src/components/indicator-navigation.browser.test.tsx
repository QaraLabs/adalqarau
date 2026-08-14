import type { ReactNode } from "react";
import { expect, test, vi } from "vitest";
import { render } from "vitest-browser-react";
import { CommandPalette } from "@/components/command-palette";
import { AppHeader } from "@/components/layout/header";
import { AppSidebar } from "@/components/layout/sidebar";
import { SidebarProvider } from "@/components/ui/sidebar";
import { TooltipProvider } from "@/components/ui/tooltip";
import { m } from "@/paraglide/messages.js";

const mocks = vi.hoisted(() => ({
  location: {
    pathname: "/indicators/roadmap-signals",
    search: { indicator: "shared_supplier_contacts" },
  },
  navigate: vi.fn(),
}));

vi.mock("@tanstack/react-router", () => ({
  Link: ({
    children,
    search,
    to,
  }: {
    children: ReactNode;
    search?: { indicator?: string };
    to: string;
  }) => (
    <a
      href={`${to}${search?.indicator ? `?indicator=${search.indicator}` : ""}`}
    >
      {children}
    </a>
  ),
  useNavigate: () => mocks.navigate,
  useRouterState: ({ select }: { select: (state: unknown) => unknown }) =>
    select({ location: mocks.location }),
}));

vi.mock("@/lib/auth-context", () => ({
  useAuth: () => ({
    isAdmin: true,
    user: { username: "admin", roles: [2], regions: [] },
  }),
}));

vi.mock("@/lib/hooks/use-mobile", () => ({ useIsMobile: () => false }));

vi.mock("@/components/language-switcher", () => ({
  LanguageSwitcher: () => null,
}));

vi.mock("@/components/theme-toggle", () => ({ default: () => null }));

vi.mock("@/lib/api/indicators/risk-indicators", () => ({
  useIndicatorAccessFlags: () => ({
    data: {
      flags: Array.from({ length: 20 }, (_, indicator) => ({
        indicator: indicator + 1,
        accessible: true,
      })),
    },
    fetchStatus: "idle",
    status: "success",
  }),
}));

test("sidebar renders nine catalog-driven New badges", async () => {
  const screen = await render(
    <TooltipProvider>
      <SidebarProvider>
        <AppSidebar />
      </SidebarProvider>
    </TooltipProvider>,
  );

  await expect.element(screen.getByTestId("new-badge").all()[0]).toBeVisible();
  expect(screen.getByTestId("new-badge").all()).toHaveLength(9);
});

test("command palette renders nine catalog-driven New badges", async () => {
  const screen = await render(<CommandPalette />);

  document.dispatchEvent(
    new KeyboardEvent("keydown", { key: "k", ctrlKey: true, bubbles: true }),
  );

  await expect.element(screen.getByRole("dialog")).toBeVisible();
  expect(screen.getByTestId("new-badge").all()).toHaveLength(9);
});

test("header resolves the selected roadmap title and New badge", async () => {
  const screen = await render(
    <SidebarProvider>
      <AppHeader />
    </SidebarProvider>,
  );

  await expect
    .element(screen.getByRole("heading"))
    .toHaveTextContent(
      m.suspicious_contracts_factor_shared_supplier_contacts(),
    );
  await expect.element(screen.getByTestId("new-badge")).toBeVisible();
});
