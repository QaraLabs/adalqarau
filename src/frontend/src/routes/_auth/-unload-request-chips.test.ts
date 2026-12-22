import { create } from "@bufbuild/protobuf";
import { Region, SortIndicator, SortOrder } from "@proto/shared/v1/shared_pb";
import { RequestSchema } from "@proto/unload_excel/v1/unload_excel_pb";
import { beforeEach, describe, expect, it } from "vitest";
import { CONCRETE_REGIONS } from "@/lib/bindings";
import { overwriteGetLocale } from "@/paraglide/runtime.js";
import { getRequestChips } from "./-unload-request-chips";

type RequestInit = Parameters<typeof create<typeof RequestSchema>>[1];

function chips(init: RequestInit) {
  return getRequestChips(
    create(RequestSchema, init),
    { [Region.ASTANA]: "Astana" },
    { [SortIndicator.SUPER_DUMPING]: "Significant discount" },
  );
}

describe("getRequestChips", () => {
  beforeEach(() => overwriteGetLocale(() => "en"));

  it("names every limit of a saved export", () => {
    const labels = chips({
      isFetchAll: true,
      commonFilters: {
        years: [2025],
        months: [3],
        regions: [Region.ASTANA],
        search: { customer: "Buyer", supplierBin: "123456789012" },
      },
      truCode: "2620",
      exactId: 42n,
      participantCount: 3,
      minimumJointTenderCount: 5,
      minDeviation: 20,
      maxDeviation: 60,
      minRiskScore: 60,
      maxRiskScore: 79,
      suspiciousUpdatedThrough: "2025-03-27",
      suspiciousContractStatusIds: [190n, 455n],
    });
    expect(labels).toEqual([
      "All found records",
      "Year: 2025",
      "Month: March",
      "Region: Astana",
      "Customer: Buyer",
      "Supplier: 123456789012",
      "ID: 42",
      "TRU code: 2620",
      "Number of participants: 3",
      "Minimum joint tender count: 5",
      "Deviation, %: ≥ 20, ≤ 60",
      "Score: ≥ 60, ≤ 79",
      "Updated to: 27.03.2025",
      "Contract status: Active, Changed",
    ]);
  });

  it("does not list all regions as a limit", () => {
    expect(
      chips({ isFetchAll: true, commonFilters: { regions: CONCRETE_REGIONS } }),
    ).toEqual(["All found records"]);
  });

  it("names the sorted column as its list does", () => {
    const [label] = chips({
      sort: {
        sortField: "DUMPING_PERCENTAGE",
        sortOrder: SortOrder.DESC,
        indicator: SortIndicator.SUPER_DUMPING,
      },
    });
    expect(label).toBe("Sort: dumping descending, Significant discount");
  });
});
