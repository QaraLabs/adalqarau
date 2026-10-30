import { describe, expect, it } from "vitest";
import { getIndicatorRule, indicatorSlugs } from "./indicator-evidence";
import { LOCALES } from "./locale";
import { PRODUCT_INDICATORS } from "./product-catalog";

describe("indicator evidence", () => {
  it("covers every catalog indicator exactly once", () => {
    expect([...indicatorSlugs].sort()).toEqual(
      PRODUCT_INDICATORS.map((indicator) => indicator.key).sort(),
    );
  });

  it("has a localized rule summary for every indicator", () => {
    for (const locale of LOCALES) {
      for (const slug of indicatorSlugs) {
        const { rule, signal } = getIndicatorRule(slug, locale);
        expect(rule.trim()).not.toBe("");
        // The signal is shown on its own line with its own label.
        expect(rule).not.toMatch(/(Сигнал|Signal): /);
        expect(signal?.trim()).not.toBe("");
      }
    }
  });
});
