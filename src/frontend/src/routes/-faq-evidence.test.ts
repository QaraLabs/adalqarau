import { describe, expect, it } from "vitest";
import { getFaqEvidence, indicatorSlugs } from "./-faq-evidence";

const locales = ["ru", "kk", "en"] as const;

describe("FAQ indicator evidence", () => {
  it("documents every primary indicator once in every locale", () => {
    expect(new Set(indicatorSlugs).size).toBe(17);

    const catalogs = locales.map((locale) => getFaqEvidence(locale).items);
    const expectedSources = catalogs[0].map((item) =>
      item.sources.map((source) => source.id),
    );

    for (const catalog of catalogs) {
      expect(catalog.map((item) => item.slug)).toEqual(indicatorSlugs);
      expect(
        catalog.map((item) => item.sources.map((source) => source.id)),
      ).toEqual(expectedSources);

      for (const item of catalog) {
        expect(item.rule).not.toBe("");
        expect(item.rationale).not.toBe("");
        expect(item.limitations).not.toBe("");
        expect(item.sources.length).toBeGreaterThanOrEqual(2);

        for (const source of item.sources) {
          expect(source.url).toMatch(/^https:\/\//);
          expect(source.publisher).not.toBe("");
          expect(source.year).toBeGreaterThan(1900);
          expect(source.locator).not.toBe("");
          expect(source.note).not.toBe("");
        }
      }
    }
  });
});
