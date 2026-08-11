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
      <RoadmapSignalsTable items={[row]} sort="" onSortChange={vi.fn()} />
    </TooltipProvider>,
  );

  await expect.element(screen.getByText("Customer")).toBeVisible();
  await expect
    .element(screen.getByText("Supplier", { exact: true }))
    .toBeVisible();
  await expect
    .element(screen.getByText("Supplier received 75% of direct awards"))
    .toBeVisible();
  await expect
    .element(screen.getByText(m.roadmap_metric_supplier_share()))
    .toBeVisible();
  expect(document.body.textContent).not.toContain("supplier_share");
  await expect
    .element(screen.getByRole("link", { name: "987" }))
    .toHaveAttribute(
      "href",
      "https://goszakup.gov.kz/ru/egzcontract/cpublic/show/987",
    );
});
