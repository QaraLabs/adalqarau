import { describe, expect, it } from "vitest";
import { getIndicatorDrilldown } from "./indicator-drilldown";

describe("getIndicatorDrilldown", () => {
  it("passes year and region when the list filters them the same way", () => {
    expect(
      getIndicatorDrilldown("SUPER_DUMPING", { year: 2024, region: 3 }),
    ).toEqual({
      to: "/indicators/super-dumping",
      search: { year: 2024, region: 3 },
      applied: { year: 2024, region: 3 },
      dropped: [],
    });
  });

  it("requests all years explicitly when no year is selected", () => {
    const drilldown = getIndicatorDrilldown("JOINT_BIDDERS", {});
    expect(drilldown.search).toEqual({ year: "all" });
    expect(drilldown.dropped).toEqual([]);
  });

  it("selects roadmap indicators on the shared route", () => {
    expect(
      getIndicatorDrilldown("REPEATED_NEED", { year: 2023 }),
    ).toMatchObject({
      to: "/indicators/roadmap-signals",
      search: { indicator: "repeated_need", year: 2023 },
      dropped: [],
    });
  });

  it("drops a region filter the list applies differently", () => {
    expect(
      getIndicatorDrilldown("DIRECT_AWARD_CONCENTRATION", {
        year: 2023,
        region: 5,
      }),
    ).toMatchObject({
      search: { indicator: "direct_award_concentration", year: 2023 },
      applied: { year: 2023, region: undefined },
      dropped: ["region"],
    });
  });

  it("drops year and region for shared supplier contacts", () => {
    const drilldown = getIndicatorDrilldown("SHARED_SUPPLIER_CONTACTS", {
      year: 2023,
      region: 5,
    });
    expect(drilldown.search).toEqual({
      indicator: "shared_supplier_contacts",
      year: "all",
    });
    expect(drilldown.dropped).toEqual(["year", "region"]);
  });

  it("reports nothing dropped when an inexact filter was not requested", () => {
    expect(
      getIndicatorDrilldown("SHARED_SUPPLIER_CONTACTS", {}).dropped,
    ).toEqual([]);
  });
});
