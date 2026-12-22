import { Indicator } from "@proto/unload_excel/v1/unload_excel_pb";
import { describe, expect, it } from "vitest";
import { SortIndicator, SortOrder } from "./api/proto";
import { PRODUCT_INDICATORS } from "./product-catalog";
import { buildExportSort } from "./sort";

describe("buildExportSort", () => {
  it.each(PRODUCT_INDICATORS.map((item) => [item.key, item] as const))(
    "sorts the %s export as its table is sorted",
    (_key, item) => {
      expect(buildExportSort("ID::ASC", item.unloadIndicator)).toEqual({
        sortField: "ID",
        indicator: item.sortIndicator,
        sortOrder: SortOrder.ASC,
      });
    },
  );

  it("uses the sort enum, whose numbers differ from the export enum", () => {
    expect(
      buildExportSort("DUMPING_PERCENTAGE::DESC", Indicator.SUPER_DUMPING)
        ?.indicator,
    ).toBe(SortIndicator.SUPER_DUMPING);
  });

  it("sends nothing without a sort", () => {
    expect(buildExportSort("", Indicator.SUPER_DUMPING)).toBeUndefined();
  });
});
