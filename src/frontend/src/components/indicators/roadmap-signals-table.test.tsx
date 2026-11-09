import { create } from "@bufbuild/protobuf";
import { RoadmapSignalSchema } from "@proto/shared/v1/shared_pb";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import { TooltipProvider } from "@/components/ui/tooltip";
import { RoadmapSignalsTable } from "./roadmap-signals-table";

function render(countMetrics: Record<string, bigint>, refEnstruCode = "") {
  const signal = create(RoadmapSignalSchema, {
    indicator: "payment_without_act",
    id: 1n,
    refEnstruCode,
    countMetrics,
  });
  return renderToStaticMarkup(
    <TooltipProvider>
      <RoadmapSignalsTable
        items={[signal]}
        indicator="payment_without_act"
        sort=""
        onSortChange={() => {}}
      />
    </TooltipProvider>,
  );
}

describe("RoadmapSignalsTable TRU cell", () => {
  it("says a contract has several codes instead of leaving the cell blank", () => {
    const html = render({
      enstru_code_count: 3n,
      coverage_contract_count: 40n,
    });
    expect(html).toContain("Несколько ТРУ: 3");
    // The count belongs to the TRU cell, not to the counts column.
    expect(html).not.toContain("enstru code count");
  });

  it("keeps the dash for a contract without coded planned items", () => {
    const html = render({ enstru_code_count: 0n });
    expect(html).not.toContain("Несколько ТРУ");
  });

  it("shows the code of a contract with one subject", () => {
    const html = render({ enstru_code_count: 1n }, "172311.500.000001");
    expect(html).toContain(">172311.500.000001</button>");
    expect(html).not.toContain("Несколько ТРУ");
  });
});
