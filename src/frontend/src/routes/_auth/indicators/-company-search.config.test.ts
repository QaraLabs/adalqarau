import { expect, test } from "vitest";
import { SortIndicator } from "@/lib/api/proto";
import { INDICATOR_CONFIG } from "./-company-search.config";

test("company search exposes every published indicator filter", () => {
  expect(INDICATOR_CONFIG.map(({ sortIndicator }) => sortIndicator)).toEqual([
    SortIndicator.CONTRACT_SUM_INCREASE,
    SortIndicator.PARTNERSHIP_INTENSITY,
    SortIndicator.ACCELERATED_PAYMENTS,
    SortIndicator.SUPER_DUMPING,
    SortIndicator.MINIMAL_DUMPING,
    SortIndicator.JOINT_BIDDERS,
    SortIndicator.ANOMALOUS_PRICES,
    SortIndicator.CONTRACT_FRAGMENTATION,
    SortIndicator.SEASONAL_YEAR_END_SPIKE,
    SortIndicator.DUPLICATE_PLAN_COSTS,
    SortIndicator.UNIT_QUANTITY_ANOMALIES,
  ]);
});
