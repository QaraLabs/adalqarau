import type * as ReactRouter from "@tanstack/react-router";
import type { ReactNode } from "react";
import { create } from "@bufbuild/protobuf";
import {
  GetIndicatorsByYearResponseSchema,
  GetMarketStatsResponseSchema,
} from "@proto/visualization/v1/visualization_pb";
import { expect, test, vi } from "vitest";
import { render } from "vitest-browser-react";
import { Tabs } from "@/components/ui/tabs";
import { Region, SortIndicator } from "@/lib/api/proto";
import type {
  useIndicatorsByYear,
  useMarketStats,
} from "@/lib/api/visualization";
import { CONCRETE_REGIONS } from "@/lib/bindings";
import type { VisualizationAccess } from "./visualization-access";
import { RiskTab } from "./risk-tab";
import { getVisualizationCopy } from "./visualization-model";

vi.mock("@tanstack/react-router", async (importOriginal) => ({
  ...(await importOriginal<typeof ReactRouter>()),
  Link: ({ children }: { children: ReactNode }) => (
    <a href="#indicator">{children}</a>
  ),
}));

const publishedIndicators = [
  "SEASONAL_YEAR_END_SPIKE",
  "DUPLICATE_PLAN_COSTS",
  "UNIT_QUANTITY_ANOMALIES",
] as const;

const indicatorsByYear = create(GetIndicatorsByYearResponseSchema, {
  indicators: [
    "CONTRACT_SUM_INCREASE",
    ...publishedIndicators,
    "FUTURE_UNCLASSIFIED_INDICATOR",
  ].map((indicator, index) => ({
    indicator,
    label: indicator,
    years: [{ year: 2025, count: BigInt(index + 1) }],
  })),
});
const marketStats = create(GetMarketStatsResponseSchema, {
  years: [
    {
      year: 2025,
      contractCount: 100n,
      contracts10mCount: 100n,
      directContractsCount: 100n,
      items100kCount: 100n,
      uniquePairsCount: 100n,
    },
  ],
});
const allFlags = [
  SortIndicator.SEASONAL_YEAR_END_SPIKE,
  SortIndicator.DUPLICATE_PLAN_COSTS,
  SortIndicator.UNIT_QUANTITY_ANOMALIES,
].map((indicator) => ({ indicator, accessible: true }));

async function renderRiskTab(access: VisualizationAccess) {
  const copy = getVisualizationCopy();
  const screen = await render(
    <div className="w-[1200px]">
      <Tabs value="risk">
        <RiskTab
          access={access}
          copy={copy}
          currentYear={2026}
          indicatorsByYearQuery={
            {
              data: indicatorsByYear,
              isLoading: false,
            } as unknown as ReturnType<typeof useIndicatorsByYear>
          }
          marketQuery={
            {
              data: marketStats,
              isLoading: false,
            } as unknown as ReturnType<typeof useMarketStats>
          }
          showCurrentYear
        />
      </Tabs>
    </div>,
  );

  return { copy, screen };
}

test.each([
  { name: "empty unrestricted scope", regions: [] },
  { name: "explicit complete region list", regions: CONCRETE_REGIONS },
])(
  "an enabled admin with $name sees every published visualization series",
  async ({ regions }) => {
    const { copy, screen } = await renderRiskTab({
      isAdmin: true,
      flags: allFlags,
      regions,
    });

    for (const indicator of publishedIndicators) {
      await expect
        .element(
          screen.getByRole("button", { name: copy.indicators[indicator] }),
        )
        .toBeInTheDocument();
    }
    expect(document.body.textContent).not.toContain(
      "FUTURE_UNCLASSIFIED_INDICATOR",
    );
  },
);

test.each([
  {
    name: "non-admin",
    access: { isAdmin: false, flags: allFlags, regions: [] },
  },
  {
    name: "admin without flags",
    access: { isAdmin: true, flags: [], regions: [] },
  },
  {
    name: "region-scoped admin",
    access: {
      isAdmin: true,
      flags: allFlags,
      regions: [Region.ASTANA],
    },
  },
])("published rows render for $name", async ({ access }) => {
  const { copy, screen } = await renderRiskTab(access);

  await expect
    .element(
      screen.getByRole("button", {
        name: copy.indicators.CONTRACT_SUM_INCREASE,
      }),
    )
    .toBeInTheDocument();
  for (const indicator of publishedIndicators) {
    await expect
      .element(screen.getByRole("button", { name: copy.indicators[indicator] }))
      .toBeInTheDocument();
  }
  expect(document.body.textContent).not.toContain(
    "FUTURE_UNCLASSIFIED_INDICATOR",
  );
});
