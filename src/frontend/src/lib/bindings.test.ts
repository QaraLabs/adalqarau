import { describe, expect, it } from "vitest";
import { SortIndicator } from "@/lib/api/proto";
import { getIndicatorNav, getIndicatorRouteAccess } from "@/lib/bindings";

const publishedIndicators = [
  [
    SortIndicator.SEASONAL_YEAR_END_SPIKE,
    "/indicators/seasonal-year-end-spike",
  ],
  [SortIndicator.DUPLICATE_PLAN_COSTS, "/indicators/duplicate-plan-costs"],
  [
    SortIndicator.UNIT_QUANTITY_ANOMALIES,
    "/indicators/unit-quantity-anomalies",
  ],
] as const;

const adminFlags = publishedIndicators.map(([indicator]) => ({
  indicator,
  accessible: true,
}));

describe("published indicator navigation", () => {
  it("exposes the new indicators to non-admin users", () => {
    expect(
      getIndicatorNav(adminFlags, false).some(
        (item) => item.to === "/indicators/seasonal-year-end-spike",
      ),
    ).toBe(true);
  });

  it("does not mark published indicators as admin-only or testing", () => {
    for (const [, to] of publishedIndicators) {
      expect(getIndicatorNav(adminFlags, false)).toEqual(
        expect.arrayContaining([
          expect.objectContaining({ to, testing: false }),
        ]),
      );
      expect(getIndicatorRouteAccess(to, adminFlags)).toEqual(
        expect.objectContaining({ adminOnly: false, testing: false }),
      );
    }
  });
});
