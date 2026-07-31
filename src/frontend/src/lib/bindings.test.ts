import { describe, expect, it } from "vitest";
import { SortIndicator } from "@/lib/api/proto";
import { getIndicatorNav, getIndicatorRouteAccess } from "@/lib/bindings";

const adminFlags = [
  {
    indicator: SortIndicator.SEASONAL_YEAR_END_SPIKE,
    accessible: true,
  },
];

describe("published indicator navigation", () => {
  it("exposes the new indicators to non-admin users", () => {
    expect(
      getIndicatorNav(adminFlags, false).some(
        (item) => item.to === "/indicators/seasonal-year-end-spike",
      ),
    ).toBe(true);
  });

  it("does not mark published indicators as admin-only or testing", () => {
    expect(getIndicatorNav(adminFlags, false)).toEqual(
      expect.arrayContaining([
        expect.objectContaining({
          to: "/indicators/seasonal-year-end-spike",
          testing: false,
        }),
      ]),
    );

    expect(
      getIndicatorRouteAccess(
        "/indicators/seasonal-year-end-spike",
        adminFlags,
      ),
    ).toEqual(expect.objectContaining({ adminOnly: false, testing: false }));
  });
});
