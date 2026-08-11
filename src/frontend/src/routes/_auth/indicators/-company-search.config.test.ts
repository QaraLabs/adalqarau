import { expect, test } from "vitest";
import { SortIndicator } from "@/lib/api/proto";
import {
  getCompanySearchIndicatorConfig,
  INDICATOR_CONFIG,
} from "./-company-search.config";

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
    SortIndicator.DIRECT_AWARD_CONCENTRATION,
    SortIndicator.REPEATED_NEED,
    SortIndicator.MULTI_SUPPLIER_FRAGMENTATION,
    SortIndicator.PAYMENT_WITHOUT_ACT,
    SortIndicator.SHARED_SUPPLIER_CONTACTS,
    SortIndicator.ANOMALOUS_PREPAYMENT,
  ]);
});

test("company search hides protected indicators from non-admin users", () => {
  expect(
    getCompanySearchIndicatorConfig(false).some(
      (config) => "adminOnly" in config && config.adminOnly,
    ),
  ).toBe(false);
  expect(getCompanySearchIndicatorConfig(true)).toEqual(INDICATOR_CONFIG);
});
