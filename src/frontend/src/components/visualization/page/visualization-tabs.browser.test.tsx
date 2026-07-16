import { expect, test, vi } from "vitest";
import { render } from "vitest-browser-react";
import { SortIndicator } from "@/lib/api/proto";
import { m } from "@/paraglide/messages.js";
import { getVisualizationCopy } from "./visualization-model";
import { VisualizationTabs } from "./visualization-tabs";

const mocks = vi.hoisted(() => ({
  access: {
    data: {
      flags: [
        {
          indicator: 9,
          accessible: true,
        },
      ],
    },
    dataUpdatedAt: 1,
    errorUpdatedAt: 0,
    fetchStatus: "idle",
    isError: false,
    isFetching: false,
    refetch: vi.fn(),
    status: "success",
  },
}));

vi.mock("@/lib/auth-context", () => ({
  useAuth: () => ({
    isAdmin: true,
    sessionRevision: 1,
    user: { username: "admin", roles: [2], regions: [] },
  }),
}));

vi.mock("@/lib/api/indicators/risk-indicators", () => ({
  useIndicatorAccessFlags: () => mocks.access,
}));

vi.mock("@/lib/api/visualization", () => ({
  useIndicatorsByYear: () => ({ data: { indicators: [] } }),
  useMarketStats: () => ({ data: { years: [] } }),
}));

vi.mock("./overview-tab", () => ({ OverviewTab: () => null }));
vi.mock("./methods-tab", () => ({ MethodsTab: () => null }));
vi.mock("./networks-tab", () => ({ NetworksTab: () => null }));
vi.mock("./regions-tab", () => ({ RegionsTab: () => null }));
vi.mock("./risk-tab", () => ({
  RiskTab: ({ access }: { access: { flags?: Array<{ indicator: number }> } }) =>
    access.flags?.some(
      (flag) => flag.indicator === SortIndicator.SEASONAL_YEAR_END_SPIKE,
    ) ? (
      <div>protected-series-mounted</div>
    ) : null,
}));

test("retained access metadata fails closed during refetch and background error", async () => {
  const copy = getVisualizationCopy();
  const screen = await render(
    <VisualizationTabs
      activeTab="risk"
      copy={copy}
      currentYear={2026}
      onTabChange={() => undefined}
      showCurrentYear
    />,
  );

  await expect
    .element(screen.getByText("protected-series-mounted"))
    .toBeInTheDocument();

  mocks.access.fetchStatus = "fetching";
  mocks.access.isFetching = true;
  await screen.rerender(
    <VisualizationTabs
      activeTab="risk"
      copy={copy}
      currentYear={2026}
      onTabChange={() => undefined}
      showCurrentYear
    />,
  );
  expect(document.body.textContent).not.toContain("protected-series-mounted");

  mocks.access.fetchStatus = "idle";
  mocks.access.isError = true;
  mocks.access.isFetching = false;
  mocks.access.status = "error";
  await screen.rerender(
    <VisualizationTabs
      activeTab="risk"
      copy={copy}
      currentYear={2026}
      onTabChange={() => undefined}
      showCurrentYear
    />,
  );
  expect(document.body.textContent).not.toContain("protected-series-mounted");
  await expect
    .element(screen.getByText(m.visualization_access_error_title()))
    .toBeInTheDocument();
});
