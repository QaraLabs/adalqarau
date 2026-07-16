import type * as ReactRouter from "@tanstack/react-router";
import type { ReactNode } from "react";
import { create } from "@bufbuild/protobuf";
import { GetIndicatorsByYearResponseSchema } from "@proto/visualization/v1/visualization_pb";
import { expect, test, vi } from "vitest";
import { render } from "vitest-browser-react";
import { Tabs } from "@/components/ui/tabs";
import { Region, SortIndicator } from "@/lib/api/proto";
import type { useIndicatorsByYear } from "@/lib/api/visualization";
import { RegionsTab } from "./regions-tab";
import { getVisualizationCopy } from "./visualization-model";

const mocks = vi.hoisted(() => ({ byRegionYears: [] as number[] }));

vi.mock("@tanstack/react-router", async (importOriginal) => ({
  ...(await importOriginal<typeof ReactRouter>()),
  Link: ({ children }: { children: ReactNode }) => (
    <a href="#region">{children}</a>
  ),
}));

vi.mock("@/lib/api/visualization", () => ({
  useIndicatorsByRegion: (year: number | undefined) => {
    if (year != null) mocks.byRegionYears.push(year);
    return {
      data: {
        regions: [
          {
            regionId: Region.ASTANA,
            regionName: "Astana",
            indicators: [
              {
                indicator: "CONTRACT_SUM_INCREASE",
                label: "Public",
                count: 1n,
              },
              {
                indicator: "SEASONAL_YEAR_END_SPIKE",
                label: "Protected allowed",
                count: 7n,
              },
            ],
          },
          {
            regionId: Region.ALMATY,
            regionName: "Almaty",
            indicators: [
              {
                indicator: "SEASONAL_YEAR_END_SPIKE",
                label: "Protected outside",
                count: 999n,
              },
            ],
          },
        ],
      },
      isLoading: false,
    };
  },
  useRegionalTrends: (regionId: number | undefined) => ({
    data:
      regionId === Region.ASTANA
        ? {
            regionId,
            regionName: "Astana",
            indicators: [
              {
                indicator: "SEASONAL_YEAR_END_SPIKE",
                label: "Protected allowed",
                years: [{ year: 2025, count: 7n }],
              },
            ],
            contracts10mByYears: [],
            directContractsByYears: [],
            items100kByYears: [],
            uniquePairsByYears: [],
          }
        : undefined,
    isLoading: false,
  }),
}));

test("scoped admin discovers a protected-only allowed-region year", async () => {
  const copy = getVisualizationCopy();
  const byYear = create(GetIndicatorsByYearResponseSchema, {
    indicators: [
      {
        indicator: "CONTRACT_SUM_INCREASE",
        label: "Public",
        years: [{ year: 2024, count: 1n }],
      },
    ],
  });
  const screen = await render(
    <Tabs value="regions">
      <RegionsTab
        access={{
          isAdmin: true,
          flags: [
            {
              indicator: SortIndicator.SEASONAL_YEAR_END_SPIKE,
              accessible: true,
            },
          ],
          regions: [Region.ASTANA],
        }}
        copy={copy}
        currentYear={2026}
        indicatorsByYearQuery={
          { data: byYear } as ReturnType<typeof useIndicatorsByYear>
        }
        showCurrentYear
      />
    </Tabs>,
  );

  expect(mocks.byRegionYears).toContain(2025);
  expect(document.body.textContent).not.toContain("Protected outside");
  await expect
    .element(screen.getByText(copy.regionalAnalysisSection))
    .toBeInTheDocument();
});
