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
  [SortIndicator.DIRECT_AWARD_CONCENTRATION, "/indicators/roadmap-signals"],
] as const;

const adminFlags = publishedIndicators.map(([indicator]) => ({
  indicator,
  accessible: true,
}));

describe("admin indicator navigation", () => {
  it("hides admin indicators from non-admin users", () => {
    const navigation = getIndicatorNav(adminFlags, false);
    for (const [, to] of publishedIndicators) {
      expect(navigation.some((item) => item.to === to)).toBe(false);
    }
  });

  it("exposes enabled admin indicators only to admins", () => {
    for (const [, to] of publishedIndicators) {
      expect(getIndicatorNav(adminFlags, true)).toEqual(
        expect.arrayContaining([
          expect.objectContaining({ to, testing: false }),
        ]),
      );
      expect(getIndicatorRouteAccess(to, adminFlags)).toEqual(
        expect.objectContaining({ adminOnly: true, testing: false }),
      );
    }
  });
});
