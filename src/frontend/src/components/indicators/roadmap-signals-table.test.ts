import { describe, expect, it } from "vitest";
import { formatRoadmapShareMetric } from "./roadmap-signals-table";

describe("roadmap share metric formatting", () => {
  it("distinguishes ratios, percentages, and MAD scores", () => {
    expect(formatRoadmapShareMetric(0.75, "supplier_share")).toBe("75.0%");
    expect(formatRoadmapShareMetric(50, "prepayment_percentage")).toBe("50.0%");
    expect(formatRoadmapShareMetric(3.2, "robust_deviation")).toBe("3.2 MAD");
  });
});
