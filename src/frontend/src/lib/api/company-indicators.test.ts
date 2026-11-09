import { describe, expect, it } from "vitest";
import { searchCompaniesInputSchema } from "./company-indicators";

describe("company search input", () => {
  it("accepts a minimum signal count above twenty", () => {
    for (const minimumSignalCount of [0, 21, 30, 30_000]) {
      expect(
        searchCompaniesInputSchema.safeParse({ query: "", minimumSignalCount })
          .success,
      ).toBe(true);
    }
  });

  it("rejects a minimum signal count outside int32", () => {
    for (const minimumSignalCount of [-1, 2_147_483_648, 1.5]) {
      expect(
        searchCompaniesInputSchema.safeParse({ query: "", minimumSignalCount })
          .success,
      ).toBe(false);
    }
  });
});
