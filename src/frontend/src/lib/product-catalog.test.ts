import { describe, expect, it } from "vitest";
import {
  PRODUCT_INDICATORS,
  PRODUCT_INDICATORS_BY_FAMILY,
} from "./product-catalog";

describe("product indicator catalog", () => {
  it("contains every product indicator exactly once", () => {
    expect(PRODUCT_INDICATORS).toHaveLength(16);

    for (const field of [
      "key",
      "analyticsKey",
      "labelKey",
      "accessKey",
      "sortIndicator",
      "unloadIndicator",
      "companyCountKey",
    ] as const) {
      expect(
        new Set(PRODUCT_INDICATORS.map((indicator) => indicator[field])).size,
      ).toBe(PRODUCT_INDICATORS.length);
    }
  });

  it("numbers indicators 1 to N without gaps", () => {
    expect(
      PRODUCT_INDICATORS.map((indicator) => indicator.code).sort(
        (a, b) => a - b,
      ),
    ).toEqual(PRODUCT_INDICATORS.map((_, index) => index + 1));
  });

  it("derives the display taxonomy without losing indicators", () => {
    const grouped = Object.values(PRODUCT_INDICATORS_BY_FAMILY).flat();

    expect(grouped).toHaveLength(PRODUCT_INDICATORS.length);
    expect(new Set(grouped)).toEqual(new Set(PRODUCT_INDICATORS));
  });
});
