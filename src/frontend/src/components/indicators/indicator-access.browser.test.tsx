import { expect, test } from "vitest";
import { SortIndicator } from "@/lib/api/proto";
import { getIndicatorNav, getIndicatorRouteAccess } from "@/lib/bindings";

const protectedIndicators = [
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

const flags = protectedIndicators.map(([indicator]) => ({
  indicator,
  accessible: true,
}));

test("protected indicators stay out of non-admin navigation and routes", () => {
  const links = getIndicatorNav(flags, false).map((item) => item.to);

  for (const [, path] of protectedIndicators) {
    expect(links).not.toContain(path);
    expect(getIndicatorRouteAccess(path, flags)).toMatchObject({
      accessible: true,
      adminOnly: true,
    });
  }
});

test("admin navigation includes enabled protected indicators", () => {
  const links = getIndicatorNav(flags, true).map((item) => item.to);

  for (const [, path] of protectedIndicators) expect(links).toContain(path);
});
