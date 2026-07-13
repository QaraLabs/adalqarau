import { describe, expect, it } from "vitest";
import { SortIndicator } from "@/lib/api/proto";
import {
  getIndicatorNav,
  getIndicatorRouteAccess,
  isTestingSortIndicator,
} from "@/lib/bindings";

const adminFlags = [
  {
    indicator: SortIndicator.SEASONAL_YEAR_END_SPIKE,
    accessible: true,
  },
];

describe("admin-only indicator navigation", () => {
  it("does not expose testing indicators to non-admin users", () => {
    expect(
      getIndicatorNav(adminFlags, false).some(
        (item) => item.to === "/indicators/seasonal-year-end-spike",
      ),
    ).toBe(false);
  });

  it("marks accessible testing indicators for administrators", () => {
    expect(getIndicatorNav(adminFlags, true)).toEqual(
      expect.arrayContaining([
        expect.objectContaining({
          to: "/indicators/seasonal-year-end-spike",
          testing: true,
        }),
      ]),
    );

    expect(
      getIndicatorRouteAccess(
        "/indicators/seasonal-year-end-spike",
        adminFlags,
      ),
    ).toEqual(expect.objectContaining({ adminOnly: true, testing: true }));
    expect(isTestingSortIndicator(SortIndicator.SEASONAL_YEAR_END_SPIKE)).toBe(
      true,
    );
  });
});
