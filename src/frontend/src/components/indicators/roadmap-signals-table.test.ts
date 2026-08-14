import { describe, expect, it } from "vitest";
import {
  formatRoadmapShareMetric,
  ROADMAP_COLUMN_IDS,
} from "./roadmap-signals-table";

describe("roadmap share metric formatting", () => {
  it("distinguishes ratios, percentages, and MAD scores", () => {
    expect(formatRoadmapShareMetric(0.75, "supplier_share")).toBe("75.0%");
    expect(formatRoadmapShareMetric(50, "prepayment_percentage")).toBe("50.0%");
    expect(formatRoadmapShareMetric(3.2, "robust_deviation")).toBe("3.2 MAD");
    expect(formatRoadmapShareMetric(0, "paid_share")).toBe("0.0%");
  });
});

describe("roadmap indicator columns", () => {
  it("keeps only applicable metric and domain columns", () => {
    expect(ROADMAP_COLUMN_IDS.shared_supplier_contacts).toEqual([
      "id",
      "companies",
      "dimension",
      "count",
      "evidence",
    ]);
    expect(ROADMAP_COLUMN_IDS.repeated_need).not.toContain("share");
    expect(ROADMAP_COLUMN_IDS.multi_supplier_fragmentation).not.toContain(
      "share",
    );
    expect(ROADMAP_COLUMN_IDS.anomalous_prepayment).toContain("tru");
  });
});
