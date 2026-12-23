import { create } from "@bufbuild/protobuf";
import { DeviationType } from "@proto/indicators/v1/anomalous_prices_pb";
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

  it("tells that an export of low prices is no longer made", () => {
    expect(
      chips({ isFetchAll: true, deviationType: DeviationType.UNDERPRICED }),
    ).toContain("Prices below the median: this export is no longer available");
  });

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
      suspiciousPriorityLevel: "medium",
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
      "Risk level: Medium",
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

  it.each([
    ["DUMPING_PERCENTAGE", "Sort: dumping descending, Significant discount"],
    ["AMOUNT", "Sort: amounts descending, Significant discount"],
    ["SHARE", "Sort: shares descending, Significant discount"],
    ["ACTUAL_PRICE", "Sort: price descending, Significant discount"],
    [
      "DEVIATION_PERCENTAGE",
      "Sort: above the median descending, Significant discount",
    ],
  ])("names the sorted column %s as its list does", (sortField, label) => {
    expect(
      chips({
        sort: {
          sortField,
          sortOrder: SortOrder.DESC,
          indicator: SortIndicator.SUPER_DUMPING,
        },
      }),
    ).toEqual([label]);
  });
});
