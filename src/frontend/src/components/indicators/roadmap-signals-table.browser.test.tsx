import { create } from "@bufbuild/protobuf";
import { RoadmapSignalSchema } from "@proto/risk_indicators/v1/risk_indicators_pb";
import { expect, test, vi } from "vitest";
import { render } from "vitest-browser-react";
import { TooltipProvider } from "@/components/ui/tooltip";
import { m } from "@/paraglide/messages.js";
import { RoadmapSignalsTable } from "./roadmap-signals-table";

test("shows human evidence, localized metrics, and contract deep links", async () => {
  const row = create(RoadmapSignalSchema, {
    indicator: "direct_award_concentration",
    id: 7n,
    customer: { bin: "123", name: "Customer" },
    suppliers: [{ bin: "456", name: "Supplier" }],
    year: 2026,
    regionId: 2,
    contractIds: [987n],
    refEnstruCode: "101010",
    refEnstruName: "Office goods",
    refUnitsCode: "796",
    amountMetrics: { direct_amount: 1_000_000 },
    shareMetrics: { supplier_share: 0.75 },
    countMetrics: { direct_contract_count: 4n },
    evidence: "Supplier received 75% of direct awards",
  });
  const screen = await render(
    <TooltipProvider>
      <RoadmapSignalsTable
        items={[row]}
        indicator="direct_award_concentration"
        sort=""
        onSortChange={vi.fn()}
      />
    </TooltipProvider>,
  );

  await expect
    .element(screen.getByText("Customer", { exact: true }))
    .toBeVisible();
  await expect
    .element(screen.getByText("Supplier", { exact: true }))
    .toBeVisible();
  await expect
    .element(screen.getByText("Supplier received 75% of direct awards"))
    .toBeVisible();
  await expect
    .element(screen.getByText(m.roadmap_metric_supplier_share()))
    .toBeVisible();
  expect(
    screen.getByText(m.roadmap_metric_supplier_share()).element().parentElement,
  ).toHaveTextContent("75.0%");
  expect(document.body.textContent).not.toContain("supplier_share");
  await expect
    .element(screen.getByRole("link", { name: "987" }))
    .toHaveAttribute(
      "href",
      "https://goszakup.gov.kz/ru/egzcontract/cpublic/show/987",
    );
});

test.each([
  {
    year: undefined,
    region: undefined,
    headers: [m.indicator_layout_year(), m.suspicious_contracts_region()],
  },
  {
    year: 2026,
    region: undefined,
    headers: [m.suspicious_contracts_region()],
  },
  { year: undefined, region: 2, headers: [m.indicator_layout_year()] },
])(
  "shows the applicable dimension column",
  async ({ year, region, headers }) => {
    const screen = await render(
      <TooltipProvider>
        <RoadmapSignalsTable
          items={[]}
          indicator="shared_supplier_contacts"
          year={year}
          region={region}
          sort=""
          onSortChange={vi.fn()}
        />
      </TooltipProvider>,
    );

    for (const header of headers) {
      await expect
        .element(screen.getByRole("button", { name: header }))
        .toBeVisible();
    }
  },
);

test("hides dimensions and non-applicable shared-contact columns", async () => {
  const screen = await render(
    <TooltipProvider>
      <RoadmapSignalsTable
        items={[]}
        indicator="shared_supplier_contacts"
        year={2026}
        region={2}
        sort=""
        onSortChange={vi.fn()}
      />
    </TooltipProvider>,
  );

  expect(
    screen.getByRole("button", { name: m.indicator_layout_year() }).query(),
  ).toBeNull();
  expect(
    screen
      .getByRole("button", { name: m.suspicious_contracts_region() })
      .query(),
  ).toBeNull();
  expect(
    screen.getByRole("columnheader", { name: m.risk_indicator_tru() }).query(),
  ).toBeNull();
  expect(
    screen
      .getByRole("columnheader", { name: m.roadmap_signals_amounts() })
      .query(),
  ).toBeNull();
});
