import { describe, expect, it } from "vitest";
import { SortIndicator } from "@/lib/api/proto";
import {
  CONCRETE_REGIONS,
  getActiveIndicatorNavItem,
  getEffectiveUserRegions,
  getIndicatorNav,
  getIndicatorRouteAccess,
} from "@/lib/bindings";

describe("effective user regions", () => {
  it("matches backend unrestricted access for an empty assignment", () => {
    expect(getEffectiveUserRegions([])).toEqual(CONCRETE_REGIONS);
  });
});

const establishedIndicators = [
  SortIndicator.CONTRACT_SUM_INCREASE,
  SortIndicator.CONTRACT_FRAGMENTATION,
  SortIndicator.SUPER_DUMPING,
  SortIndicator.MINIMAL_DUMPING,
  SortIndicator.ACCELERATED_PAYMENTS,
  SortIndicator.ANOMALOUS_PRICES,
  SortIndicator.PARTNERSHIP_INTENSITY,
  SortIndicator.JOINT_BIDDERS,
] as const;

const newIndicators = [
  SortIndicator.SEASONAL_YEAR_END_SPIKE,
  SortIndicator.DUPLICATE_PLAN_COSTS,
  SortIndicator.UNIT_QUANTITY_ANOMALIES,
  SortIndicator.DIRECT_AWARD_CONCENTRATION,
  SortIndicator.REPEATED_NEED,
  SortIndicator.MULTI_SUPPLIER_FRAGMENTATION,
  SortIndicator.PAYMENT_WITHOUT_ACT,
  SortIndicator.SHARED_SUPPLIER_CONTACTS,
  SortIndicator.ANOMALOUS_PREPAYMENT,
] as const;

const adminFlags = [...establishedIndicators, ...newIndicators].map(
  (indicator) => ({ indicator, accessible: true }),
);

describe("admin indicator navigation", () => {
  it("returns 17 unique entries to an admin", () => {
    const navigation = getIndicatorNav(adminFlags, true);

    expect(navigation).toHaveLength(17);
    expect(new Set(navigation.map((item) => item.key))).toHaveProperty(
      "size",
      17,
    );
    expect([...new Set(navigation.map((item) => item.group))]).toEqual([
      "Стоимость и цены",
      "Планирование и дробление",
      "Связи и концентрация",
      "Платежи и исполнение",
    ]);
  });

  it("keeps all nine new entries admin-only", () => {
    const userNavigation = getIndicatorNav(adminFlags, false);
    const adminNavigation = getIndicatorNav(adminFlags, true);

    expect(userNavigation).toHaveLength(8);
    expect(userNavigation.every((item) => !item.new)).toBe(true);
    expect(adminNavigation.filter((item) => item.new)).toHaveLength(9);
    expect(
      getIndicatorRouteAccess(
        "/indicators/seasonal-year-end-spike",
        adminFlags,
      ),
    ).toMatchObject({ adminOnly: true, new: true });
  });

  it("gives every roadmap entry a unique search value on the safe route", () => {
    const roadmap = getIndicatorNav(adminFlags, true).filter(
      (item) => item.to === "/indicators/roadmap-signals",
    );

    expect(roadmap).toHaveLength(6);
    expect(
      new Set(roadmap.map((item) => item.search?.indicator)),
    ).toHaveProperty("size", 6);
    expect(
      getActiveIndicatorNavItem(
        roadmap,
        "/indicators/roadmap-signals",
        "shared_supplier_contacts",
      ),
    ).toMatchObject({
      label: expect.any(String),
      new: true,
      search: { indicator: "shared_supplier_contacts" },
    });
  });

  it("binds roadmap route access to selected indicator", () => {
    expect(
      getIndicatorRouteAccess(
        "/indicators/roadmap-signals",
        adminFlags,
        "shared_supplier_contacts",
      ),
    ).toMatchObject({
      isIndicatorRoute: true,
      accessible: true,
      adminOnly: true,
      label: "Совпадающие контакты поставщиков",
    });
    expect(
      getIndicatorRouteAccess(
        "/indicators/roadmap-signals",
        adminFlags.filter(
          (flag) => flag.indicator !== SortIndicator.SHARED_SUPPLIER_CONTACTS,
        ),
        "shared_supplier_contacts",
      ),
    ).toMatchObject({
      isIndicatorRoute: true,
      accessible: false,
      adminOnly: true,
    });
    expect(
      getIndicatorRouteAccess(
        "/indicators/roadmap-signals",
        adminFlags,
        "unknown",
      ),
    ).toMatchObject({
      isIndicatorRoute: true,
      accessible: false,
      adminOnly: true,
    });
  });
});
