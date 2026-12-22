import { Indicator } from "@proto/unload_excel/v1/unload_excel_pb";
import { describe, expect, it } from "vitest";
import { SortIndicator, SortOrder } from "./api/proto";
import { PRODUCT_INDICATORS } from "./product-catalog";
import { buildExportSort } from "./sort";

describe("buildExportSort", () => {
  // The export service drops a sort whose indicator is not the sort enum value
  // of the exported table, and then exports other rows than the page shows.
  it.each(
    PRODUCT_INDICATORS.filter(
      (item) => item.route !== "/indicators/roadmap-signals",
    ).map((item) => [item.key, item] as const),
  )("sorts the %s export as its table is sorted", (_key, item) => {
    expect(buildExportSort("ID::ASC", item.unloadIndicator)).toEqual({
      sortField: "ID",
      indicator: item.sortIndicator,
      sortOrder: SortOrder.ASC,
    });
  });

  it("uses the sort enum, whose numbers differ from the export enum", () => {
    expect(
      buildExportSort("DUMPING_PERCENTAGE::DESC", Indicator.SUPER_DUMPING)
        ?.indicator,
    ).toBe(SortIndicator.SUPER_DUMPING);
  });

  it.each(
    PRODUCT_INDICATORS.filter(
      (item) => item.route === "/indicators/roadmap-signals",
    ).map((item) => [item.key, item] as const),
  )("omits the sort that the API rejects for %s", (_key, item) => {
    expect(
      buildExportSort("AMOUNT::DESC", item.unloadIndicator),
    ).toBeUndefined();
  });

  it("sends nothing without a sort", () => {
    expect(buildExportSort("", Indicator.SUPER_DUMPING)).toBeUndefined();
  });
});
