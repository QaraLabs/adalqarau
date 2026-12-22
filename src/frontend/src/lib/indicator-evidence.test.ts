import { describe, expect, it } from "vitest";
import { m } from "@/paraglide/messages.js";
import type { IndicatorSlug } from "./indicator-evidence";
import type { Locale } from "./locale";
import {
  getFaqEvidence,
  getIndicatorRule,
  indicatorSlugs,
} from "./indicator-evidence";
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

  // Each fragment is a condition of the indicator's step.sql that the text
  // once left out or stated differently.
  it.each<[IndicatorSlug, Record<Locale, RegExp>]>([
    [
      "contract-sum-increase",
      { ru: /не менее 15%/, en: /at least 15%/, kk: /кемінде 15%/ },
    ],
    [
      "super-dumping",
      { ru: /первоначальная сумма/, en: /original contract/, kk: /бастапқы/ },
    ],
    [
      "minimal-dumping",
      { ru: /конкурентным/, en: /competitive methods/, kk: /бәсекелі/ },
    ],
    [
      "accelerated-payments",
      { ru: /даты подписания/, en: /signing date/, kk: /қол қойылған күн/ },
    ],
    [
      "contract-fragmentation",
      { ru: /прямой закупки/, en: /direct-award/, kk: /тікелей сатып алу/ },
    ],
    [
      "multi-supplier-fragmentation",
      { ru: /прямой закупки/, en: /direct-award/, kk: /тікелей сатып алу/ },
    ],
    [
      "partnership-intensity",
      { ru: /доля от 70%/, en: /at least 70%/, kk: /кемінде 70%/ },
    ],
    ["joint-bidders", { ru: /тройки/, en: /pair or trio/, kk: /үш жеткізуші/ }],
    [
      "seasonal-year-end-spike",
      { ru: /поставщику/, en: /to a supplier/, kk: /жеткізушіге/ },
    ],
    [
      "direct-award-concentration",
      { ru: /от 60%/, en: /at least 60%/, kk: /кемінде 60%/ },
    ],
  ])("states the conditions of %s", (slug, expected) => {
    for (const locale of LOCALES) {
      const { rule, signal } = getIndicatorRule(slug, locale);
      expect(`${rule} ${signal ?? ""}`).toMatch(expected[locale]);
    }
  });

  it("names the four weighted factors of the score", () => {
    const factors: Record<Locale, RegExp> = {
      ru: /четырёх/,
      en: /four/,
      kk: /төрт/,
    };
    for (const locale of LOCALES) {
      const { compositeDescription } = getFaqEvidence(locale).labels;
      expect(compositeDescription).toMatch(factors[locale]);
      expect(m.landing_faq_score_answer({}, { locale })).toMatch(
        factors[locale],
      );
    }
  });
});
